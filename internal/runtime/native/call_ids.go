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
