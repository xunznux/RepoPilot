package model

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/openai/openai-go/v3"

	"xunznux.top/repopilot/internal/core"
)

func TestToMessages(t *testing.T) {
	const args = `{"path":"."}`
	const result = `{"code":"OK","summary":"找到目录 compose"}`
	history := []core.Message{
		{Role: core.RoleSystem, Content: "依据工具结果回答。"},
		{Role: core.RoleUser, Content: "根目录有 compose 吗？"},
		{
			Role: core.RoleAssistant, Content: "我先查看目录。",
			ToolCalls: []core.ToolCall{{
				ID: "call_1", Function: core.FunctionCall{Name: "list_tree", Arguments: json.RawMessage(args)},
			}},
			ResponseMeta: &core.ResponseMeta{FinishReason: "tool_calls"},
		},
		{Role: core.RoleTool, ToolCallID: "call_1", Content: result},
		{Role: core.RoleAssistant, Content: "有 compose 目录。", ResponseMeta: &core.ResponseMeta{FinishReason: "stop"}},
		{Role: core.RoleUser, Content: "里面有什么？"},
	}
	got, err := toMessages(history)
	if err != nil {
		t.Fatal(err)
	}
	body := sdkJSONBody(t, openai.ChatCompletionNewParams{Messages: got})
	want := []any{
		map[string]any{"role": "system", "content": "依据工具结果回答。"},
		map[string]any{"role": "user", "content": "根目录有 compose 吗？"},
		map[string]any{
			"role": "assistant", "content": "我先查看目录。",
			"tool_calls": []any{map[string]any{
				"id": "call_1", "type": "function",
				"function": map[string]any{"name": "list_tree", "arguments": args},
			}},
		},
		map[string]any{"role": "tool", "tool_call_id": "call_1", "content": result},
		map[string]any{"role": "assistant", "content": "有 compose 目录。"},
		map[string]any{"role": "user", "content": "里面有什么？"},
	}
	if !reflect.DeepEqual(body["messages"], want) {
		t.Fatalf("messages = %#v，期望 %#v", body["messages"], want)
	}
}

func TestToMessagesEmpty(t *testing.T) {
	for _, history := range [][]core.Message{nil, {}} {
		if got, err := toMessages(history); got != nil || !errors.Is(err, errEmptyMessages) {
			t.Fatalf("空历史应返回 nil 和 errEmptyMessages，得到 %v, %v", got, err)
		}
	}
}

func TestToMessagesInvalid(t *testing.T) {
	for _, tc := range []struct {
		name string       // 历史消息转换失败的场景。
		msg  core.Message // 插入历史下标 1 的无效消息，用于检查错误位置和整批拒绝。
		want error        // 错误链中应保留的消息转换错误。
	}{
		{"未知角色", core.Message{Role: "unknown"}, errNotTextMessage},
		{"工具结果缺少 ID", core.Message{Role: core.RoleTool}, errInvalidToolResultMessage},
		{"助手调用参数错误", core.Message{
			Role: core.RoleAssistant,
			ToolCalls: []core.ToolCall{{
				ID: "call_1", Function: core.FunctionCall{Name: "list_tree", Arguments: json.RawMessage("private-args")},
			}},
		}, errInvalidToolCallMessage},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.msg.Content = "private-content"
			got, err := toMessages([]core.Message{
				{Role: core.RoleUser, Content: "查看目录"}, tc.msg, {Role: core.RoleUser, Content: "继续"},
			})
			if got != nil || !errors.Is(err, tc.want) {
				t.Fatalf("期望整批失败并保留 %v，得到 %v, %v", tc.want, got, err)
			}
			if !strings.Contains(err.Error(), "messages[1]") || strings.Contains(err.Error(), "private-") {
				t.Fatalf("错误应包含消息下标且不含原文：%v", err)
			}
			if tc.want == errInvalidToolCallMessage && !strings.Contains(err.Error(), "tool_calls[0]") {
				t.Fatalf("错误缺少工具调用下标：%v", err)
			}
		})
	}
}

