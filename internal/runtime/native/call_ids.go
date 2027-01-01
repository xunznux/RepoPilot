package native

import (
	"errors"
	"fmt"
	"strings"

	"xunznux.top/repopilot/internal/core"
)

var (
	// errMissingToolCallID 表示调用没有可供 tool 消息引用的编号。
	errMissingToolCallID = errors.New("缺少工具调用 ID")
	// errDuplicateToolCallID 表示同一轮中有多项调用共用一个编号，无法唯一配对。
	errDuplicateToolCallID = errors.New("同轮工具调用 ID 重复")
	// errReusedToolCallID 表示本次任务之前的轮次已接纳该编号。
	errReusedToolCallID = errors.New("工具调用 ID 已在本任务的先前轮次使用")
)

// validateToolCallIDs
// 输入：classifyReply 判为 replyToolCalls 的一条助手消息中的完整调用列表，只读。
// 输出：本轮 ID 均非空白且互不重复时返回 nil，否则返回带调用下标的缺失或重复错误。
// 逻辑简述：按原顺序记录每个 ID 首次出现的位置。调用方应在执行首个工具前完成整轮校验。
// case：list_tree(".") 和 list_tree("schema") 共用 call_001 时，返回重复错误并指出下标 0 和 1。
func validateToolCallIDs(calls []core.ToolCall) error {
	firstIndex := make(map[string]int, len(calls))
	for i, call := range calls {
		// 空白编号无法回填。自行生成编号会改变模型原始请求，不能用下标补齐。
		if strings.TrimSpace(call.ID) == "" {
			return fmt.Errorf("%w：tool_calls[%d]", errMissingToolCallID, i)
		}
		// 只用原始 ID 判断重复。同名同参的两次请求只要编号不同，就各自需要一条结果。
		if first, exists := firstIndex[call.ID]; exists {
			// 报告两个位置供排查，不把模型生成的编号或实参写进错误信息。
			return fmt.Errorf("%w：tool_calls[%d] 与 tool_calls[%d]", errDuplicateToolCallID, first, i)
		}
		firstIndex[call.ID] = i
	}
	return nil
}

// taskCallIDs 保存一次任务已接纳的工具调用编号，零值可用。
// 每次任务在循环外声明一份，仅由驱动循环的 goroutine 读写，使用后不要复制。
type taskCallIDs struct {
	seenIDs map[string]struct{} // 本任务历轮已接纳的原始调用 ID，工具执行失败后仍保留。
}

// acceptBatch
// 输入：本轮助手新请求的完整调用列表，只读。工具结果引用的原 ID 不参与登记。
// 输出：成功返回 nil 并登记全部编号。失败返回可分类的错误，已登记的编号保持不变。
// 逻辑简述：先校验本轮，再逐项比对历史，全部通过后才写入。调用方在执行首项前调用一次。
// case：已登记 a，本轮请求 [b, a] 时返回跨轮重复错误，b 仍可供后续请求使用。
func (ids *taskCallIDs) acceptBatch(calls []core.ToolCall) error {
	if err := validateToolCallIDs(calls); err != nil {
		// 优先报告本轮缺失或重复的位置，保留原错误类别和下标。
		return err
	}
	for i, call := range calls {
		if _, used := ids.seenIDs[call.ID]; used {
			// 不回显模型提供的 ID，也不把本轮已检查过的前几项留在历史中。
			return fmt.Errorf("%w：tool_calls[%d]", errReusedToolCallID, i)
		}
	}

	// 只有整批通过后才登记。后续工具即使返回失败结果，仍须用原编号配对。
	if ids.seenIDs == nil {
		ids.seenIDs = make(map[string]struct{}, len(calls))
	}
	for _, call := range calls {
		ids.seenIDs[call.ID] = struct{}{}
	}
	return nil
}
