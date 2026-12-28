// Package model 负责在 RepoPilot 的核心类型与模型服务协议之间转换。
package model

import (
	"github.com/openai/openai-go/v3"

	"xunznux.top/repopilot/internal/core"
)

// toToolChoice 将 core.ResolveOptions 校验后的策略映射为 Chat Completions 的 tool_choice。
func toToolChoice(opts core.Options) openai.ChatCompletionToolChoiceOptionUnionParam {
	if len(opts.Tools) == 0 {
		// 联合类型的零值让 SDK 省略整个字段。
		return openai.ChatCompletionToolChoiceOptionUnionParam{}
	}
	if choice, ok := namedToolChoice(opts); ok {
		return choice
	}

	// SDK 的 OfAuto 承载所有字符串策略，包括 required 和 none。
	mode := openai.ChatCompletionToolChoiceOptionAutoAuto
	switch opts.ToolChoice {
	case core.ToolChoiceForced:
		mode = openai.ChatCompletionToolChoiceOptionAutoRequired
	case core.ToolChoiceForbidden:
		mode = openai.ChatCompletionToolChoiceOptionAutoNone
	}
	return openai.ChatCompletionToolChoiceOptionUnionParam{OfAuto: openai.String(string(mode))}
}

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