func TestToTextMessage(t *testing.T) {
	meta := core.ResponseMeta{
		ModelID: "example-v1", FinishReason: "stop",
		Usage: &core.TokenUsage{PromptTokens: 10, CompletionTokens: 2, TotalTokens: 12},
	}
	for _, tc := range []struct {
		role string       // 普通文本的协议角色，system 为系统指令，user 为用户输入，assistant 为助手回复。
		msg  core.Message // 待转换的文本消息，响应元数据应留在本地。
	}{
		{"system", core.Message{Role: core.RoleSystem, Content: "只回答 Go 问题。"}},
		{"user", core.Message{Role: core.RoleUser, Content: "  解释这段代码：\n\tfmt.Println(\"你好\")\n"}},
		{"assistant", core.Message{Role: core.RoleAssistant, Content: "输出你好。", ResponseMeta: &meta}},
	} {
		t.Run(tc.role, func(t *testing.T) {
			got, err := toTextMessage(tc.msg)
			if err != nil {
				t.Fatal(err)
			}
			body := sdkJSONBody(t, openai.ChatCompletionNewParams{
				Messages: []openai.ChatCompletionMessageParamUnion{got},
			})
			// 比较完整消息，额外回传模型标识、用量等字段也应失败。
			want := []any{map[string]any{"role": tc.role, "content": tc.msg.Content}}
			if !reflect.DeepEqual(body["messages"], want) {
				t.Fatalf("messages = %#v，期望 %#v", body["messages"], want)
			}
		})
	}
}

func TestToTextMessageRejectsNonText(t *testing.T) {
	for _, tc := range []struct {
		name string       // 普通文本转换的拒绝场景。
		msg  core.Message // 角色不受支持或带有工具调用、结果关联信息的消息。
	}{
		{"未知角色", core.Message{Role: "unknown"}},
		{"工具结果有正文也不能当普通文本", core.Message{Role: core.RoleTool, Content: "README.md", ToolCallID: "call_1"}},
		{"工具结果缺少调用 ID", core.Message{Role: core.RoleTool}},
		{"用户消息携带调用 ID", core.Message{Role: core.RoleUser, ToolCallID: "call_1"}},
		{"助手同时返回正文和工具调用", core.Message{
			Role: core.RoleAssistant, Content: "我先查看目录。",
			ToolCalls: []core.ToolCall{{ID: "call_1", Function: core.FunctionCall{Name: "list_tree"}}},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := toTextMessage(tc.msg)
			if !errors.Is(err, errNotTextMessage) || !reflect.DeepEqual(got, openai.ChatCompletionMessageParamUnion{}) {
				t.Fatalf("期望零值和 errNotTextMessage，得到 %+v, %v", got, err)
			}
		})
	}
}

func TestToToolCallMessage(t *testing.T) {
	// 空白、引号和大整数都应保留，不能把参数解码为 map 再重新编码。
	const first = ` { "path": ".", "limit": 9007199254740993 } `
	const second = `{"path":"目录/\"示例\""}`
	calls := []core.ToolCall{
		{ID: "call_1", Function: core.FunctionCall{Name: "list_tree", Arguments: json.RawMessage(first)}},
		{ID: "call_2", Function: core.FunctionCall{Name: "list_tree", Arguments: json.RawMessage(second)}},
	}
	wantCalls := []any{
		map[string]any{"id": "call_1", "type": "function", "function": map[string]any{"name": "list_tree", "arguments": first}},
		map[string]any{"id": "call_2", "type": "function", "function": map[string]any{"name": "list_tree", "arguments": second}},
	}
	for _, tc := range []struct {
		name    string // 助手调用消息的编码场景。
		content string // 随调用发送的助手正文，为空时应省略 content 字段。
		count   int    // 从调用列表头部选取的项数，用于核对同名调用的顺序。
	}{
		{"只有调用时省略正文", "", 1},
		{"保留正文和同名调用的顺序", "我先查看目录。", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := toToolCallMessage(core.Message{
				Role: core.RoleAssistant, Content: tc.content, ToolCalls: calls[:tc.count],
				ResponseMeta: &core.ResponseMeta{FinishReason: "tool_calls"},
			})
			if err != nil {
				t.Fatal(err)
			}
			body := sdkJSONBody(t, openai.ChatCompletionNewParams{
				Messages: []openai.ChatCompletionMessageParamUnion{got},
			})
			want := map[string]any{"role": "assistant", "tool_calls": wantCalls[:tc.count]}
			if tc.content != "" {
				want["content"] = tc.content
			}
			if !reflect.DeepEqual(body["messages"], []any{want}) {
				t.Fatalf("messages = %#v，期望仅包含 %#v", body["messages"], want)
			}
		})
	}
}

