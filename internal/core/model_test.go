package core

import (
	"errors"
	"reflect"
	"slices"
	"testing"
)

func TestResolveOptions(t *testing.T) {
	tools := []ToolSpec{{Name: "list_tree"}}
	list := WithTools(tools)
	force := WithToolChoice(ToolChoiceForced, "list_tree")
	named := Options{Tools: tools, ToolChoice: ToolChoiceForced, AllowedToolNames: []string{"list_tree"}}
	forbid := WithToolChoice(ToolChoiceForbidden)

	all := []ToolSpec{{Name: "list_tree"}, {Name: "read_file"}, {Name: "search"}}
	allTools := WithTools(all)
	names := []string{"read_file", "list_tree"}
	autoSubset := WithToolChoice(ToolChoiceAuto, names...)
	forceSubset := WithToolChoice(ToolChoiceForced, names...)

	for _, tc := range []struct {
		name string   // 工具选择和候选名单的组合场景。
		opts []Option // 按顺序传给 ResolveOptions 的配置操作。
		want Options  // 所有操作生效后期望得到的完整请求配置。
	}{
		{"普通文本", nil, Options{ToolChoice: ToolChoiceAuto}},
		{"指定函数", []Option{list, force}, named},
		{"先指定再声明", []Option{force, list}, named},
		{"带工具默认自动选择", []Option{list}, Options{Tools: tools, ToolChoice: ToolChoiceAuto}},
		{"未声明工具也可禁止调用", []Option{forbid}, Options{ToolChoice: ToolChoiceForbidden}},
		{"禁止调用仍保留工具声明", []Option{forbid, list}, Options{Tools: tools, ToolChoice: ToolChoiceForbidden}},
		{"从强制切到禁止清除名称", []Option{list, force, forbid}, Options{Tools: tools, ToolChoice: ToolChoiceForbidden}},
		{"从禁止切回自动", []Option{list, forbid, WithToolChoice(ToolChoiceAuto)}, Options{Tools: tools, ToolChoice: ToolChoiceAuto}},
		{"恢复自动选择并清除名称", []Option{list, force, WithToolChoice(ToolChoiceAuto)}, Options{Tools: tools, ToolChoice: ToolChoiceAuto}},
		{"清除工具", []Option{list, WithTools(nil), {}}, Options{ToolChoice: ToolChoiceAuto}},
		{"自动选择单个候选", []Option{allTools, WithToolChoice(ToolChoiceAuto, "search")}, Options{Tools: all, ToolChoice: ToolChoiceAuto, AllowedToolNames: []string{"search"}}},
		{"自动选择子集", []Option{allTools, autoSubset}, Options{Tools: all, ToolChoice: ToolChoiceAuto, AllowedToolNames: names}},
		{"强制选择子集", []Option{forceSubset, allTools}, Options{Tools: all, ToolChoice: ToolChoiceForced, AllowedToolNames: names}},
		{"清除名单后强制从全部工具中选择", []Option{allTools, forceSubset, WithToolChoice(ToolChoiceForced)}, Options{Tools: all, ToolChoice: ToolChoiceForced}},
		{"替换名单", []Option{allTools, autoSubset, WithToolChoice(ToolChoiceForced, "search")}, Options{Tools: all, ToolChoice: ToolChoiceForced, AllowedToolNames: []string{"search"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ResolveOptions(tc.opts...)
			if err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("ResolveOptions() = %+v, %v，期望 %+v, nil", got, err, tc.want)
			}
		})
	}
}

func TestResolveOptionsRejectsInvalidConfig(t *testing.T) {
	list := WithTools([]ToolSpec{{Name: "list_tree"}})
	force := WithToolChoice(ToolChoiceForced, "list_tree")
	for name, opts := range map[string][]Option{
		"空白工具名":      {WithTools([]ToolSpec{{Name: " "}})},
		"重复声明":       {WithTools([]ToolSpec{{Name: "a"}, {Name: "a"}})},
		"未声明工具":      {force},
		"工具被替换":      {list, force, WithTools([]ToolSpec{{Name: "read_file"}})},
		"强制但无工具":     {WithToolChoice(ToolChoiceForced)},
		"强制空名称":      {list, WithToolChoice(ToolChoiceForced, "")},
		"强制名单含未声明工具": {list, WithToolChoice(ToolChoiceForced, "list_tree", "read_file")},
		"自动名单含未声明工具": {list, WithToolChoice(ToolChoiceAuto, "read_file")},
		"候选名空白":      {list, WithToolChoice(ToolChoiceAuto, "list_tree", " ")},
		"候选名重复":      {list, WithToolChoice(ToolChoiceForced, "list_tree", "list_tree")},
		"禁止时指定名称":    {list, WithToolChoice(ToolChoiceForbidden, "list_tree")},
		"未知策略":       {list, WithToolChoice("unknown")},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := ResolveOptions(opts...); !errors.Is(err, ErrInvalidModelOptions) {
				t.Fatalf("期望 ErrInvalidModelOptions，得到 %v", err)
			}
		})
	}
}

func TestOptionsIsolateRequests(t *testing.T) {
	tools := []ToolSpec{{Name: "list_tree"}, {Name: "read_file"}}
	names := []string{"list_tree", "read_file"}
	opts := []Option{WithTools(tools), WithToolChoice(ToolChoiceForced, names...)}
	tools[0].Name, names[0] = "changed", "changed"

	// 同一组选项可并发复用，修改某次解析得到的切片不影响其他请求。
	for range 8 {
		t.Run("复用选项", func(t *testing.T) {
			t.Parallel()
			got, err := ResolveOptions(opts...)
			if err != nil || len(got.Tools) != 2 || got.Tools[0].Name != "list_tree" ||
				!slices.Equal(got.AllowedToolNames, []string{"list_tree", "read_file"}) {
				t.Fatalf("工具选择被其他请求修改：%+v, %v", got, err)
			}
			got.Tools[0].Name = "local"
			got.AllowedToolNames[1] = "local"
		})
	}
}
