package native

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"xunznux.top/repopilot/internal/core"
)

func TestClassifyReply(t *testing.T) {
	const answer = `{"claims":[{"text":"根目录下有 compose/","evidence_ids":["E1"]}],"unknowns":[]}`
	calls := []core.ToolCall{{
		ID:       "call_001",
		Function: core.FunctionCall{Name: "list_tree", Arguments: []byte(`{"path":"."}`)},
	}}

	for _, tc := range []struct {
		name    string          // 本例验证的结束原因、正文和调用列表组合。
		reason  string          // stop 正常停止，tool_calls 请求工具，length 截断，content_filter 内容过滤，空值和未知值均无效。
		content string          // 模型返回的正文，可能只是调用工具前的说明。
		calls   []core.ToolCall // 模型本轮请求的工具调用，nil 表示没有调用。
		want    replyKind       // 预期分支，replyRejected 拒绝回复，replyToolCalls 待校验调用，replyAnswerCandidate 待核验答案。
		wantErr error           // 预期错误，nil 表示通过，errInvalidReply 回复无效，errReplyTruncated 截断，errReplyFiltered 被过滤。
	}{
		{"调用前有说明", "tool_calls", "我先查看目录。", calls, replyToolCalls, nil},
		{"调用没有正文", "tool_calls", "", calls, replyToolCalls, nil},
		{"正常结束待核验证据", "stop", answer, nil, replyAnswerCandidate, nil},
		{"正文格式留给答案校验", "stop", "根目录下有 compose/。", nil, replyAnswerCandidate, nil},
		// 保持正文相同，避免只凭 JSON 看似完整就接受截断、过滤或未知状态。
		{"截断", "length", answer, nil, replyRejected, errReplyTruncated},
		{"内容过滤", "content_filter", answer, nil, replyRejected, errReplyFiltered},
		{"未知原因", "private-reason", answer, nil, replyRejected, errInvalidReply},
		{"缺少结束原因", "", answer, nil, replyRejected, errInvalidReply},
		{"空白正文", "stop", " \t\n", nil, replyRejected, errInvalidReply},
		{"缺少调用列表", "tool_calls", answer, nil, replyRejected, errInvalidReply},
		{"停止却带调用", "stop", answer, calls, replyRejected, errInvalidReply},
		{"截断却带调用", "length", "", calls, replyRejected, errInvalidReply},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reply := core.Message{
				Role:         core.RoleAssistant,
				Content:      tc.content,
				ToolCalls:    tc.calls,
				ResponseMeta: &core.ResponseMeta{FinishReason: tc.reason},
			}
			got, err := classifyReply(reply, nil)
			// 固定错误也保证不拼入模型返回的正文、调用参数或未知结束原因。
			if got != tc.want || err != tc.wantErr {
				t.Fatalf("得到分支 %d、错误 %v，期望分支 %d、错误 %v", got, err, tc.want, tc.wantErr)
			}
		})
	}
}

func TestClassifyReplyInvalidMessage(t *testing.T) {
	meta := &core.ResponseMeta{FinishReason: "stop"}
	for _, tc := range []struct {
		name  string       // 助手消息违反的约定。
		reply core.Message // 角色、结果编号或元数据不符合要求的消息。
	}{
		{"缺少元数据", core.Message{Role: core.RoleAssistant, Content: "正文"}},
		{"角色错误", core.Message{Role: core.RoleUser, Content: "正文", ResponseMeta: meta}},
		{"助手携带结果编号", core.Message{Role: core.RoleAssistant, Content: "正文", ResponseMeta: meta, ToolCallID: "call_001"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := classifyReply(tc.reply, nil)
			if got != replyRejected || !errors.Is(err, errInvalidReply) {
				t.Fatalf("无效助手消息应被拒绝，得到分支 %d、错误 %v", got, err)
			}
		})
	}
}

func TestClassifyReplyGenerateError(t *testing.T) {
	// 让消息单独看时能通过分类，才能检出先接受答案或工具调用、再检查错误的实现。
	answer := core.Message{Role: core.RoleAssistant, Content: "正文", ResponseMeta: &core.ResponseMeta{FinishReason: "stop"}}
	request := core.Message{
		Role: core.RoleAssistant,
		ToolCalls: []core.ToolCall{{
			ID:       "call_001",
			Function: core.FunctionCall{Name: "list_tree", Arguments: []byte(`{"path":"."}`)},
		}},
		ResponseMeta: &core.ResponseMeta{FinishReason: "tool_calls"},
	}
	for _, tc := range []struct {
		name  string       // 生成失败时同时返回的消息类型及失败原因。
		reply core.Message // 伴随错误返回的消息，即使正文或调用完整也应拒绝。
		cause error        // 需要在错误链中保留的底层原因，包括服务失败、取消和超时。
	}{
		{"请求失败且消息为空", core.Message{}, errors.New("模型服务不可用")},
		{"取消但带有正文", answer, context.Canceled},
		{"取消但带有调用", request, context.Canceled},
		{"超时但带有正文", answer, context.DeadlineExceeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			generateErr := fmt.Errorf("请求模型失败：%w", tc.cause)
			got, err := classifyReply(tc.reply, generateErr)
			if got != replyRejected || !errors.Is(err, generateErr) || !errors.Is(err, tc.cause) {
				t.Fatalf("应拒绝消息并保留生成错误链，得到分支 %d、错误 %v", got, err)
			}
		})
	}
}
