package native

import (
	"bytes"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"xunznux.top/repopilot/internal/core"
)

// TestValidateToolCallIDs
// 输入：一条助手消息中的调用列表，包含同名同参、缺失编号和非相邻重复等情形。
// 输出：合法列表原样保留，非法列表返回可分类且只暴露下标的错误。
// 逻辑简述：独立改变编号、名称和参数，检查判断只依赖本轮原始 ID。
func TestValidateToolCallIDs(t *testing.T) {
	root := func(id string) core.ToolCall {
		return core.ToolCall{ID: id, Function: core.FunctionCall{Name: "list_tree", Arguments: []byte(`{"path":"."}`)}}
	}
	schema := core.ToolCall{ID: "call_001", Function: core.FunctionCall{Name: "list_tree", Arguments: []byte(`{"path":"schema"}`)}}
	other := core.ToolCall{ID: "call_001", Function: core.FunctionCall{Name: "private_tool", Arguments: []byte(`{"path":"private_path"}`)}}

	for _, tc := range []struct {
		name      string
		calls     []core.ToolCall
		wantErr   error
		positions []string
	}{
		{"单次调用", []core.ToolCall{root("call_001")}, nil, nil},
		{"同名异参不同编号", []core.ToolCall{root("call_002"), schema}, nil, nil},
		{"同名同参不同编号", []core.ToolCall{root("call_001"), root("call_002")}, nil, nil},
		{"按原始编号精确比较", []core.ToolCall{root("A"), root("a"), root(" a "), root("007"), root("7")}, nil, nil},
		{"首项缺失", []core.ToolCall{root("")}, errMissingToolCallID, []string{"tool_calls[0]"}},
		{"第二项缺失", []core.ToolCall{root("call_001"), root("")}, errMissingToolCallID, []string{"tool_calls[1]"}},
		{"只有空白", []core.ToolCall{root("call_001"), root(" \t\n\u3000")}, errMissingToolCallID, []string{"tool_calls[1]"}},
		{"同名异参重复编号", []core.ToolCall{root("call_001"), schema}, errDuplicateToolCallID, []string{"tool_calls[0]", "tool_calls[1]"}},
		{"同名同参重复编号", []core.ToolCall{root("call_001"), root("call_001")}, errDuplicateToolCallID, []string{"tool_calls[0]", "tool_calls[1]"}},
		{"不同工具非相邻重复", []core.ToolCall{root("call_002"), schema, root("call_003"), other}, errDuplicateToolCallID, []string{"tool_calls[1]", "tool_calls[3]"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// 保留独立的参数副本，防止校验原地重排或改写后，预期值也随之变化。
			before := slices.Clone(tc.calls)
			for i := range before {
				before[i].Function.Arguments = bytes.Clone(before[i].Function.Arguments)
			}
			err := validateToolCallIDs(tc.calls)
			if !reflect.DeepEqual(tc.calls, before) {
				t.Fatal("校验改写了原始调用或顺序")
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("得到错误 %v，期望 %v", err, tc.wantErr)
			}
			if err == nil {
				return
			}
			for _, position := range tc.positions {
				if !strings.Contains(err.Error(), position) {
					t.Errorf("错误未指出 %s，得到 %v", position, err)
				}
			}
			if strings.Contains(err.Error(), "call_00") || strings.Contains(err.Error(), "private") {
				t.Fatal("错误包含原始编号、工具名或参数")
			}
		})
	}
}