func TestToToolCallMessageInvalid(t *testing.T) {
	valid := core.ToolCall{ID: "call_1", Function: core.FunctionCall{Name: "list_tree", Arguments: json.RawMessage("{}")}}
	for _, tc := range []struct {
		name string       // 助手调用消息的结构错误。
		msg  core.Message // 角色、结果 ID 或调用列表不符合调用消息约束的输入。
	}{
		{"角色不符", core.Message{Role: core.RoleUser, ToolCalls: []core.ToolCall{valid}}},
		{"混入结果 ID", core.Message{Role: core.RoleAssistant, ToolCallID: "call_1", ToolCalls: []core.ToolCall{valid}}},
		{"空调用列表", core.Message{Role: core.RoleAssistant}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := toToolCallMessage(tc.msg)
			if !errors.Is(err, errInvalidToolCallMessage) || !reflect.DeepEqual(got, openai.ChatCompletionMessageParamUnion{}) {
				t.Fatalf("期望零值和工具调用消息错误，得到 %+v, %v", got, err)
			}
		})
	}

	for _, tc := range []struct {
		name     string // 第二项调用的异常场景。
		id       string // 调用编号，空白值不能用于关联结果。
		function string // 工具的函数名，留空时应拒绝调用。
		args     string // 转为 json.RawMessage 的实参原文，必须能解析为 JSON 对象。
	}{
		{"空白调用 ID", " ", "list_tree", "{}"},
		{"缺少函数名", "call_2", "", "{}"},
		{"缺少参数", "call_2", "list_tree", ""},
		{"非法 JSON", "call_2", "list_tree", "{\"path\":\"private-path\""},
		{"重复编码的对象", "call_2", "list_tree", "\"{}\""},
		{"数组", "call_2", "list_tree", "[]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := core.ToolCall{ID: tc.id, Function: core.FunctionCall{Name: tc.function, Arguments: json.RawMessage(tc.args)}}
			got, err := toToolCallMessage(core.Message{Role: core.RoleAssistant, ToolCalls: []core.ToolCall{valid, bad}})
			if !errors.Is(err, errInvalidToolCallMessage) || !reflect.DeepEqual(got, openai.ChatCompletionMessageParamUnion{}) {
				t.Fatalf("期望整条消息转换失败，得到 %+v, %v", got, err)
			}
			if !strings.Contains(err.Error(), "tool_calls[1]") || strings.Contains(err.Error(), "private-path") {
				t.Fatalf("错误应指出调用位置且不含原始参数：%v", err)
			}
		})
	}
}

func TestToToolResultMessage(t *testing.T) {
	for _, tc := range []struct {
		name    string // 工具结果消息的编码场景。
		id      string // 应原样写入 tool_call_id 的调用编号，包括前导零。
		content string // 应原样写入 content 的结果正文，空字符串也须保留。
	}{
		{"保留 JSON 结果原文", "call_1", `{"code":"OK","summary":"找到目录 compose"}`},
		{"保留数字形式的调用 ID", "007", "第一行\n第二行"},
		{"空正文仍保留字段", "call_3", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := toToolResultMessage(core.Message{
				Role: core.RoleTool, ToolCallID: tc.id, Content: tc.content,
			})
			if err != nil {
				t.Fatal(err)
			}
			body := sdkJSONBody(t, openai.ChatCompletionNewParams{
				Messages: []openai.ChatCompletionMessageParamUnion{got},
			})
			want := []any{map[string]any{"role": "tool", "tool_call_id": tc.id, "content": tc.content}}
			if !reflect.DeepEqual(body["messages"], want) {
				t.Fatalf("messages = %#v，期望 %#v", body["messages"], want)
			}
		})
	}
}

func TestToToolResultMessageInvalid(t *testing.T) {
	for _, tc := range []struct {
		name string       // 工具结果消息的拒绝场景。
		msg  core.Message // 角色、关联编号或调用列表不符合工具结果约束的输入。
	}{
		{"角色不符", core.Message{Role: core.RoleAssistant, ToolCallID: "call_1"}},
		{"缺少调用 ID", core.Message{Role: core.RoleTool}},
		{"空白调用 ID", core.Message{Role: core.RoleTool, ToolCallID: " \t"}},
		{"结果混入调用列表", core.Message{Role: core.RoleTool, ToolCallID: "call_1", ToolCalls: []core.ToolCall{{ID: "call_2"}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := toToolResultMessage(tc.msg)
			if !errors.Is(err, errInvalidToolResultMessage) || !reflect.DeepEqual(got, openai.ChatCompletionMessageParamUnion{}) {
				t.Fatalf("期望零值和工具结果消息错误，得到 %+v, %v", got, err)
			}
		})
	}
}
