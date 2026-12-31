package core

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Model 负责一次非流式对话，成功时返回一条 RoleAssistant 消息。
// 每次调用独立解析选项，不能把本轮的工具选择写入共享客户端。
type Model interface {
	Generate(ctx context.Context, messages []Message, opts ...Option) (Message, error)
}

// ToolChoice 表示本次请求的工具选择策略，具体协议格式由适配器转换。
type ToolChoice string

const (
	// ToolChoiceAuto 允许模型自行决定是否调用工具。
	ToolChoiceAuto ToolChoice = "auto"
	// ToolChoiceForced 要求模型从允许的工具中至少调用一个。
	ToolChoiceForced ToolChoice = "forced"
	// ToolChoiceForbidden 保留工具声明，但禁止模型在本次请求中调用任何工具。
	ToolChoiceForbidden ToolChoice = "forbidden"
)

// Options 是适配器解析出的单次请求配置。没有工具时省略 tools 和 tool_choice。
type Options struct {
	Tools      []ToolSpec // 本次请求声明的工具，名称不可重复。空列表表示不提供工具。
	ToolChoice ToolChoice // auto 由模型自选（默认），forced 要求至少调用一个工具，forbidden 禁止调用。
	// AllowedToolNames 限定自动或强制模式的候选范围。留空时允许全部已声明的工具。
	AllowedToolNames []string
}

// Option 封装一次配置操作。零值不改变配置。
type Option struct {
	apply func(*Options) // 按传入顺序修改本次请求的配置。nil 表示跳过该选项。
}

// WithTools 替换本次请求的工具列表，传入空列表可清除工具。
// 构造和应用时分别复制切片，避免调用方和各次请求互相影响。嵌套的 Params 仍按只读共享。
func WithTools(tools []ToolSpec) Option {
	tools = slices.Clone(tools)
	return Option{apply: func(o *Options) {
		o.Tools = slices.Clone(tools)
	}}
}

// ErrInvalidModelOptions 表示请求配置有误，适配器应在访问模型前返回该错误。
var ErrInvalidModelOptions = errors.New("模型请求选项无效")

// WithToolChoice 同时替换策略和候选名单。不传名称会清除旧名单，禁止模式不能指定名称。
func WithToolChoice(choice ToolChoice, allowedToolNames ...string) Option {
	allowedToolNames = slices.Clone(allowedToolNames)
	return Option{apply: func(o *Options) {
		o.ToolChoice = choice
		o.AllowedToolNames = slices.Clone(allowedToolNames)
	}}
}

// ResolveOptions 按传入顺序应用选项，同类选项以后者为准。
// 最后再检查工具名与列表的关系，允许 WithToolChoice 写在 WithTools 前面。
func ResolveOptions(opts ...Option) (Options, error) {
	o := Options{ToolChoice: ToolChoiceAuto}
	for _, opt := range opts {
		if opt.apply != nil {
			opt.apply(&o)
		}
	}

	switch o.ToolChoice {
	case ToolChoiceAuto:
		// 没有工具时允许普通文本请求。
	case ToolChoiceForced:
		if len(o.Tools) == 0 {
			return Options{}, fmt.Errorf("%w：强制调用时必须声明工具", ErrInvalidModelOptions)
		}
	case ToolChoiceForbidden:
		if len(o.AllowedToolNames) != 0 {
			return Options{}, fmt.Errorf("%w：禁止调用时不能指定候选工具", ErrInvalidModelOptions)
		}
	default:
		return Options{}, fmt.Errorf("%w：未知的工具选择策略 %q", ErrInvalidModelOptions, o.ToolChoice)
	}

	declared := make(map[string]bool, len(o.Tools))
	for _, tool := range o.Tools {
		if strings.TrimSpace(tool.Name) == "" {
			return Options{}, fmt.Errorf("%w：工具名不能为空", ErrInvalidModelOptions)
		}
		if declared[tool.Name] {
			return Options{}, fmt.Errorf("%w：工具名 %q 重复", ErrInvalidModelOptions, tool.Name)
		}
		declared[tool.Name] = true
	}
	seen := make(map[string]bool, len(o.AllowedToolNames))
	for _, name := range o.AllowedToolNames {
		if strings.TrimSpace(name) == "" {
			return Options{}, fmt.Errorf("%w：候选工具名不能为空", ErrInvalidModelOptions)
		}
		if !declared[name] {
			return Options{}, fmt.Errorf("%w：本次请求未声明工具 %q", ErrInvalidModelOptions, name)
		}
		if seen[name] {
			return Options{}, fmt.Errorf("%w：候选工具名 %q 重复", ErrInvalidModelOptions, name)
		}
		seen[name] = true
	}
	return o, nil
}

// ErrInvalidModelResponse 表示已取得响应，但内容不满足模型协议。传输故障和请求配置错误另行分类。
var ErrInvalidModelResponse = errors.New("模型响应无效")
