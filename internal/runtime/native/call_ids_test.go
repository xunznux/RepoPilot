package native

import (
	"bytes"
	"errors"
	"maps"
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
	schema := core.ToolCall{ID: "call_001", Function: core.FunctionCall{Name: "list_tree", Arguments: []byte(`{"path":"schema"}`)}}
	other := core.ToolCall{ID: "call_001", Function: core.FunctionCall{Name: "private_tool", Arguments: []byte(`{"path":"private_path"}`)}}

	for _, tc := range []struct {
		name      string          // 本例要验证的同轮编号组合。
		calls     []core.ToolCall // 一条助手消息中的全部工具请求，保留原顺序。
		wantErr   error           // 预期错误，nil 表示通过，errMissingToolCallID 缺号，errDuplicateToolCallID 同轮重号。
		positions []string        // 错误中应指出的调用下标，重号时包括首次出现的位置。
	}{
		{"单次调用", []core.ToolCall{rootCall("call_001")}, nil, nil},
		{"同名异参不同编号", []core.ToolCall{rootCall("call_002"), schema}, nil, nil},
		{"同名同参不同编号", []core.ToolCall{rootCall("call_001"), rootCall("call_002")}, nil, nil},
		{"按原始编号精确比较", []core.ToolCall{rootCall("A"), rootCall("a"), rootCall(" a "), rootCall("007"), rootCall("7")}, nil, nil},
		{"首项缺失", []core.ToolCall{rootCall("")}, errMissingToolCallID, []string{"tool_calls[0]"}},
		{"第二项缺失", []core.ToolCall{rootCall("call_001"), rootCall("")}, errMissingToolCallID, []string{"tool_calls[1]"}},
		{"只有空白", []core.ToolCall{rootCall("call_001"), rootCall(" \t\n\u3000")}, errMissingToolCallID, []string{"tool_calls[1]"}},
		{"同名异参重复编号", []core.ToolCall{rootCall("call_001"), schema}, errDuplicateToolCallID, []string{"tool_calls[0]", "tool_calls[1]"}},
		{"同名同参重复编号", []core.ToolCall{rootCall("call_001"), rootCall("call_001")}, errDuplicateToolCallID, []string{"tool_calls[0]", "tool_calls[1]"}},
		{"不同工具非相邻重复", []core.ToolCall{rootCall("call_002"), schema, rootCall("call_003"), other}, errDuplicateToolCallID, []string{"tool_calls[1]", "tool_calls[3]"}},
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

// TestTaskCallIDsAcceptBatch
// 输入：同一任务先后接纳两轮请求，再尝试接纳包含历史冲突或本轮错误的列表。
// 输出：错误指出本轮下标，失败前后的历史完全相同，未接纳的编号仍可使用。
// 逻辑简述：让冲突出现在新编号之后，检查是否提前登记或覆盖旧轮次。
func TestTaskCallIDsAcceptBatch(t *testing.T) {
	schema := core.ToolCall{ID: "call_001", Function: core.FunctionCall{Name: "list_tree", Arguments: []byte(`{"path":"schema"}`)}}

	for _, tc := range []struct {
		name     string          // 本例要验证的冲突位置或错误优先级。
		calls    []core.ToolCall // 在已有两轮历史的任务中申请登记的新一批调用。
		wantErr  error           // 预期错误，errMissingToolCallID 缺号，errDuplicateToolCallID 同轮重号，errReusedToolCallID 跨轮重号。
		position string          // 错误中应指出的本轮调用下标。
	}{
		{"跨轮同名同参", []core.ToolCall{rootCall("call_003")}, errReusedToolCallID, "tool_calls[0]"},
		{"隔轮异参且第二项冲突", []core.ToolCall{rootCall("call_004"), schema}, errReusedToolCallID, "tool_calls[1]"},
		{"首轮第二个编号仍被占用", []core.ToolCall{rootCall("call_002")}, errReusedToolCallID, "tool_calls[0]"},
		{"本轮第二项缺失", []core.ToolCall{rootCall("call_004"), rootCall("")}, errMissingToolCallID, "tool_calls[1]"},
		{"本轮重复", []core.ToolCall{rootCall("call_004"), rootCall("call_004")}, errDuplicateToolCallID, "tool_calls[1]"},
		{"先检查本轮再检查历史", []core.ToolCall{schema, rootCall(" ")}, errMissingToolCallID, "tool_calls[1]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var ids taskCallIDs
			if err := ids.acceptBatch([]core.ToolCall{rootCall("call_001"), rootCall("call_002")}); err != nil {
				t.Fatal(err)
			}
			// 同名同参换用新编号后仍是独立请求。
			if err := ids.acceptBatch([]core.ToolCall{rootCall("call_003")}); err != nil {
				t.Fatal(err)
			}
			before := maps.Clone(ids.seenIDs)
			err := ids.acceptBatch(tc.calls)
			if !errors.Is(err, tc.wantErr) || !strings.Contains(err.Error(), tc.position) {
				t.Fatalf("期望 %v 和下标 %s，得到 %v", tc.wantErr, tc.position, err)
			}
			if strings.Contains(err.Error(), "call_00") || strings.Contains(err.Error(), "schema") {
				t.Fatal("错误包含原始调用编号或参数")
			}
			if !maps.Equal(ids.seenIDs, before) {
				t.Fatal("拒绝整批后已登记的编号发生了变化")
			}
			if err := ids.acceptBatch([]core.ToolCall{rootCall("call_004")}); err != nil {
				t.Fatalf("被拒绝批次中的新编号应能重新使用：%v", err)
			}
		})
	}
}

// TestTaskCallIDsPreserveOriginalID
// 输入：同一任务连续三轮请求根目录，依次使用 " a "、"a" 和 " a "。
// 输出：前两轮通过，第三轮跨轮重复，三次输入都保持原样。
// 逻辑简述：只在判空时忽略空白。历史查找、登记与后续回填都要保留服务端原始编号。
func TestTaskCallIDsPreserveOriginalID(t *testing.T) {
	var ids taskCallIDs
	for _, tc := range []struct {
		id      string // 保留首尾空格的原始调用编号。
		wantErr error  // nil 表示首次接纳，errReusedToolCallID 表示与历史编号完全相同。
	}{
		{" a ", nil},
		{"a", nil},
		{" a ", errReusedToolCallID},
	} {
		calls := []core.ToolCall{rootCall(tc.id)}
		if err := ids.acceptBatch(calls); !errors.Is(err, tc.wantErr) {
			t.Fatalf("原始编号 %q 得到错误 %v，期望 %v", tc.id, err, tc.wantErr)
		}
		if calls[0].ID != tc.id {
			t.Fatal("任务登记改写了原始调用 ID")
		}
	}
}

// TestTaskCallIDsIndependentTasks
// 输入：两个并发的独立任务，各自从相同的调用 ID 开始。
// 输出：两个任务都能首次接纳该 ID，随后各自拒绝跨轮复用。
// 逻辑简述：每个子测试独占一个任务级集合，模拟同一进程中互不共享状态的两次提问。
func TestTaskCallIDsIndependentTasks(t *testing.T) {
	for _, task := range []string{"任务 A", "任务 B"} {
		t.Run(task, func(t *testing.T) {
			t.Parallel()
			var ids taskCallIDs
			calls := []core.ToolCall{rootCall("call_001")}
			if err := ids.acceptBatch(calls); err != nil {
				t.Fatalf("新任务被其他任务的编号影响：%v", err)
			}
			if err := ids.acceptBatch(calls); !errors.Is(err, errReusedToolCallID) {
				t.Fatalf("同一任务跨轮复用 ID 应失败，得到 %v", err)
			}
		})
	}
}

// rootCall
// 输入：测试用的原始调用编号，可为空白或与其他请求重复。
// 输出：使用该编号的根目录查询。
// 逻辑简述：固定工具名称与实参，每次构造独立的参数切片，避免不同测试共享输入。
func rootCall(id string) core.ToolCall {
	return core.ToolCall{
		ID:       id,
		Function: core.FunctionCall{Name: "list_tree", Arguments: []byte(`{"path":"."}`)},
	}
}
