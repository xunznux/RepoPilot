// Package native 实现 RepoPilot 的原生 ReAct 执行逻辑。
package native

import (
	"errors"
	"strings"

	"xunznux.top/repopilot/internal/core"
)

// replyKind 标明本轮模型回复应进入哪个处理分支。分类失败时，classifyReply 返回的 error 说明具体原因。
type replyKind uint8

const (
	// replyRejected 表示当前回复不可用。设为零值，避免未初始化时误执行工具或交付答案。
	// 生成失败（含取消、超时）、消息不合法、生成截断或内容被过滤时，均返回此分类。
	// 是否终止整个任务，由外层循环结合具体错误和剩余预算决定。
	replyRejected replyKind = iota

	// replyToolCalls 表示模型请求调用工具。执行前还需检查调用 ID 是否重复、
	// 工具是否已注册、参数是否合法以及访问是否越权。
	replyToolCalls

	// replyAnswerCandidate 表示模型正常停止且没有请求工具。
	// 交付前还需校验答案格式，并核对引用的证据是否来自本次任务。
	replyAnswerCandidate
)

var (
	errInvalidReply   = errors.New("模型回复不符合助手消息约定")
	errReplyTruncated = errors.New("模型回复因长度限制被截断")
	errReplyFiltered  = errors.New("模型回复受到内容过滤")
)

// classifyReply
// 输入：reply 和 generateErr 是本次 Model.Generate 返回的助手消息和错误。
// 输出：成功时返回待校验的工具调用或候选答案分支，失败时返回 replyRejected 和可分类的错误。
// 逻辑简述：先处理生成错误，再核对消息角色、结束原因和调用列表。调用 ID、答案格式及证据由后续步骤校验。
// case：正文为“我先查看目录。”且以 tool_calls 请求 list_tree 时，返回 replyToolCalls 和 nil。
func classifyReply(reply core.Message, generateErr error) (replyKind, error) {
	if generateErr != nil {
		// 即使同时收到正文也不能使用失败请求的结果。保留错误链供上层识别取消、超时等原因。
		return replyRejected, generateErr
	}
	if reply.Role != core.RoleAssistant || reply.ToolCallID != "" || reply.ResponseMeta == nil {
		// 结果编号只属于 tool 消息。缺少响应元数据时也不能推断生成已正常结束。
		return replyRejected, errInvalidReply
	}

	reason := reply.ResponseMeta.FinishReason
	if len(reply.ToolCalls) > 0 {
		// 正文可能只是调用前的说明。结束原因冲突时整批拒绝，避免执行可能被截断的调用。
		if reason != "tool_calls" {
			return replyRejected, errInvalidReply
		}
		return replyToolCalls, nil
	}

	switch reason {
	case "stop":
		if strings.TrimSpace(reply.Content) == "" {
			return replyRejected, errInvalidReply
		}
		return replyAnswerCandidate, nil
	case "length":
		// 即使正文恰好是合法 JSON，也不能据此判定模型已经完成回答。
		return replyRejected, errReplyTruncated
	case "content_filter":
		return replyRejected, errReplyFiltered
	default:
		// 包括 tool_calls 没有实际调用、原因缺失或未知。错误信息不回显外部字段。
		return replyRejected, errInvalidReply
	}
}
