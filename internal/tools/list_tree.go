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

const listTreeLimit = 100

// ReadDirFunc 只读取指定仓库和提交的一层目录。实现须遵守 ctx，外部请求由适配器设置超时。
type ReadDirFunc func(ctx context.Context, repo, sha, dir string) (core.TreeListing, error)

// ListTree 持有应用装配时的授权上限。每次调用由 Scope 选择一个仓库及本次可读范围。
// 若多个任务并发使用同一实例，注入的读目录方法也须支持并发。
type ListTree struct {
	locked  []core.Repo
	readDir ReadDirFunc
}

// NewListTree 接收从已校验的 repos.lock 转换来的仓库清单和读目录方法。
// 复制读取授权，避免调用方修改切片时连带改变工具的权限上限。
func NewListTree(locked []core.Repo, readDir ReadDirFunc) *ListTree {
	t := &ListTree{readDir: readDir}
	for _, repo := range locked {
		t.locked = append(t.locked, core.Repo{
			Name: repo.Name, SHA: repo.SHA, Allow: slices.Clone(repo.Allow),
		})
	}
	return t
}

// ListTreeSpec 供 doctor 和执行工具共用。只探测模型协议时无需装配数据源。
func ListTreeSpec() core.ToolSpec {
	return core.ToolSpec{
		Name:        "list_tree",
		Description: "列出当前授权仓库中指定目录的直接子项，根目录使用点号。",
		Params: core.NewParamsOneOfByParams(map[string]*core.ParameterInfo{
			"path": {Type: core.TypeString, MinLength: 1, Required: true},
		}),
	}
}

func (*ListTree) Spec() core.ToolSpec { return ListTreeSpec() }

/*
完整调用流程（模拟列出 flow）                             示例输入 → 输出
ToolCall                                                  模型请求列出 flow → Name="list_tree", Arguments={"path":"flow"}
    │
    ▼
Registry.Lookup("list_tree")                              "list_tree" → core.Tool（实际类型 *ListTree）, nil
    │                                                     应用绑定单仓 cloudwego/eino，S 表示锁定的提交 SHA。
    ▼                                                     本次 Scope 只授权 flow/agent/react/。
ListTree.Execute(ctx, scope, raw)                         ctx, scope, {"path":"flow"} → ToolResult{Code:"OK", …}, nil
    │
    ├── parseListTreeArgs       参数校验                  {"path":"flow"} → listTreeArgs{Path:"flow"}, nil
    ├── allowsRepo              仓库、SHA、授权上限校验   cloudwego/eino@S, Allow=["flow/agent/react/"] → true
    ├── checkListTreePermission 目录权限判断              ["flow/agent/react/"], "flow" → accessPartial, Children=["agent/"]
    │
    ▼
readDir(ctx, repo, sha, path)   读取数据                  ctx, "cloudwego/eino", S, "flow" → 两个目录 retriever、agent，未截断
    │
    ├── allowsChild             逐项过滤                  ("retriever", fs.ModeDir) → false，("agent", fs.ModeDir) → true
    ├── 排序、去重、截断                                  ["agent/"] → ["agent/"], Truncated=false
    │
    ▼
ToolResult                                                ["agent/"] → Code="OK", Evidence[0]={Path:"flow", Text:"agent/", …}
*/
// Execute 对直接调用和注册表查回的工具执行相同检查。参数和权限错误在读取之前返回。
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

// allowsRepo 用锁清单约束任务范围。允许把 compose/ 收窄到 compose/sub/，不能反向扩大。
// IndexInclude 只决定哪些文件入库，不能用它授予或撤销读取权限。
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

// treeReadFailure 只公开固定提示。即使数据源同时返回部分条目，也不能把它们作为成功证据。
func treeReadFailure(err error) (core.ToolResult, error) {
	switch {
	case errors.Is(err, context.Canceled):
		return core.ToolResult{}, context.Canceled
	case errors.Is(err, fs.ErrPermission):
		// 同时包含权限拒绝和超时的错误也必须终止，不能提示调用方重试。
		return core.ToolResult{Code: "FORBIDDEN", Summary: "数据源拒绝访问该目录"}, nil
	case errors.Is(err, context.DeadlineExceeded):
		return core.ToolResult{Code: "TIMEOUT", Summary: "读取目录超时", Retryable: true}, nil
	default:
		return core.ToolResult{Code: "UNAVAILABLE", Summary: "无法读取目录"}, nil
	}
}

// treeResult 只从实际返回的直接子项生成证据。候选列表不能证明相应目录存在。
func treeResult(repo core.Repo, dir string, access listTreeAccess, listing core.TreeListing) core.ToolResult {
	var names []string
	for _, entry := range listing.Entries {
		if !access.allowsChild(entry.Name, entry.Mode) {
			continue
		}
		name := entry.Name
		if entry.Mode.IsDir() {
			name += "/"
		}
		names = append(names, name)
	}
	// 本地上限按可见路径计算，隐藏项和重复项不能占用名额。上游已截断时仍须保留标记。
	slices.Sort(names)
	names = slices.Compact(names)
	truncated := listing.Truncated || len(names) > listTreeLimit
	if len(names) > listTreeLimit {
		names = names[:listTreeLimit]
	}
	if len(names) == 0 {
		if truncated {
			// 上游返回不完整，未看到条目不足以断言本次授权下没有内容。
			return core.ToolResult{Code: "UNAVAILABLE", Summary: "目录响应不完整，无法确认可见子项", Truncated: true}
		}
		return core.ToolResult{Code: "EMPTY", Summary: "未找到可见的直接子项"}
	}
	return core.ToolResult{
		Code: "OK", Summary: "已列出可见的直接子项", Truncated: truncated,
		Evidence: []core.Evidence{{
			Kind: "tree", Repo: repo.Name, SHA: repo.SHA, Path: dir, Text: strings.Join(names, "\n"),
		}},
	}
}
