package model

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/packages/respjson"

	"xunznux.top/repopilot/internal/core"
)

// 与原生循环共享错误身份，具体 SDK 字段的校验仍在适配层完成。
var errInvalidResponse = core.ErrInvalidModelResponse

// fromResponse 将 SDK 解码的非流式响应转换为一条助手消息，保留正文和完整调用列表。
func fromResponse(resp *openai.ChatCompletion) (core.Message, error) {
	if resp == nil || len(resp.Choices) == 0 {
		return core.Message{}, fmt.Errorf("%w：缺少候选回复", errInvalidResponse)
	}
	if !isJSONString(resp.JSON.Model) || strings.TrimSpace(resp.Model) == "" {
		return core.Message{}, fmt.Errorf("%w：缺少实际模型 ID", errInvalidResponse)
	}

	// Model.Generate 只返回一条回复，约定选服务端编号为 0 的候选。
	// 候选可能乱序，不能直接取 Choices[0]。找不到零号候选时返回错误，不改选其他候选。
	for i := range resp.Choices {
		choice := &resp.Choices[i]
		// 编号缺失时 Index 也会是 Go 零值，先确认服务端确实返回了编号。
		if !choice.JSON.Index.Valid() || choice.Index != 0 {
			continue
		}
		if err := validateChoice(choice); err != nil {
			return core.Message{}, err
		}
		calls, err := fromToolCalls(choice.Message.ToolCalls)
		if err != nil {
			// 正文可能只是调用前的说明，不能在转换失败后把它当成最终回答。
			return core.Message{}, err
		}
		return core.Message{
			Role:      core.RoleAssistant,
			Content:   choice.Message.Content,
			ToolCalls: calls,
			ResponseMeta: &core.ResponseMeta{
				ModelID:      resp.Model,
				FinishReason: choice.FinishReason,
				Usage:        fromTokenUsage(resp),
			},
		}, nil
	}
	return core.Message{}, fmt.Errorf("%w：找不到 index 为 0 的候选回复", errInvalidResponse)
}

// validateChoice 检查结束原因与消息内容是否一致。单个调用的字段交给 fromToolCalls 校验。
func validateChoice(choice *openai.ChatCompletionChoice) error {
	msg := &choice.Message
	if msg.Role != "assistant" {
		return fmt.Errorf("%w：候选回复的角色应为 assistant", errInvalidResponse)
	}
	// 缺少结束原因时无法判断回复是否完整，不能默认按正常结束（stop）处理。
	if !isJSONString(choice.JSON.FinishReason) || strings.TrimSpace(choice.FinishReason) == "" {
		return fmt.Errorf("%w：缺少有效的结束原因", errInvalidResponse)
	}
	// 旧版 function_call 没有可用于配对的调用 ID，不把它降级成普通文本。
	if choice.FinishReason == "function_call" || hasNonNullValue(msg.JSON.FunctionCall) {
		return fmt.Errorf("%w：不支持旧版 function_call", errInvalidResponse)
	}
	if hasNonNullValue(msg.JSON.ToolCalls) && !msg.JSON.ToolCalls.Valid() {
		return fmt.Errorf("%w：tool_calls 应为数组", errInvalidResponse)
	}
	// 调用消息可省略正文或返回 null。有正文时只接受字符串，避免 SDK 隐式转换。
	if hasNonNullValue(msg.JSON.Content) && !isJSONString(msg.JSON.Content) {
		return fmt.Errorf("%w：正文应为字符串", errInvalidResponse)
	}

	if choice.FinishReason == "tool_calls" {
		if len(msg.ToolCalls) == 0 {
			return fmt.Errorf("%w：结束原因为 tool_calls 但缺少调用", errInvalidResponse)
		}
		return nil
	}
	if len(msg.ToolCalls) > 0 {
		// 即使首个调用的参数完整，长度限制或内容过滤也可能截掉后续调用。
		// stop 等其他原因与非空列表冲突时同样拒绝整批，避免猜测服务端的意图。
		if choice.FinishReason == "length" || choice.FinishReason == "content_filter" {
			return fmt.Errorf("%w：工具调用可能被截断（%s）", errInvalidResponse, choice.FinishReason)
		}
		return fmt.Errorf("%w：结束原因与非空 tool_calls 冲突", errInvalidResponse)
	}
	// 纯文本可能因 length 或 content_filter 中断，保留正文及结束原因供上层判断。
	if strings.TrimSpace(msg.Content) == "" {
		return fmt.Errorf("%w：缺少文本正文", errInvalidResponse)
	}
	return nil
}

