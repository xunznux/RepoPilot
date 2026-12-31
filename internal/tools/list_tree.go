package tools

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"slices"
	"strings"

	"xunznux.top/repopilot/internal/core"
)

const maxVisibleEntries = 100

// ReadDirFunc 只读取指定仓库和提交的一层目录。实现须遵守 ctx，外部请求由适配器设置超时。
type ReadDirFunc func(ctx context.Context, repo, sha, dir string) (core.TreeListing, error)

// ListTree 持有应用装配时的授权上限。每次调用由 Scope 选择一个仓库及本次可读范围。
// 若多个任务并发使用同一实例，注入的读目录方法也须支持并发。
type ListTree struct {
	locked  []core.Repo // 装配时复制的仓库名、提交和读取授权，限定每次调用可申请的范围。
	readDir ReadDirFunc // 通过权限检查后读取一层目录，未配置时返回 UNAVAILABLE。
}

// NewListTree
// 输入：locked 是已校验的仓库清单，readDir 是读取一层目录的函数。
// 输出：可供多个任务复用的 *ListTree。
// 逻辑简述：复制仓库名、提交 SHA 和 Allow 作为权限上限，保存 readDir。构造时不读取目录，任务范围由 Execute 逐次接收。
// case：若 readDir 为 nil，执行时仍先检查参数和权限，通过后才返回 UNAVAILABLE。
func NewListTree(locked []core.Repo, readDir ReadDirFunc) *ListTree {
	t := &ListTree{readDir: readDir}
	for _, repo := range locked {
		t.locked = append(t.locked, core.Repo{
			Name: repo.Name, SHA: repo.SHA, Allow: slices.Clone(repo.Allow),
		})
	}
	return t
}

// ListTreeSpec
// 输入：无。
// 输出：doctor 与列目录工具共用的 core.ToolSpec。
// 逻辑简述：声明工具名 list_tree、用途和唯一必填参数 path。仓库与版本由应用在执行时绑定。
// case：根目录请求为 {"path":"."}。
func ListTreeSpec() core.ToolSpec {
	return core.ToolSpec{
		Name:        "list_tree",
		Description: "列出当前授权仓库中指定目录的直接子项，根目录使用点号。",
		Params: core.NewParamsOneOfByParams(map[string]*core.ParameterInfo{
			"path": {Type: core.TypeString, MinLength: 1, Required: true},
		}),
	}
}

// Spec
// 输入：无显式参数。
// 输出：供注册表登记的 core.ToolSpec。
// 逻辑简述：调用 ListTreeSpec 生成声明，无需访问实例的授权清单或目录数据。
func (*ListTree) Spec() core.ToolSpec { return ListTreeSpec() }

// Execute 接收应用绑定的单仓范围和模型给出的 JSON 参数，只返回获准展示的直接子项。
//
//	执行前   parseListTreeArgs → allowsRepo → checkListTreePermission
//	读取     readDir → 成功交给 treeResult，失败交给 treeReadFailure
//	筛选     treeResult → allowsChild → 排序、去重、限量 → ToolResult
//
// 以查询 flow 为例，Registry.Lookup("list_tree") 返回当前 *ListTree。
// 应用锁定 cloudwego/eino 的提交 S，本次任务只允许读取 flow/agent/react/。
//
//	输入    Scope 中的仓库、S、Allow，以及 {"path":"flow"}
//	          │
//	          ├─ parseListTreeArgs       取出相对路径 flow
//	          ├─ allowsRepo              仓库与 S 匹配，任务授权未超出清单
//	          └─ checkListTreePermission 只能展示通向授权目标的 agent/
//	          ↓
//	读取    readDir(ctx, "cloudwego/eino", S, "flow")
//	          └─ 假设返回 retriever、agent 两个目录，未截断
//	          ↓
//	筛选    allowsChild 按名称和类型判断
//	          ├─ retriever  隐藏，未获授权
//	          └─ agent      保留，目录名补上 /
//	          ↓
//	输出    Code="OK"，Evidence[0] 的 Path="flow"、Text="agent/"
//
// 允许经过 flow 去查更深的目录，并不意味着可以看到 flow 下的所有内容。
// 若上游没有返回 agent，授权规则本身也不能证明它存在。
//
// 缺少 path 返回 BAD_ARGS，越界返回 FORBIDDEN，两者都不会读取目录。
// 调用方取消或截止时返回上下文错误。即使 error 为 nil，也要检查 Code 和 Truncated。
func (t *ListTree) Execute(ctx context.Context, scope core.Scope, raw json.RawMessage) (core.ToolResult, error) {
	if err := ctx.Err(); err != nil {
		return core.ToolResult{}, err
	}
	args, err := parseListTreeArgs(raw)
	if err != nil {
		// 只提示实参可以修正。是否还有修正机会由外层循环控制，工具内部不重试。
		return core.ToolResult{Code: "BAD_ARGS", Summary: err.Error(), Retryable: true}, nil
	}
	// 模型只提供路径，无法在多个仓库之间消歧，也不能默认选择第一个。
	if len(scope.Repos) != 1 || !t.allowsRepo(scope.Repos[0]) {
		return core.ToolResult{Code: "FORBIDDEN", Summary: "本次仓库范围未获授权"}, nil
	}
	repo := scope.Repos[0]
	access := checkListTreePermission(repo.Allow, args.Path)
	if access.Mode != accessPartial && access.Mode != accessFull {
		return core.ToolResult{Code: "FORBIDDEN", Summary: "目录不在允许列举的范围内"}, nil
	}
	if t.readDir == nil {
		return core.ToolResult{Code: "UNAVAILABLE", Summary: "未配置目录数据源"}, nil
	}

	listing, err := t.readDir(ctx, repo.Name, repo.SHA, args.Path)
	// 调用方已经放弃本轮时丢弃在途结果，不能把取消当作可重试的工具失败。
	if cause := ctx.Err(); cause != nil {
		return core.ToolResult{}, cause
	}
	if err != nil {
		return treeReadFailure(err)
	}
	return treeResult(repo, args.Path, access, listing), nil
}

