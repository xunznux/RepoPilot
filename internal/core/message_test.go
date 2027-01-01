package core

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestMessageResponseMeta(t *testing.T) {
	// 本地保存和恢复消息时，未提供用量与明确返回零用量应保持可区分。
	tests := []struct {
		name string  // 响应元数据和用量的组合场景。
		msg  Message // 经 JSON 编码再解码的消息，回读时应保留 nil 和零值的区别。
	}{
		{"用户消息无响应信息", Message{Role: RoleUser, Content: "你好"}},
		{"未返回用量", Message{Role: RoleAssistant, ResponseMeta: &ResponseMeta{FinishReason: "stop"}}},
		{"明确返回零用量", Message{Role: RoleAssistant, ResponseMeta: &ResponseMeta{FinishReason: "stop", Usage: &TokenUsage{}}}},
		{"返回实际模型和用量", Message{Role: RoleAssistant, Content: "你好", ResponseMeta: &ResponseMeta{
			ModelID: "example-v1", FinishReason: "stop",
			Usage: &TokenUsage{PromptTokens: 10, CompletionTokens: 2, TotalTokens: 12},
		}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.msg)
			if err != nil {
				t.Fatal(err)
			}
			var got Message
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got.ResponseMeta, tt.msg.ResponseMeta) {
				t.Fatalf("响应信息回读不一致：%s", data)
			}
		})
	}
}

func TestToolCallArguments(t *testing.T) {
	// 同名调用可以有不同参数。按 ID 核对，确保参数能直接解码为工具入参。
	calls := []ToolCall{
		{
			ID: "call_1",
			Function: FunctionCall{
				Name:      "list_tree",
				Arguments: json.RawMessage(`{"path":"compose"}`),
			},
		},
		{
			ID: "call_2",
			Function: FunctionCall{
				Name:      "list_tree",
				Arguments: json.RawMessage(`{"path":"schema"}`),
			},
		},
	}
	data, err := json.Marshal(calls)
	if err != nil {
		t.Fatal(err)
	}

	// 用具体参数类型回读，若参数被重复编码成字符串，这里会失败。
	var decoded []struct {
		ID       string // 按原始调用编号核对回读的路径。
		Function struct {
			Name      string // 回读的工具注册名，本例两次均为 list_tree。
			Arguments struct {
				Path string // 本次调用指定的目录，分别为 compose 和 schema。
			} // 用对象接收实参，重复编码成字符串时应解码失败。
		} // 同一次调用的函数名称和实参。
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"call_1": "compose", "call_2": "schema"}
	for _, call := range decoded {
		path, ok := want[call.ID]
		if !ok || call.Function.Name != "list_tree" || call.Function.Arguments.Path != path {
			t.Fatalf("调用与参数不匹配：%+v", call)
		}
		delete(want, call.ID)
	}
	if len(want) != 0 {
		t.Fatalf("缺少调用：%v", want)
	}
}
