package github

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"slices"
	"strings"
	"time"

	"xunznux.top/repopilot/internal/core"
)

const maxTreeResponse = 8 << 20 // 每次最多接收 8 MiB JSON，包括提交接口附带的文件变更。

var (
	errInvalidTreeResponse = errors.New("GitHub 提交或目录树响应无效")
	errTreeRequest         = errors.New("GitHub 目录请求失败")
	errRateLimited         = errors.New("GitHub 请求受到限流")
)

// TreeReader 按锁定版本读取 GitHub 的目录元数据。任务授权和可见子项过滤由 list_tree 负责。
type TreeReader struct {
	locked    map[Revision][]string         // 按仓库和提交查找清单允许读取的路径。
	baseURL   string                        // 生产请求固定使用 GitHub API 地址，测试可替换为本地服务。
	client    http.Client                   // 发送提交及目录树请求，禁止自动跟随重定向。
	roots     objectCache[Revision, string] // 仓库 + 提交 SHA → 根树 SHA。命中时跳过提交查询。
	trees     objectCache[treeKey, gitTree] // 仓库 + 树 SHA → 单层目录。根树和子树共用此表，同仓不同提交可复用同一棵树。
	rateLimit rateLimitWindow               // 同一读取器的提交和目录请求共享服务端指定的等待期限，不影响缓存命中。
}

