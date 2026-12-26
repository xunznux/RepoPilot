package model

import (
	"encoding/json"
	"fmt"

	"github.com/openai/openai-go/v3"

	"xunznux.top/repopilot/internal/core"
)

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
