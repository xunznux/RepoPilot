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
	tools map[string]core.Tool
	specs []core.ToolSpec
}

// NewRegistry 创建空的工具注册表。
func NewRegistry() *Registry {
	return &Registry{}
}

// Register 以工具自身声明的名称注册，失败时保留原有映射和声明顺序。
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

// Lookup 按原名精确查找。调用方仍需检查本轮候选范围和访问权限。
func (r *Registry) Lookup(name string) (core.Tool, error) {
	tool, ok := r.tools[name]
	if !ok {
		// 名称可能来自模型，查找失败不回显输入，也不回退到其他工具。
		return nil, ErrUnknownTool
	}
	return tool, nil
}

// Specs 返回按注册顺序排列的声明副本。与 core.WithTools 一致，嵌套的 Params 按只读共享。
func (r *Registry) Specs() []core.ToolSpec {
	return slices.Clone(r.specs)
}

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
