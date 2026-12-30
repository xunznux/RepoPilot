// Package tools 管理应用装配的工具及其声明。
package tools

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"xunznux.top/repopilot/internal/core"
)

var (
	// ErrInvalidTool 表示工具为空或缺少有效名称。
	ErrInvalidTool = errors.New("工具无效")
	// ErrDuplicateTool 表示该名称已经绑定了一个工具。
	ErrDuplicateTool = errors.New("工具名称重复")
	// ErrUnknownTool 表示请求的工具未注册。
	ErrUnknownTool = errors.New("工具未注册")
)

// Registry 按名称查找工具，按注册顺序提供声明。零值可用，首次注册后不要复制。
// 装配阶段串行注册，完成后可并发调用 Lookup 和 Specs。注册期间不能并发读写。
type Registry struct {
	tools map[string]core.Tool // 用注册时的工具名精确查找执行对象。
	specs []core.ToolSpec      // 按注册顺序保存声明，供调用方选择本轮向模型开放的工具。
}

// NewRegistry
// 输入：无。
// 输出：可立即注册工具的空表 *Registry。
// 逻辑简述：返回零值注册表，首次成功注册时才分配名称映射。
func NewRegistry() *Registry {
	return &Registry{}
}

// Register
// 输入：tool 是待注册的 core.Tool 实例。
// 输出：成功返回 nil，工具无效或重名时分别返回包装了 ErrInvalidTool 或 ErrDuplicateTool 的错误。
// 逻辑简述：检查空值，读取一次 Spec，按原名查重。检查通过后才写入名称映射并按顺序追加声明。
// case：先后注册两个名为 list_tree 的工具，第二次失败，查找仍返回第一个实例。
func (r *Registry) Register(tool core.Tool) error {
	if isNilTool(tool) {
		return fmt.Errorf("%w：工具不能为空", ErrInvalidTool)
	}

	// 用同一次 Spec 的结果建立映射和声明，后续列举时无需再调用工具方法。
	spec := tool.Spec()
	if strings.TrimSpace(spec.Name) == "" {
		return fmt.Errorf("%w：工具名不能为空", ErrInvalidTool)
	}
	// 两处写入前先查重，防止同名工具替换已绑定的执行对象或多出一份声明。
	if _, exists := r.tools[spec.Name]; exists {
		return fmt.Errorf("%w：%q", ErrDuplicateTool, spec.Name)
	}

	if r.tools == nil {
		r.tools = make(map[string]core.Tool)
	}
	r.tools[spec.Name] = tool
	r.specs = append(r.specs, spec)
	return nil
}

// Lookup
// 输入：name 是请求调用的工具名。
// 输出：命中时返回已注册的 core.Tool 和 nil，未命中返回 nil 和 ErrUnknownTool。
// 逻辑简述：按原名精确查表，不执行工具。调用方仍须确认本轮候选范围，工具执行时再检查资源权限。
func (r *Registry) Lookup(name string) (core.Tool, error) {
	tool, ok := r.tools[name]
	if !ok {
		// 名称可能来自模型，查找失败不回显输入，也不回退到其他工具。
		return nil, ErrUnknownTool
	}
	return tool, nil
}

// Specs
// 输入：无显式参数，使用注册表中保存的声明。
// 输出：按注册顺序排列的 []core.ToolSpec。
// 逻辑简述：复制外层切片以隔离调用方的增删和排序，嵌套的 Params 仍按只读方式共享。
func (r *Registry) Specs() []core.ToolSpec {
	return slices.Clone(r.specs)
}

// isNilTool
// 输入：tool 是待检查的 core.Tool 接口值。
// 输出：接口本身或其持有的动态值为 nil 时返回 true，否则返回 false。
// 逻辑简述：先识别空接口，再仅对允许为 nil 的类型调用反射的 IsNil。
// case：将 (*ListTree)(nil) 赋给 core.Tool 后，接口不等于 nil，本函数仍返回 true。
func isNilTool(tool core.Tool) bool {
	// 接口装入空指针后仍不等于 nil。在调用 Spec 前排除空值，避免解引用时崩溃。
	v := reflect.ValueOf(tool)
	switch v.Kind() {
	case reflect.Invalid:
		return true
	case reflect.Chan, reflect.Func, reflect.Map, reflect.Pointer, reflect.Slice:
		return v.IsNil()
	default:
		return false
	}
}
