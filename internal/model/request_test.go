package model

import (
	"errors"
	"reflect"
	"testing"

	"github.com/eino-contrib/jsonschema"
	"github.com/openai/openai-go/v3"

	"xunznux.top/repopilot/internal/core"
)

const listTreeDescription = "列出当前授权仓库中指定目录的直接子项，根目录使用点号。"

func testListTreeSpec() core.ToolSpec {
	return core.ToolSpec{
		Name:        "list_tree",
		Description: listTreeDescription,
		Params: core.NewParamsOneOfByParams(map[string]*core.ParameterInfo{
			"path": {Type: core.TypeString, MinLength: 1, Required: true},
		}),
	}
}

// 组装测试和 HTTP 测试共用协议预期，独立于 SDK 的请求转换逻辑。
func wantListTreeRequest(modelID string) map[string]any {
	return map[string]any{
		"model":    modelID,
		"messages": []any{map[string]any{"role": "user", "content": "请查询仓库根目录。"}},
		"tools": []any{map[string]any{
			"type": "function",
			"function": map[string]any{
				"name":        "list_tree",
				"description": listTreeDescription,
				"parameters":  wantListTreeParameters(),
			},
		}},
		"tool_choice": map[string]any{
			"type": "function", "function": map[string]any{"name": "list_tree"},
		},
	}
}

func TestBuildRequest(t *testing.T) {
	listTree := testListTreeSpec()
	// 只点名 list_tree 时，额外声明 read_file 不应改变发给模型的任何字段。
	wantListTree := wantListTreeRequest("example-model")
	for _, tc := range []struct {
		name   string         // 请求组装场景。
		prompt string         // 写入本次用户消息的正文。
		opts   []core.Option  // 本次请求的工具声明及选择策略。
		want   map[string]any // SDK 编码后应发送的完整 JSON 对象，用于发现遗漏或多发的字段。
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
		name     string         // 请求校验失败的场景。
		modelID  string         // 待校验的模型名，空白值应在组装前被拒绝。
		messages []core.Message // 待转换的消息历史，空历史应被拒绝。
		opts     []core.Option  // 构造无效工具选择或参数定义的请求选项。
		wantErr  error          // 错误链中应能用 errors.Is 匹配的校验错误。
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