// allowsRepo
// 输入：repo 是本次任务指定的仓库、提交和读取授权。
// 输出：仓库名和提交 SHA 匹配、Allow 非空且每条规则均合法并受清单覆盖时返回 true，否则返回 false。
// 逻辑简述：先查找锁定版本，再逐条检查任务授权。IndexInclude 只控制入库，模型请求的 path 另由 checkListTreePermission 检查。
// case：清单允许 compose/ 时，可收窄到 compose/sub/，但 compose/../private/ 会被拒绝。
func (t *ListTree) allowsRepo(repo core.Repo) bool {
	if repo.Name == "" || repo.SHA == "" || len(repo.Allow) == 0 {
		return false
	}
	for _, locked := range t.locked {
		if locked.Name != repo.Name || locked.SHA != repo.SHA {
			continue
		}
		for _, rule := range repo.Allow {
			// 先检查完整规则，防止 compose/../private/ 仅凭开头就通过。
			if !validTreePath(strings.TrimSuffix(rule, "/")) || strings.ContainsAny(rule, "*?[]") {
				return false
			}
			if !slices.ContainsFunc(locked.Allow, func(root string) bool {
				return root == rule || strings.HasSuffix(root, "/") && strings.HasPrefix(rule, root)
			}) {
				return false
			}
		}
		return true
	}
	return false
}

// treeReadFailure
// 输入：读目录失败时返回的非空错误 err。
// 输出：取消时返回零值和 context.Canceled，其余情况返回带错误码的 core.ToolResult 和 nil。
// 逻辑简述：先处理取消和拒绝，限流单独保留等待提示，其他超时与不可用分别转为 TIMEOUT 和 UNAVAILABLE。
// case：同时包含权限拒绝和超时时返回 FORBIDDEN，单独超时才返回可重试的 TIMEOUT。
func treeReadFailure(err error) (core.ToolResult, error) {
	var limited *core.RateLimitError
	switch {
	case errors.Is(err, context.Canceled):
		return core.ToolResult{}, context.Canceled
	case errors.Is(err, fs.ErrPermission):
		// 同时包含权限拒绝和超时的错误也必须终止，不能提示调用方重试。
		return core.ToolResult{Code: "FORBIDDEN", Summary: "数据源拒绝访问该目录"}, nil
	case errors.As(err, &limited):
		// 复制等待时长即可。读取器的错误可能由缓存等待者共享，不能修改它或透传上游响应。
		return core.ToolResult{
			Code: "RATE_LIMITED", Summary: "目录读取受到限流", Retryable: true, RetryAfter: limited.RetryAfter,
		}, nil
	case errors.Is(err, context.DeadlineExceeded):
		return core.ToolResult{Code: "TIMEOUT", Summary: "读取目录超时", Retryable: true}, nil
	default:
		return core.ToolResult{Code: "UNAVAILABLE", Summary: "无法读取目录"}, nil
	}
}

// treeResult
// 输入：repo 是任务仓库，dir 是请求目录，access 是本层权限，listing 是数据源返回的直接子项和截断标记。
// 输出：返回 core.ToolResult，包含状态、截断标记和可见项证据。证据用提交 SHA 和 dir 定位。
// 逻辑简述：只过滤实际返回的条目，给目录名补上 /，按可见路径排序去重后最多保留 100 项，同时保留上游截断标记。
// case：无可见项且响应完整时返回 EMPTY。若上游已截断，返回 UNAVAILABLE 并保留 Truncated=true。
func treeResult(repo core.Repo, dir string, access listTreeAccess, listing core.TreeListing) core.ToolResult {
	var visibleNames []string
	for _, entry := range listing.Entries {
		if !access.allowsChild(entry.Name, entry.Mode) {
			continue
		}
		name := entry.Name
		if entry.Mode.IsDir() {
			name += "/"
		}
		visibleNames = append(visibleNames, name)
	}
	// 本地上限按可见路径计算，隐藏项和重复项不能占用名额。上游已截断时仍须保留标记。
	slices.Sort(visibleNames)
	visibleNames = slices.Compact(visibleNames)
	truncated := listing.Truncated || len(visibleNames) > maxVisibleEntries
	if len(visibleNames) > maxVisibleEntries {
		visibleNames = visibleNames[:maxVisibleEntries]
	}
	if len(visibleNames) == 0 {
		if truncated {
			// 上游返回不完整，未看到条目不足以断言本次授权下没有内容。
			return core.ToolResult{Code: "UNAVAILABLE", Summary: "目录响应不完整，无法确认可见子项", Truncated: true}
		}
		return core.ToolResult{Code: "EMPTY", Summary: "未找到可见的直接子项"}
	}
	return core.ToolResult{
		Code: "OK", Summary: "已列出可见的直接子项", Truncated: truncated,
		Evidence: []core.Evidence{{
			Kind: "tree", Repo: repo.Name, SHA: repo.SHA, Path: dir, Text: strings.Join(visibleNames, "\n"),
		}},
	}
}
