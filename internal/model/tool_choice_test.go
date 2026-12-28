package model

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/openai/openai-go/v3"

	"xunznux.top/repopilot/internal/core"
)

func TestToToolChoice(t *testing.T) {
	list := core.WithTools([]core.ToolSpec{{Name: "list_tree"}})
	both := core.WithTools([]core.ToolSpec{{Name: "list_tree"}, {Name: "read_file"}})
	forbid := core.WithToolChoice(core.ToolChoiceForbidden)
	for _, tc := range []struct {
		name string
		opts []core.Option
		want any // nil 表示请求中必须省略 tool_choice。
	}{
		{"普通文本", nil, nil},
		{"无工具且禁止调用", []core.Option{forbid}, nil},
		{"声明工具默认自动选择", []core.Option{list}, "auto"},
		{"自动选择单个候选", []core.Option{both, core.WithToolChoice(core.ToolChoiceAuto, "read_file")}, "auto"},
		{"禁止调用已声明工具", []core.Option{list, forbid}, "none"},
		{"强制但未指定名称", []core.Option{list, core.WithToolChoice(core.ToolChoiceForced)}, "required"},
		{"强制从多个候选中选择", []core.Option{both, core.WithToolChoice(core.ToolChoiceForced, "list_tree", "read_file")}, "required"},
		{
			"按名强制调用",
			[]core.Option{both, core.WithToolChoice(core.ToolChoiceForced, "read_file")},
			map[string]any{"type": "function", "function": map[string]any{"name": "read_file"}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts, err := core.ResolveOptions(tc.opts...)
			if err != nil {
				t.Fatal(err)
			}
			assertToolChoiceJSON(t, toToolChoice(opts), tc.want)
		})
	}
}

func TestNamedToolChoice(t *testing.T) {
	list := core.WithTools([]core.ToolSpec{{Name: "list_tree"}})
	both := core.WithTools([]core.ToolSpec{{Name: "list_tree"}, {Name: "read_file"}})
	for _, tc := range []struct {
		name     string
		tools    core.Option
		choice   core.Option
		wantName string // 空字符串表示本分支不适用。
	}{
		{"按名强制调用", list, core.WithToolChoice(core.ToolChoiceForced, "list_tree"), "list_tree"},
		{"指定第二个工具", both, core.WithToolChoice(core.ToolChoiceForced, "read_file"), "read_file"},
		{"强制但有多个候选", both, core.WithToolChoice(core.ToolChoiceForced, "list_tree", "read_file"), ""},
		{"仅声明一个工具但未指定名称", list, core.WithToolChoice(core.ToolChoiceForced), ""},
		{"自动且只有一个候选", list, core.WithToolChoice(core.ToolChoiceAuto, "list_tree"), ""},
		{"禁止调用", list, core.WithToolChoice(core.ToolChoiceForbidden), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts, err := core.ResolveOptions(tc.tools, tc.choice)
			if err != nil {
				t.Fatal(err)
			}
			got, ok := namedToolChoice(opts)
			if tc.wantName == "" {
				if ok || !reflect.DeepEqual(got, openai.ChatCompletionToolChoiceOptionUnionParam{}) {
					t.Fatalf("期望零值和 false，得到 %+v, %t", got, ok)
				}
				return
			}
			if !ok {
				t.Fatal("未识别按名称强制调用")
			}
			assertToolChoiceJSON(t, got, map[string]any{
				"type": "function", "function": map[string]any{"name": tc.wantName},
			})
		})
	}
}

// 只验证 SDK 在请求中如何编码 tool_choice，不创建客户端或发送请求。
func TestSDKToolChoiceJSON(t *testing.T) {
	named := openai.ToolChoiceOptionFunctionToolChoice(
		openai.ChatCompletionNamedToolChoiceFunctionParam{Name: "list_tree"},
	)
	for _, tc := range []struct {
		name   string
		choice openai.ChatCompletionToolChoiceOptionUnionParam
		want   any // 未设置时字段应完全省略。
	}{
		{name: "省略"},
		{
			name:   "必须调用工具",
			choice: openai.ChatCompletionToolChoiceOptionUnionParam{OfAuto: openai.String("required")},
			want:   "required",
		},
		{
			name:   "按名称指定函数",
			choice: named,
			want:   map[string]any{"type": "function", "function": map[string]any{"name": "list_tree"}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assertToolChoiceJSON(t, tc.choice, tc.want)
		})
	}
}

func assertToolChoiceJSON(t *testing.T, choice openai.ChatCompletionToolChoiceOptionUnionParam, want any) {
	t.Helper()
	data, err := json.Marshal(openai.ChatCompletionNewParams{ToolChoice: choice})
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err := json.Unmarshal(data, &body); err != nil {
		t.Fatal(err)
	}
	got, present := body["tool_choice"]
	if present != (want != nil) || !reflect.DeepEqual(got, want) {
		t.Fatalf("tool_choice 存在=%t，值=%v，期望=%v", present, got, want)
	}
}

func TestSDKToolChoiceRejectsMultipleVariants(t *testing.T) {
	choice := openai.ToolChoiceOptionFunctionToolChoice(
		openai.ChatCompletionNamedToolChoiceFunctionParam{Name: "list_tree"},
	)
	choice.OfAuto = openai.String("required")
	if _, err := json.Marshal(choice); err == nil {
		t.Fatal("同时设置字符串和指定函数分支时，序列化应失败")
	}
}