// hasNonNullValue 区分字段未提供（缺失或 null）和提供了错误类型，后者不能静默忽略。
func hasNonNullValue(field respjson.Field) bool {
	return field.Raw() != respjson.Omitted && field.Raw() != respjson.Null
}

// fromToolCalls 按响应顺序转换函数调用。任一项无效就丢弃整批，避免上层执行部分调用。
func fromToolCalls(calls []openai.ChatCompletionMessageToolCallUnion) ([]core.ToolCall, error) {
	if len(calls) == 0 {
		return nil, nil
	}

	out := make([]core.ToolCall, len(calls))
	for i := range calls {
		call := &calls[i]
		// 当前核心契约只表示函数调用，不能把 custom 等分支当作函数处理。
		if call.Type != "function" || call.JSON.Custom.Valid() {
			return nil, fmt.Errorf("%w：tool_calls[%d] 需要 function 类型的调用", errInvalidResponse, i)
		}
		// 同名工具可被调用多次，回填结果依赖服务端 ID，不能用函数名或下标替代。
		if !isJSONString(call.JSON.ID) || strings.TrimSpace(call.ID) == "" {
			return nil, fmt.Errorf("%w：tool_calls[%d] 的 ID 必须是非空字符串", errInvalidResponse, i)
		}
		fn := &call.Function
		if !isJSONString(fn.JSON.Name) || strings.TrimSpace(fn.Name) == "" {
			return nil, fmt.Errorf("%w：tool_calls[%d] 的函数名必须是非空字符串", errInvalidResponse, i)
		}
		// SDK 已解开外层字符串。直接保留里面的 JSON，避免再次编码引号或改写数字。
		args := json.RawMessage(fn.Arguments)
		if !isJSONString(fn.JSON.Arguments) || !validToolArguments(args) {
			return nil, fmt.Errorf("%w：tool_calls[%d] 的 arguments 必须是 JSON 对象字符串", errInvalidResponse, i)
		}
		out[i] = core.ToolCall{
			ID:       call.ID,
			Function: core.FunctionCall{Name: fn.Name, Arguments: args},
		}
	}
	return out, nil
}

// isJSONString 检查 SDK 解码前的字段类型。SDK 会把数字 7 转成字符串 "7"，
// 此时 Valid 也会返回 true，只有原始 JSON 中的字符串才以双引号开头。
func isJSONString(field respjson.Field) bool {
	return field.Valid() && strings.HasPrefix(field.Raw(), `"`)
}

// fromTokenUsage 只记录完整的服务端计数。缺失、null 或不完整时用 nil 表示未知。
func fromTokenUsage(resp *openai.ChatCompletion) *core.TokenUsage {
	u := &resp.Usage
	if !resp.JSON.Usage.Valid() || !u.JSON.PromptTokens.Valid() ||
		!u.JSON.CompletionTokens.Valid() || !u.JSON.TotalTokens.Valid() {
		return nil
	}
	// SDK 使用 int64，核心层使用 int。避免在 32 位平台上截断计数。
	for _, count := range [...]int64{u.PromptTokens, u.CompletionTokens, u.TotalTokens} {
		if count < 0 || count > math.MaxInt {
			return nil
		}
	}
	return &core.TokenUsage{
		PromptTokens:     int(u.PromptTokens),
		CompletionTokens: int(u.CompletionTokens),
		TotalTokens:      int(u.TotalTokens),
	}
}
