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
	locked  map[Revision]bool
	baseURL string
	client  http.Client
}

// NewTreeReader
// 输入：repos 是 LoadLock 已校验的仓库清单。
// 输出：绑定仓库与提交的 *TreeReader。
// 逻辑简述：按仓库名和提交 SHA 的组合建表，固定 GitHub API 地址并禁止重定向。构造时不联网。
func NewTreeReader(repos []Repository) *TreeReader {
	locked := make(map[Revision]bool, len(repos))
	for _, repo := range repos {
		locked[repo.Revision] = true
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

// ReadDir
// 输入：ctx 控制查询期限，repo 是 owner/repo，sha 是锁定的提交 SHA，dir 当前只支持根目录 "."。
// 输出：成功返回包含直接子项和截断标记的 core.TreeListing，失败返回零值和错误。
// 逻辑简述：核对仓库与提交，先查根树 SHA，再非递归读取一层。两次请求共用 15 秒上限，调用方负责按任务授权过滤。
// case：未锁定的版本返回 fs.ErrPermission，已锁定版本的非根路径返回 errors.ErrUnsupported，均不发请求。
func (r *TreeReader) ReadDir(ctx context.Context, repo, sha, dir string) (core.TreeListing, error) {
	if !r.locked[Revision{Repo: repo, SHA: sha}] {
		return core.TreeListing{}, fs.ErrPermission
	}
	if dir != "." {
		// 子目录需要按路径段查找对应子树，不能把根树当成子目录的查询结果。
		return core.TreeListing{}, errors.ErrUnsupported
	}
	// 两次 GET 共用一次目录查询的期限，调用方更短的截止时间仍然生效。
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	root, err := r.rootTreeSHA(ctx, repo, sha)
	if err != nil {
		return core.TreeListing{}, err
	}
	return r.readTree(ctx, repo, root)
}

// rootTreeSHA
// 输入：ctx 是请求上下文，repo 是仓库名，sha 是锁定的提交 SHA。
// 输出：成功返回根树 SHA，失败返回空字符串和错误。
// 逻辑简述：请求 commits/{sha}，核对响应的提交号，再校验 commit.tree.sha 的格式。校验失败时停止查树。
// case：Eino 提交 2a53e467 指向根树 0c804213（仅展示前八位）。查树用后者，证据保留前者。
func (r *TreeReader) rootTreeSHA(ctx context.Context, repo, sha string) (string, error) {
	var result struct {
		SHA    string `json:"sha"`
		Commit struct {
			Tree struct {
				SHA string `json:"sha"`
			} `json:"tree"`
		} `json:"commit"`
	}
	if err := r.getJSON(ctx, repo, "commits/"+sha, &result); err != nil {
		return "", err
	}
	// 响应中的 URL 不能决定下一跳。只有提交一致且树 SHA 合法时才构造第二个请求。
	if result.SHA != sha || !fullSHA.MatchString(result.Commit.Tree.SHA) {
		return "", errInvalidTreeResponse
	}
	return result.Commit.Tree.SHA, nil
}

type gitTreeEntry struct {
	Path string `json:"path"`
	Type string `json:"type"`
	Mode string `json:"mode"`
	SHA  string `json:"sha"`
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

// readTree
// 输入：ctx 是请求上下文，repo 是仓库名，sha 是要列举的目录树 SHA。
// 输出：成功返回保留上游截断标记的 core.TreeListing，失败返回零值和错误。
// 逻辑简述：省略 recursive 参数读取一层，核对树标识、条目列表和截断标记，再检查每项的名称、对象 SHA 和文件类型。
// case：同名同属性的条目只保留一份。同名条目指向不同对象时拒绝整层，不返回部分数据。
func (r *TreeReader) readTree(ctx context.Context, repo, sha string) (core.TreeListing, error) {
	var result struct {
		SHA       string         `json:"sha"`
		Tree      []gitTreeEntry `json:"tree"`
		Truncated *bool          `json:"truncated"`
	}
	// GitHub 只要收到 recursive 参数就会递归，传 false 也一样。读取一层要省略整个参数。
	if err := r.getJSON(ctx, repo, "git/trees/"+sha, &result); err != nil {
		return core.TreeListing{}, err
	}
	// 缺少 tree 或 truncated 时无法判断目录是否完整，不能按 Go 零值推断为空。
	if result.SHA != sha || result.Tree == nil || result.Truncated == nil {
		return core.TreeListing{}, errInvalidTreeResponse
	}
	listing := core.TreeListing{Truncated: *result.Truncated}
	seen := make(map[string]int, len(result.Tree))
	for i, entry := range result.Tree {
		// 单层树的 path 只能是一个名称。不能在收到跨层路径时自行截取首段。
		if entry.Path == "." || !fs.ValidPath(entry.Path) || strings.ContainsAny(entry.Path, "/\x00") ||
			!fullSHA.MatchString(entry.SHA) {
			return core.TreeListing{}, errInvalidTreeResponse
		}
		// 同一名称不能同时指向目录和链接，也不能对应不同的对象。冲突时整层作废。
		if prior, ok := seen[entry.Path]; ok {
			if result.Tree[prior] != entry {
				return core.TreeListing{}, errInvalidTreeResponse
			}
			continue
		}
		seen[entry.Path] = i
		mode, err := entry.fileMode()
		if err != nil {
			return core.TreeListing{}, err
		}
		listing.Entries = append(listing.Entries, core.TreeEntry{Name: entry.Path, Mode: mode})
	}
	return listing, nil
}

// getJSON
// 输入：ctx 是请求上下文，repo 是仓库名，endpoint 是仓库内的 API 路径，out 是接收解码结果的指针。
// 输出：成功将响应写入 out 并返回 nil。失败返回脱敏错误，调用方须丢弃可能已部分写入的 out。
// 逻辑简述：向固定主机发送 GET，区分限流、权限和超时。只解码 HTTP 200 且不超过 8 MiB 的响应，业务字段由调用方核对。
// case：收到 HTTP 403 且剩余额度为 0 时返回 errRateLimited，避免将限流判为权限不足。
func (r *TreeReader) getJSON(ctx context.Context, repo, endpoint string, out any) error {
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
		// GitHub 也会用 403 表示限流，不能将明确的限流信号误报为永久无权访问。
		status := resp.StatusCode
		switch {
		case status == http.StatusTooManyRequests || status == http.StatusForbidden &&
			(resp.Header.Get("X-RateLimit-Remaining") == "0" || resp.Header.Get("Retry-After") != ""):
			return errRateLimited
		case status == http.StatusUnauthorized || status == http.StatusForbidden:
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
