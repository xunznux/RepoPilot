package model

import (
	"errors"
	"strings"

	"github.com/openai/openai-go/v3"

	"xunznux.top/repopilot/internal/core"
)

var errEmptyModelID = errors.New("请求的模型 ID 不能为空")

// buildRequest 只组装一次 Chat Completions 请求，客户端调用由 Generate 负责。
func buildRequest(modelID string, messages []core.Message, opts ...core.Option) (openai.ChatCompletionNewParams, error) {
	if strings.TrimSpace(modelID) == "" {
		return openai.ChatCompletionNewParams{}, errEmptyModelID
	}

	// 每次请求只解析一次选项，确保工具列表和选择策略使用同一份候选名单。
	options, err := core.ResolveOptions(opts...)
	if err != nil {
		return openai.ChatCompletionNewParams{}, err
	}
	history, err := toMessages(messages)
	if err != nil {
		return openai.ChatCompletionNewParams{}, err
	}
	tools, err := toTools(options)
	if err != nil {
		return openai.ChatCompletionNewParams{}, err
	}

	// 所有转换成功后再组装。无工具时保留两个字段的零值，让 SDK 省略它们。
	return openai.ChatCompletionNewParams{
		Model:      modelID,
		Messages:   history,
		Tools:      tools,
		ToolChoice: toToolChoice(options),
	}, nil
}
