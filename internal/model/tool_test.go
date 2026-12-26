package model

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/eino-contrib/jsonschema"
	"github.com/openai/openai-go/v3"

	"xunznux.top/repopilot/internal/core"
)

// 检查 SDK 最终发出的字段形状，避免只验证中间 Map 而漏掉二次编码问题。
func assertFunctionParameters(t *testing.T, params *core.ParamsOneOf, want map[string]any) {
	t.Helper()
	got, err := toFunctionParameters(params)
	if err != nil {
		t.Fatal(err)
	}
	if (got == nil) != (want == nil) {
		t.Fatalf("参数是否省略不符合预期，得到 %v，期望 %v", got, want)
	}
	data, err := json.Marshal(openai.FunctionDefinitionParam{Name: "test", Parameters: got})
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&body); err != nil {
		t.Fatal(err)
	}
	value, present := body["parameters"]
	if present != (want != nil) || (present && !reflect.DeepEqual(value, want)) {
		t.Fatalf("SDK 编码结果 %s，期望 parameters 为 %#v", data, want)
	}
}

func TestToFunctionParameters(t *testing.T) {
	minLength := uint64(1)
	properties := jsonschema.NewProperties()
	properties.Set("path", &jsonschema.Schema{Type: "string", MinLength: &minLength})
	want := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path": map[string]any{"type": "string", "minLength": json.Number("1")},
		},
		"required":             []any{"path"},
		"additionalProperties": false,
	}
	for name, params := range map[string]*core.ParamsOneOf{
		"list_tree 字段简写": core.NewParamsOneOfByParams(map[string]*core.ParameterInfo{
			"path": {Type: core.TypeString, Required: true, MinLength: 1},
		}),
		"list_tree 完整定义": core.NewParamsOneOfByJSONSchema(&jsonschema.Schema{
			Type: "object", Properties: properties, Required: []string{"path"},
			AdditionalProperties: jsonschema.FalseSchema,
		}),
	} {
		t.Run(name, func(t *testing.T) {
			assertFunctionParameters(t, params, want)
		})
	}
}

func TestToFunctionParametersOmission(t *testing.T) {
	assertFunctionParameters(t, nil, nil)
	empty := core.NewParamsOneOfByParams(map[string]*core.ParameterInfo{})
	assertFunctionParameters(t, empty, map[string]any{
		"type": "object", "properties": map[string]any{}, "additionalProperties": false,
	})
}

func TestToFunctionParametersNestedNumber(t *testing.T) {
	// 2^53 + 1 无法用 float64 精确表示，最终 JSON 中也必须保留原数值。
	properties := jsonschema.NewProperties()
	properties.Set("ids", &jsonschema.Schema{
		Type: "array", Items: &jsonschema.Schema{Type: "integer", Maximum: "9007199254740993"},
		Extras: map[string]any{"x-unit": "items"},
	})
	params := core.NewParamsOneOfByJSONSchema(&jsonschema.Schema{Type: "object", Properties: properties})
	assertFunctionParameters(t, params, map[string]any{
		"type": "object",
		"properties": map[string]any{
			"ids": map[string]any{
				"type": "array", "x-unit": "items",
				"items": map[string]any{"type": "integer", "maximum": json.Number("9007199254740993")},
			},
		},
	})
}

func TestToFunctionParametersErrors(t *testing.T) {
	invalid := core.NewParamsOneOfByJSONSchema(&jsonschema.Schema{Type: "string"})
	if got, err := toFunctionParameters(invalid); got != nil || !errors.Is(err, core.ErrInvalidToolSchema) {
		t.Fatalf("期望 nil 和 ErrInvalidToolSchema，得到 %v, %v", got, err)
	}
	badExtra := core.NewParamsOneOfByJSONSchema(&jsonschema.Schema{
		Type: "object", Extras: map[string]any{"x-invalid": make(chan int)},
	})
	var unsupported *json.UnsupportedTypeError
	if got, err := toFunctionParameters(badExtra); got != nil || !errors.As(err, &unsupported) {
		t.Fatalf("期望 nil 和可追溯的编码错误，得到 %v, %v", got, err)
	}
}
