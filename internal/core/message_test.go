package core

import (
	"encoding/json"
	"testing"
)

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
		ID       string
		Function struct {
			Name      string
			Arguments struct{ Path string }
		}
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
