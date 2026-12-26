// Package model 负责在 RepoPilot 的核心类型与模型服务协议之间转换。
package model

import (
	"github.com/openai/openai-go/v3"

	"xunznux.top/repopilot/internal/core"
)

// namedToolChoice 将 core.ResolveOptions 已校验的按名强制调用转换为 SDK 参数。
// 仅声明一个工具不代表显式指定了它。返回 false 时由调用方继续处理其他策略。
func namedToolChoice(opts core.Options) (openai.ChatCompletionToolChoiceOptionUnionParam, bool) {
	if opts.ToolChoice != core.ToolChoiceForced || len(opts.AllowedToolNames) != 1 {
		return openai.ChatCompletionToolChoiceOptionUnionParam{}, false
	}

	return openai.ToolChoiceOptionFunctionToolChoice(
		openai.ChatCompletionNamedToolChoiceFunctionParam{Name: opts.AllowedToolNames[0]},
	), true
}