// NewTreeReader
// 输入：repos 是 LoadLock 已校验的仓库清单。
// 输出：绑定仓库、提交与清单读取上限的 *TreeReader。
// 逻辑简述：按仓库和提交复制 Allow，固定 GitHub API 地址并禁止重定向。构造时不联网。
func NewTreeReader(repos []Repository) *TreeReader {
	locked := make(map[Revision][]string, len(repos))
	for _, repo := range repos {
		locked[repo.Revision] = slices.Clone(repo.Allow)
	}
	return &TreeReader{
		locked:  locked,
		baseURL: "https://api.github.com",
		client: http.Client{
			// 仓库迁移也要重新确认清单，不自动访问重定向给出的其他仓库或主机。
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// ReadDir 从锁定提交逐层走到 dir，返回尚未按任务过滤的直接子项。祖先树截断时只返回截断标记。
//
//	allowsTreeDir → cachedRoot → rootTreeSHA（缓存未命中时用提交 SHA 找根树）
//	              → cachedTree → readTree（逐层按树 SHA 查找，未命中才请求）
//	              → listing（复制目标层子项，交给工具按任务授权筛选）
func (r *TreeReader) ReadDir(ctx context.Context, repo, commitSHA, dir string) (core.TreeListing, error) {
	revision := Revision{Repo: repo, SHA: commitSHA}
	if !allowsTreeDir(r.locked[revision], dir) {
		return core.TreeListing{}, fs.ErrPermission
	}
	// 整条路径共用一个期限，不能每进入一层就重新获得 15 秒。
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	treeSHA, err := r.cachedRoot(ctx, revision)
	if err != nil {
		return core.TreeListing{}, err
	}
	for {
		tree, err := r.cachedTree(ctx, repo, treeSHA)
		if err != nil {
			return core.TreeListing{}, err
		}
		if dir == "." || dir == "" {
			// 已到目标目录。每次新建列表，调用方按任务权限筛选时不会修改共享的树。
			return tree.listing(), nil
		}
		if tree.truncated {
			// 祖先不完整，无法核对整层是否有同名冲突。丢弃祖先条目，保留截断原因。
			return core.TreeListing{Truncated: true}, nil
		}
		name, rest, _ := strings.Cut(dir, "/")
		child, ok := tree.entries[name]
		if !ok {
			return core.TreeListing{}, fs.ErrNotExist
		}
		if child.mode.IsRegular() {
			return core.TreeListing{}, fs.ErrInvalid
		}
		if !child.mode.IsDir() {
			// 链接和子模块可能指向授权范围之外，不能跟随它们继续查询。
			return core.TreeListing{}, fs.ErrPermission
		}
		treeSHA, dir = child.sha, rest
	}
}

// allowsTreeDir
// 输入：allow 是锁定仓库和提交对应的读取上限，dir 是请求目录原文。
// 输出：只有授权目录、其后代或通往授权项的祖先目录返回 true。
// 逻辑简述：直接调用读取器也要在联网前检查路径。保留目录分隔符，分别判断清单覆盖和祖先导航。
// case：只授权 flow/agent/react/ 时，允许定位 flow/agent，拒绝 flow/agent/multiagent。
func allowsTreeDir(allow []string, dir string) bool {
	if dir == "." {
		return len(allow) > 0
	}
	if !fs.ValidPath(dir) || strings.ContainsAny(dir, "\\:\x00\r\n") {
		return false
	}
	prefix := dir + "/"
	for _, rule := range allow {
		if ruleCovers(rule, prefix) || strings.HasPrefix(rule, prefix) {
			return true
		}
	}
	return false
}

// rootTreeSHA
// 输入：ctx 是请求上下文，repo 是仓库名，commitSHA 是锁定的提交 SHA。
// 输出：成功返回根树 SHA，失败返回空字符串和错误。
// 逻辑简述：请求 commits/{commitSHA}，核对响应的提交号，再校验 commit.tree.sha 的格式。校验失败时停止查树。
// case：Eino 提交 2a53e467 指向根树 0c804213（仅展示前八位）。查树用后者，证据保留前者。
func (r *TreeReader) rootTreeSHA(ctx context.Context, repo, commitSHA string) (string, error) {
	var result struct {
		SHA    string `json:"sha"` // GitHub 返回的提交号，必须与请求的锁定提交一致。
		Commit struct {
			Tree struct {
				SHA string `json:"sha"` // 根树对象的 SHA，校验后用于查询第一层目录。
			} `json:"tree"` // 该提交指向的根树。
		} `json:"commit"` // 提交对象的元数据，只解码根树引用。
	}
	if err := r.getJSON(ctx, repo, "commits/"+commitSHA, &result); err != nil {
		return "", err
	}
	// 响应中的 URL 不能决定下一跳。只有提交一致且树 SHA 合法时才构造第二个请求。
	if result.SHA != commitSHA || !fullSHA.MatchString(result.Commit.Tree.SHA) {
		return "", errInvalidTreeResponse
	}
	return result.Commit.Tree.SHA, nil
}

type gitTreeEntry struct {
	Path string `json:"path"` // GitHub 返回的相对路径，本项目单层查询只接受一个子项名称。
	Type string `json:"type"` // Git 对象类型，tree 表示目录，blob 表示文件或链接，commit 表示子模块。
	Mode string `json:"mode"` // 本项目只识别 040000 目录、100644 普通文件、100755 可执行文件、120000 符号链接和 160000 子模块，须与 Type 匹配。
	SHA  string `json:"sha"`  // 该子项指向的 Git 对象标识，只有目录可用于继续查树。
}

// fileMode
// 输入：Git 条目 e 的对象类型 Type 和八进制模式字符串 Mode。
// 输出：成功返回 fs.FileMode，未知或矛盾的组合返回 0 和 errInvalidTreeResponse。
// 逻辑简述：按 Type 和 Mode 的组合显式映射文件类型。Git 与 Go 的类型位不同，直接强转可能把链接当成普通文件。
// case：tree + 040000 → fs.ModeDir，blob + 120000 → fs.ModeSymlink。
func (e gitTreeEntry) fileMode() (fs.FileMode, error) {
	switch {
	case e.Type == "tree" && e.Mode == "040000":
		return fs.ModeDir, nil
	case e.Type == "blob" && e.Mode == "100644":
		return 0644, nil
	case e.Type == "blob" && e.Mode == "100755":
		return 0755, nil
	case e.Type == "blob" && e.Mode == "120000":
		return fs.ModeSymlink, nil
	case e.Type == "commit" && e.Mode == "160000":
		// 子模块指向另一份提交，不能当成本仓库的普通目录继续访问。
		return fs.ModeIrregular, nil
	default:
		return 0, errInvalidTreeResponse
	}
}

// gitTree 只在适配器内保留对象标识。每层校验完毕后才能用名称查找下一棵树。
type gitTree struct {
	entries   map[string]gitObject // 按直接子项名称查找已校验的对象，尚未按任务权限过滤。
	truncated bool                 // true 表示 GitHub 未返回整层，不能据此确认缺项。
}

type gitObject struct {
	mode fs.FileMode // ModeDir 为目录，0644 和 0755 为普通和可执行文件，ModeSymlink 为链接，ModeIrregular 在此表示子模块。
	sha  string      // 子项的对象 SHA，用于核对同名冲突和定位下一级目录。
}

// listing
// 输入：已完成整层校验的目标树。
// 输出：仅包含直接子项名称、Go 文件类型和截断标记的 core.TreeListing。
// 逻辑简述：移除 Git 内部对象标识，按任务授权过滤和排序的工作交给工具层。
func (tree gitTree) listing() core.TreeListing {
	listing := core.TreeListing{Truncated: tree.truncated, Entries: make([]core.TreeEntry, 0, len(tree.entries))}
	for name, item := range tree.entries {
		listing.Entries = append(listing.Entries, core.TreeEntry{Name: name, Mode: item.mode})
	}
	return listing
}

// readTree
// 输入：ctx 是请求上下文，repo 是仓库名，treeSHA 是要列举的目录树 SHA。
// 输出：成功返回按名称查找的 gitTree，保留对象 SHA、文件模式和上游截断标记。失败返回零值和错误。
// 逻辑简述：省略 recursive 参数读取一层，核对树标识、条目列表和截断标记，再检查每项的名称、对象 SHA 和文件类型。
// case：同名同属性的条目只保留一份。同名条目指向不同对象时拒绝整层，不返回部分数据。
func (r *TreeReader) readTree(ctx context.Context, repo, treeSHA string) (gitTree, error) {
	var result struct {
		SHA       string         `json:"sha"`       // 响应的树 SHA，须与请求的树标识一致。
		Tree      []gitTreeEntry `json:"tree"`      // 目标层的直接子项，允许空数组，拒绝缺失或 null。
		Truncated *bool          `json:"truncated"` // true 表示上游截断，false 表示完整，nil 表示未提供有效标记。
	}
	// GitHub 只要收到 recursive 参数就会递归，传 false 也一样。读取一层要省略整个参数。
	if err := r.getJSON(ctx, repo, "git/trees/"+treeSHA, &result); err != nil {
		return gitTree{}, err
	}
	// 缺少 tree 或 truncated 时无法判断目录是否完整，不能按 Go 零值推断为空。
	if result.SHA != treeSHA || result.Tree == nil || result.Truncated == nil {
		return gitTree{}, errInvalidTreeResponse
	}
	tree := gitTree{entries: make(map[string]gitObject, len(result.Tree)), truncated: *result.Truncated}
	for _, entry := range result.Tree {
		// 单层树的 path 只能是一个名称。不能在收到跨层路径时自行截取首段。
		if entry.Path == "." || !fs.ValidPath(entry.Path) || strings.ContainsAny(entry.Path, "/\x00") ||
			!fullSHA.MatchString(entry.SHA) {
			return gitTree{}, errInvalidTreeResponse
		}
		mode, err := entry.fileMode()
		if err != nil {
			return gitTree{}, err
		}
		item := gitObject{mode: mode, sha: entry.SHA}
		// 同名条目必须指向同一对象且模式一致。即使已经看到了目标目录，也要检查后续条目。
		if prior, ok := tree.entries[entry.Path]; ok && prior != item {
			return gitTree{}, errInvalidTreeResponse
		}
		tree.entries[entry.Path] = item
	}
	return tree, nil
}

// getJSON
// 输入：ctx 是请求上下文，repo 是仓库名，endpoint 是仓库内的 API 路径，out 是接收解码结果的指针。
// 输出：成功将响应写入 out 并返回 nil。失败返回脱敏错误，调用方须丢弃可能已部分写入的 out。
// 逻辑简述：向固定主机发送 GET，区分限流、权限和超时。只解码 HTTP 200 且不超过 8 MiB 的响应，业务字段由调用方核对。
// case：HTTP 403 且剩余额度为 0 时返回带有 errRateLimited 的分类错误，等待与重试交给应用。
func (r *TreeReader) getJSON(ctx context.Context, repo, endpoint string, out any) error {
	// 命中缓存不会进入 getJSON。新调用即使换了 ID，也必须遵守同一服务端的等待要求。
	if delay := r.rateLimit.remaining(); delay > 0 {
		return &core.RateLimitError{RetryAfter: delay, Cause: errRateLimited}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.baseURL+"/repos/"+repo+"/"+endpoint, nil)
	if err != nil {
		return errTreeRequest
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := r.client.Do(req)
	if err != nil {
		return treeTransportError(ctx, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		status := resp.StatusCode
		switch {
		case status == http.StatusTooManyRequests, status == http.StatusForbidden:
			now := time.Now()
			delay, limited := rateLimitDelay(resp.Header, now)
			if status == http.StatusForbidden && !limited {
				// 403 只有明确的限流信号才能重试。损坏的等待提示不能把权限拒绝变成临时失败。
				return fs.ErrPermission
			}
			r.rateLimit.extend(now.Add(delay))
			return &core.RateLimitError{RetryAfter: delay, Cause: errRateLimited}
		case status == http.StatusUnauthorized:
			return fs.ErrPermission
		case status == http.StatusRequestTimeout || status == http.StatusGatewayTimeout:
			return context.DeadlineExceeded
		}
		return fmt.Errorf("%w（HTTP %d）", errTreeRequest, status)
	}
	// 多读一个字节区分恰好到达上限和超限。错误中不回显响应体、URL 或解码原文。
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxTreeResponse+1))
	if err != nil || ctx.Err() != nil {
		return treeTransportError(ctx, err)
	}
	if len(body) > maxTreeResponse || json.Unmarshal(body, out) != nil {
		return errInvalidTreeResponse
	}
	return ctx.Err()
}

// treeTransportError
// 输入：请求上下文 ctx，以及发起请求或读取响应时的底层错误 err。
// 输出：返回 context.Canceled、context.DeadlineExceeded 或 errTreeRequest。
// 逻辑简述：优先保留 ctx 的取消或截止错误，再识别底层取消和网络超时，避免向调用方泄露 URL。
func treeTransportError(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if errors.Is(err, context.Canceled) {
		return context.Canceled
	}
	if cause, ok := errors.AsType[net.Error](err); ok && cause.Timeout() {
		return context.DeadlineExceeded
	}
	return errTreeRequest
}
