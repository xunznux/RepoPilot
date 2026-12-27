package model

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/openai/openai-go/v3"

	"xunznux.top/repopilot/internal/core"
)

var (
	errEmptyMessages            = errors.New("请求消息列表不能为空")
	errNotTextMessage           = errors.New("无法转换为普通文本消息")
	errInvalidToolCallMessage   = errors.New("工具调用消息无效")
	errInvalidToolResultMessage = errors.New("工具结果消息无效")
)

// toMessages 按对话顺序转换历史消息。调用与结果的完整配对由上层保证。
func toMessages(messages []core.Message) ([]openai.ChatCompletionMessageParamUnion, error) {
	if len(messages) == 0 {
		return nil, errEmptyMessages
	}

	out := make([]openai.ChatCompletionMessageParamUnion, len(messages))
	for i, msg := range messages {
		var err error
		switch {
		case msg.Role == core.RoleTool:
			out[i], err = toToolResultMessage(msg)
		case msg.Role == core.RoleAssistant && len(msg.ToolCalls) > 0:
			// 助手可以同时返回正文和调用，不能仅凭正文判断消息类型。
			out[i], err = toToolCallMessage(msg)
		default:
			out[i], err = toTextMessage(msg)
		}
		if err != nil {
			return nil, fmt.Errorf("转换 messages[%d]：%w", i, err)
		}
	}
	return out, nil
}

// toTextMessage 只将角色和正文写入请求，历史消息的 ResponseMeta 留在本地。
func toTextMessage(msg core.Message) (openai.ChatCompletionMessageParamUnion, error) {
	// 一条 assistant 消息可能同时包含正文和工具调用，不能只发送正文。
	if len(msg.ToolCalls) > 0 || msg.ToolCallID != "" {
		return openai.ChatCompletionMessageParamUnion{}, fmt.Errorf("%w：消息包含工具调用或结果关联信息", errNotTextMessage)
	}

	switch msg.Role {
	case core.RoleSystem:
		return openai.SystemMessage(msg.Content), nil
	case core.RoleUser:
		return openai.UserMessage(msg.Content), nil
	case core.RoleAssistant:
		return openai.AssistantMessage(msg.Content), nil
	default:
		return openai.ChatCompletionMessageParamUnion{}, fmt.Errorf("%w：不支持的文本消息角色", errNotTextMessage)
	}
}

// toToolCallMessage 将模型发起调用的历史消息放回请求。工具结果另由 tool 角色回填。
func toToolCallMessage(msg core.Message) (openai.ChatCompletionMessageParamUnion, error) {
	if msg.Role != core.RoleAssistant || msg.ToolCallID != "" || len(msg.ToolCalls) == 0 {
		return openai.ChatCompletionMessageParamUnion{}, fmt.Errorf("%w：需要带调用列表且不含结果 ID 的 assistant 消息", errInvalidToolCallMessage)
	}
	calls, err := toToolCalls(msg.ToolCalls)
	if err != nil {
		return openai.ChatCompletionMessageParamUnion{}, err
	}

	// 有工具调用时正文可省略。只复制要发送的字段，保留本地的 ResponseMeta。
	assistant := openai.ChatCompletionAssistantMessageParam{ToolCalls: calls}
	if msg.Content != "" {
		assistant.Content.OfString = openai.String(msg.Content)
	}
	return openai.ChatCompletionMessageParamUnion{OfAssistant: &assistant}, nil
}

// toToolCalls 按原顺序转换调用，同名函数也各自保留调用 ID。
func toToolCalls(calls []core.ToolCall) ([]openai.ChatCompletionMessageToolCallUnionParam, error) {
	out := make([]openai.ChatCompletionMessageToolCallUnionParam, len(calls))
	for i, call := range calls {
		if strings.TrimSpace(call.ID) == "" || strings.TrimSpace(call.Function.Name) == "" {
			return nil, fmt.Errorf("%w：tool_calls[%d] 缺少调用 ID 或函数名", errInvalidToolCallMessage, i)
		}
		args := call.Function.Arguments
		if !validToolArguments(args) {
			return nil, fmt.Errorf("%w：tool_calls[%d] 的实参必须是 JSON 对象", errInvalidToolCallMessage, i)
		}
		// 选择函数分支后，SDK 在编码时将 Type 的零值写为 "function"。
		out[i].OfFunction = &openai.ChatCompletionMessageFunctionToolCallParam{
			ID: call.ID,
			Function: openai.ChatCompletionMessageFunctionToolCallFunctionParam{
				Name: call.Function.Name,
				// 协议要求字符串，外层转义由 SDK 完成，避免再次编码参数。
				Arguments: string(args),
			},
		}
	}
	return out, nil
}

// validToolArguments 在收发两端只检查 JSON 对象格式，具体工具的字段约束留到执行前校验。
func validToolArguments(args json.RawMessage) bool {
	return json.Valid(args) && bytes.TrimSpace(args)[0] == '{'
}

// toToolResultMessage 把一条工具结果写回请求。与原始调用的配对由上层负责。
func toToolResultMessage(msg core.Message) (openai.ChatCompletionMessageParamUnion, error) {
	if msg.Role != core.RoleTool || len(msg.ToolCalls) != 0 {
		return openai.ChatCompletionMessageParamUnion{}, fmt.Errorf("%w：需要不含调用列表的 tool 消息", errInvalidToolResultMessage)
	}
	if strings.TrimSpace(msg.ToolCallID) == "" {
		return openai.ChatCompletionMessageParamUnion{}, fmt.Errorf("%w：缺少调用 ID", errInvalidToolResultMessage)
	}

	// 两个参数都是字符串，先传结果正文，再传调用 ID。正文由 SDK 编码一次。
	return openai.ToolMessage(msg.Content, msg.ToolCallID), nil
}
