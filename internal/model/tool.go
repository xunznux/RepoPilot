package model

import (
	"encoding/json"
	"fmt"

	"github.com/openai/openai-go/v3"

	"xunznux.top/repopilot/internal/core"
)

// toTools 将 core.ResolveOptions 校验后的候选工具转换为请求中的 tools。
// 空名单保留全部声明。禁止调用由 toToolChoice 表达，仍需保留已声明的工具。
func toTools(opts core.Options) ([]openai.ChatCompletionToolUnionParam, error) {
	if len(opts.Tools) == 0 {
		return nil, nil
	}

	allowed := make(map[string]bool, len(opts.AllowedToolNames))
	for _, name := range opts.AllowedToolNames {
		allowed[name] = true
	}

	// 按声明顺序输出，只转换本轮会发送的工具，避免无关的 Schema 错误影响请求。
	tools := make([]openai.ChatCompletionToolUnionParam, 0, len(opts.Tools))
	for _, spec := range opts.Tools {
		if len(allowed) > 0 && !allowed[spec.Name] {
			continue
		}
		tool, err := toTool(spec)
		if err != nil {
			return nil, err
		}
		tools = append(tools, tool)
	}
	return tools, nil
}

// toTool 将单个工具声明转换为 Chat Completions 的函数工具。
// 工具名由 core.ResolveOptions 校验，候选列表的过滤由调用方负责。
func toTool(spec core.ToolSpec) (openai.ChatCompletionToolUnionParam, error) {
	parameters, err := toFunctionParameters(spec.Params)
	if err != nil {
		return openai.ChatCompletionToolUnionParam{}, fmt.Errorf("转换工具 %q：%w", spec.Name, err)
	}

	fn := openai.FunctionDefinitionParam{Name: spec.Name, Parameters: parameters}
	if spec.Description != "" {
		fn.Description = openai.String(spec.Description)
	}
	// SDK 选择函数分支并在序列化时补上 type 字段。
	return openai.ChatCompletionFunctionTool(fn), nil
}

// toFunctionParameters 将工具参数声明转为 SDK 的 parameters 对象。
// 无参工具返回 nil，让 SDK 省略该字段。显式声明的空对象仍需保留。
func toFunctionParameters(params *core.ParamsOneOf) (openai.FunctionParameters, error) {
	schema, err := params.ToJSONSchema()
	if err != nil {
		return nil, err
	}
	if schema == nil {
		return nil, nil
	}

	// 复用 Schema 的自定义编码，保留嵌套约束、布尔 Schema 和扩展字段。
	data, err := json.Marshal(schema)
	if err != nil {
		return nil, fmt.Errorf("编码工具参数定义：%w", err)
	}

	// 只拆开顶层对象，字段值保留为 JSON。这样既避免 float64 舍入，
	// 也避免 openai-go v3.111.0 将标准库的 json.Number 编码为字符串。
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, fmt.Errorf("解码 SDK 工具参数定义：%w", err)
	}
	parameters := make(openai.FunctionParameters, len(fields))
	for key, value := range fields {
		parameters[key] = value
	}
	return parameters, nil
}
