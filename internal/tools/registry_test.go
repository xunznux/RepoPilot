package tools_test

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"xunznux.top/repopilot/internal/core"
	"xunznux.top/repopilot/internal/tools"
)

type stubTool struct {
	spec  core.ToolSpec // 测试工具提供的声明，描述也用来区分同名实例的执行结果。
	calls int           // 该实例实际执行的次数，注册和查找不应增加计数。
}

func (s *stubTool) Spec() core.ToolSpec { return s.spec }

func (s *stubTool) Execute(context.Context, core.Scope, json.RawMessage) (core.ToolResult, error) {
	s.calls++
	return core.ToolResult{Code: "OK", Summary: s.spec.Description}, nil
}

func TestRegistryDuplicateKeepsOriginal(t *testing.T) {
	r := tools.NewRegistry()
	first := &stubTool{spec: core.ToolSpec{Name: "list_tree", Description: "原工具"}}
	second := &stubTool{spec: core.ToolSpec{Name: "list_tree", Description: "同名工具"}}
	if err := r.Register(first); err != nil {
		t.Fatal(err)
	}
	if err := r.Register(second); !errors.Is(err, tools.ErrDuplicateTool) {
		t.Fatalf("重复注册应返回 ErrDuplicateTool，得到 %v", err)
	}
	if specs := r.Specs(); !slices.Equal(specs, []core.ToolSpec{first.spec}) {
		t.Fatalf("重复注册改变了工具声明：%+v", specs)
	}

	// 同名覆盖也会让表长保持为 1，必须沿模型返回的名字查回并执行原对象。
	call := core.FunctionCall{Name: "list_tree", Arguments: json.RawMessage(`{"path":"."}`)}
	tool, err := r.Lookup(call.Name)
	if err != nil {
		t.Fatal(err)
	}
	if first.calls != 0 || second.calls != 0 {
		t.Fatal("注册和查找阶段不应执行工具")
	}
	result, err := tool.Execute(t.Context(), core.Scope{}, call.Arguments)
	if err != nil || result.Summary != "原工具" || first.calls != 1 || second.calls != 0 {
		t.Fatalf("应只执行原工具一次，得到 %+v，%v，次数 %d/%d", result, err, first.calls, second.calls)
	}
}

func TestRegistryRejectsInvalidTools(t *testing.T) {
	var r tools.Registry
	for _, tc := range []struct {
		name string    // 工具不可注册的原因。
		tool core.Tool // 待拒绝的接口值，覆盖空接口、空指针和无效名称。
	}{
		{"空接口", nil},
		{"空指针装入接口", (*stubTool)(nil)},
		{"空名称", &stubTool{}},
		{"空白名称", &stubTool{spec: core.ToolSpec{Name: " \t\n"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := r.Register(tc.tool); !errors.Is(err, tools.ErrInvalidTool) {
				t.Fatalf("应返回 ErrInvalidTool，得到 %v", err)
			}
			if len(r.Specs()) != 0 {
				t.Fatal("注册失败不应留下声明")
			}
		})
	}
	if got, err := r.Lookup(""); got != nil || !errors.Is(err, tools.ErrUnknownTool) {
		t.Fatalf("注册失败不应留下空名称映射：%v，%v", got, err)
	}
}

func TestRegistryZeroValue(t *testing.T) {
	var r tools.Registry
	if got, err := r.Lookup("list_tree"); got != nil || !errors.Is(err, tools.ErrUnknownTool) {
		t.Fatalf("空表查找应返回 ErrUnknownTool：%v，%v", got, err)
	}

	// 包装工具可以按值实现接口，空值检查不能对结构体直接调用 IsNil。
	type wrapper struct {
		core.Tool // 嵌入工具接口，使包装后的结构体值也能直接注册。
	}
	tool := wrapper{&stubTool{spec: core.ToolSpec{Name: "list_tree"}}}
	if err := r.Register(tool); err != nil {
		t.Fatal(err)
	}
	if got, err := r.Lookup("list_tree"); err != nil || got != tool {
		t.Fatalf("应保留注册的值类型工具：%v，%v", got, err)
	}
}

func TestRegistryUnknownTool(t *testing.T) {
	r := tools.NewRegistry()
	if err := r.Register(&stubTool{spec: core.ToolSpec{Name: "list_tree"}}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"", "LIST_TREE", "list_tree ", "untrusted-name"} {
		got, err := r.Lookup(name)
		if got != nil || !errors.Is(err, tools.ErrUnknownTool) {
			t.Fatalf("查找 %q 应返回 nil 和 ErrUnknownTool，得到 %v，%v", name, got, err)
		}
		if strings.Contains(err.Error(), "untrusted-name") {
			t.Fatal("错误不应回显模型提供的未知名称")
		}
	}
}

func TestRegistrySpecs(t *testing.T) {
	r := tools.NewRegistry()
	// 刻意逆字典序注册，确保声明顺序取决于装配顺序。
	read := &stubTool{spec: core.ToolSpec{Name: "read_file", Description: "读取文件"}}
	tree := &stubTool{spec: core.ToolSpec{
		Name: "list_tree",
		Params: core.NewParamsOneOfByParams(map[string]*core.ParameterInfo{
			"path": {Type: core.TypeString, Required: true, MinLength: 1},
		}),
	}}
	want := []core.ToolSpec{read.spec, tree.spec}
	for _, tool := range []*stubTool{read, tree} {
		if err := r.Register(tool); err != nil {
			t.Fatal(err)
		}
	}

	// 修改替身后续提供的描述，检查注册时取得的声明是否保留。
	read.spec.Description = "后续描述"
	specs := r.Specs()
	if !slices.Equal(specs, want) {
		t.Fatalf("注册时的声明或顺序丢失：%+v", specs)
	}
	specs[0].Name = "changed"
	specs[1].Params = nil
	opts, err := core.ResolveOptions(core.WithTools(r.Specs()), core.WithToolChoice(core.ToolChoiceForced, "list_tree"))
	if err != nil || !slices.Equal(opts.Tools, want) {
		t.Fatalf("调用方修改影响了后续模型声明：%+v，%v", opts.Tools, err)
	}
	if got, err := r.Lookup("list_tree"); err != nil || got != tree {
		t.Fatalf("应按名称找到第二个工具，得到 %v，%v", got, err)
	}
}

func TestRegistryConcurrentReaders(t *testing.T) {
	r := tools.NewRegistry()
	tool := &stubTool{spec: core.ToolSpec{Name: "list_tree"}}
	if err := r.Register(tool); err != nil {
		t.Fatal(err)
	}
	for range 8 {
		t.Run("独立读取", func(t *testing.T) {
			t.Parallel()
			got, err := r.Lookup("list_tree")
			specs := r.Specs()
			if err != nil || got != tool || len(specs) != 1 || specs[0] != tool.spec {
				t.Fatalf("读到不一致的工具或声明：%v，%+v，%v", got, specs, err)
			}
			specs[0].Name = t.Name()
		})
	}
}
