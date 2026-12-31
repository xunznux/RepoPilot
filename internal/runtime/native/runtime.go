package native

import (
	"context"
	"errors"
	"reflect"
	"slices"

	"xunznux.top/repopilot/internal/core"
)

const (
	askModelCalls = 6  // 每次新提问的模型请求总数，包含最后的回答和可能的格式修正。
	askToolCalls  = 12 // 每次新提问的工具执行总数，包含同轮各项和实际发起的重试。
)

var errMissingRegistry = errors.New("未配置工具注册表")

// ToolRegistry 只提供执行所需的两种读操作。调用方应在装配前完成注册，运行期间保持只读。
type ToolRegistry interface {
	// Specs 返回基础工具声明，嵌套参数定义只读。本轮能否调用由循环按剩余预算判断。
	Specs() []core.ToolSpec
	// Lookup 按名称查找已注册的工具，工具仍须在执行时检查本次授权。
	Lookup(name string) (core.Tool, error)
}

// Runtime 保存装配后不变的依赖。并发运行要求模型、注册表和工具实现本身也支持并发调用。
type Runtime struct {
	model  core.Model                      // 可复用的单次生成实现，工具策略随每次 Generate 单独传递。
	specs  []core.ToolSpec                 // 装配时取得的声明快照，各任务只读共享。
	lookup func(string) (core.Tool, error) // 同一注册表的查找方法，调用编号与剩余额度归各自任务所有。
}

var _ core.Runtime = (*Runtime)(nil)

// NewRuntime
// 输入：应用装配的模型和已完成注册的工具表，允许显式传入没有工具的空表。
// 输出：可以重复调用 Run 的原生运行时，或缺少必要依赖的错误。
// 逻辑简述：从同一注册表取得声明与查找方法，避免两处分别配置。此时不创建任务或请求模型。
func NewRuntime(model core.Model, registry ToolRegistry) (*Runtime, error) {
	if missingDependency(model) {
		return nil, errMissingModel
	}
	if missingDependency(registry) {
		// 缺少注册表属于装配错误，不能悄悄退化为没有工具的问答。
		return nil, errMissingRegistry
	}
	return &Runtime{model: model, specs: slices.Clone(registry.Specs()), lookup: registry.Lookup}, nil
}

// missingDependency
// 输入：待装配的模型或注册表接口。
// 输出：接口为空或持有类型化的 nil 时返回 true。
// 逻辑简述：接口中装入空指针或空函数后仍可能不等于 nil，在首次调用它的方法前拒绝。
func missingDependency(dep any) bool {
	v := reflect.ValueOf(dep)
	switch v.Kind() {
	case reflect.Invalid:
		return true
	case reflect.Chan, reflect.Func, reflect.Map, reflect.Pointer, reflect.Slice:
		return v.IsNil()
	default:
		return false
	}
}

// Run 为这次提问复制授权并建立独立的任务状态。模型和注册表可以复用，历史、证据和余额不跨任务。
//
//	Request → taskState（用户问题、单仓范围、两项初始预算）
//	        → runAndBuildAnswer → runLoop → 核验后的结论或失败原因
//	        ← Answer 和 error（失败时也保留运行编号及允许交付的定位）
func (r *Runtime) Run(ctx context.Context, req core.Request) (core.Answer, error) {
	// Scope 按值传递仍会共享仓库切片和两组路径。固定本次范围，保证提示、工具与引用核验使用同一份授权。
	scope := core.Scope{Repos: slices.Clone(req.Scope.Repos)}
	for i := range scope.Repos {
		repo := &scope.Repos[i]
		repo.Allow = slices.Clone(repo.Allow)
		repo.IndexInclude = slices.Clone(repo.IndexInclude)
	}

	// 新任务的 ID 集合、证据表、修正状态和读取结果都从零值开始，不能从上一次运行复制。
	state := taskState{
		scope:          scope,
		messages:       []core.Message{{Role: core.RoleUser, Content: req.Question}},
		modelRemaining: askModelCalls,
		tools:          taskTools{lookup: r.lookup, remaining: askToolCalls},
	}
	return state.runAndBuildAnswer(ctx, req.RunID, r.model, r.specs)
}
