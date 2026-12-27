package model

import (
	"errors"
	"reflect"
	"testing"

	"github.com/eino-contrib/jsonschema"
	"github.com/openai/openai-go/v3"

	"xunznux.top/repopilot/internal/core"
)

func TestBuildRequest(t *testing.T) {
	const desc = "列出当前授权仓库中指定目录的直接子项，根目录使用点号。"
	listTree := core.ToolSpec{
		Name:        "list_tree",
		Description: desc,
		Params: core.NewParamsOneOfByParams(map[string]*core.ParameterInfo{
			"path": {Type: core.TypeString, MinLength: 1, Required: true},
		}),
	}
	// 只点名 list_tree 时，额外声明 read_file 不应改变发给模型的任何字段。
	wantListTree := map[string]any{
		"model":    "example-model",
		"messages": []any{map[string]any{"role": "user", "content": "请查询仓库根目录。"}},
		"tools": []any{map[string]any{
			"type": "function",
			"function": map[string]any{
				"name":        "list_tree",
				"description": desc,
				"parameters":  wantListTreeParameters(),
			},
		}},
		"tool_choice": map[string]any{
			"type": "function", "function": map[string]any{"name": "list_tree"},
		},
	}
	for _, tc := range []struct {
		name   string
		prompt string
		opts   []core.Option
		want   map[string]any
	}{
		{
			name:   "普通请求省略工具字段",
			prompt: "请简短回复你好。",
			want: map[string]any{
				"model":    "example-model",
				"messages": []any{map[string]any{"role": "user", "content": "请简短回复你好。"}},
			},
		},
		{
			name:   "按名称强制调用 list_tree",
			prompt: "请查询仓库根目录。",
			opts: []core.Option{
				core.WithTools([]core.ToolSpec{listTree}),
				core.WithToolChoice(core.ToolChoiceForced, "list_tree"),
			},
			want: wantListTree,
		},
		{
			name:   "声明多个工具时只发送点名的 list_tree",
			prompt: "请查询仓库根目录。",
			opts: []core.Option{
				core.WithTools([]core.ToolSpec{{Name: "read_file"}, listTree}),
				core.WithToolChoice(core.ToolChoiceForced, "list_tree"),
			},
			want: wantListTree,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			messages := []core.Message{{Role: core.RoleUser, Content: tc.prompt}}
			req, err := buildRequest("example-model", messages, tc.opts...)
			if err != nil {
				t.Fatal(err)
			}
			// 对比整个请求，捕获多发的空字段或按名调用退化为 "required" 的情况。
			if got := sdkJSONBody(t, req); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("SDK 请求 = %#v，期望 %#v", got, tc.want)
			}
		})
	}
}

func TestBuildRequestInvalid(t *testing.T) {
	messages := []core.Message{{Role: core.RoleUser, Content: "查询目录"}}
	invalidTool := core.ToolSpec{
		Name:   "list_tree",
		Params: core.NewParamsOneOfByJSONSchema(&jsonschema.Schema{Type: "string"}),
	}
	for _, tc := range []struct {
		name     string
		modelID  string
		messages []core.Message
		opts     []core.Option
		wantErr  error
	}{
		{"空白模型 ID", " \t", messages, nil, errEmptyModelID},
		{"强制调用未声明的工具", "model", messages, []core.Option{
			core.WithToolChoice(core.ToolChoiceForced, "list_tree"),
		}, core.ErrInvalidModelOptions},
		{"空历史", "model", nil, nil, errEmptyMessages},
		{"无效参数定义", "model", messages, []core.Option{
			core.WithTools([]core.ToolSpec{invalidTool}),
		}, core.ErrInvalidToolSchema},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := buildRequest(tc.modelID, tc.messages, tc.opts...)
			if !errors.Is(err, tc.wantErr) || !reflect.DeepEqual(got, openai.ChatCompletionNewParams{}) {
				t.Fatalf("期望请求零值和 %v，得到 %+v, %v", tc.wantErr, got, err)
			}
		})
	}
}
