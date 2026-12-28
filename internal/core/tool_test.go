package core

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/eino-contrib/jsonschema"
)

func TestListTreeToolSpec(t *testing.T) {
	// 两种写法应生成 D01 doctor 约定的同一个参数对象。
	const want = `{
		"type":"object",
		"properties":{"path":{"type":"string","minLength":1}},
		"required":["path"],
		"additionalProperties":false
	}`
	minLength := uint64(1)
	properties := jsonschema.NewProperties()
	properties.Set("path", &jsonschema.Schema{Type: "string", MinLength: &minLength})
	for name, params := range map[string]*ParamsOneOf{
		"字段描述": NewParamsOneOfByParams(map[string]*ParameterInfo{
			"path": {Type: TypeString, MinLength: 1, Required: true},
		}),
		"完整 Schema": NewParamsOneOfByJSONSchema(&jsonschema.Schema{
			Type:                 "object",
			Properties:           properties,
			Required:             []string{"path"},
			AdditionalProperties: jsonschema.FalseSchema,
		}),
	} {
		t.Run(name, func(t *testing.T) {
			spec := ToolSpec{Name: "list_tree", Description: "列出目录的直接子项", Params: params}
			checkSchema(t, spec.Params, want)
		})
	}
}

func TestNestedToolParams(t *testing.T) {
	kind := &ParameterInfo{Type: TypeString, Enum: []string{"go", "md"}, Required: true}
	params := NewParamsOneOfByParams(map[string]*ParameterInfo{
		"to":   kind,
		"from": kind,
		"files": {Type: TypeArray, Desc: "文件列表", ElemInfo: &ParameterInfo{
			Type: TypeObject, SubParams: map[string]*ParameterInfo{
				"path": {Type: TypeString, Required: true},
				"line": {Type: TypeInteger},
			},
		}},
	})
	checkSchema(t, params, `{
		"type":"object","required":["from","to"],"additionalProperties":false,
		"properties":{
			"from":{"type":"string","enum":["go","md"]},
			"to":{"type":"string","enum":["go","md"]},
			"files":{"type":"array","description":"文件列表","items":{
				"type":"object","required":["path"],"additionalProperties":false,
				"properties":{"line":{"type":"integer"},"path":{"type":"string"}}
			}}
		}
	}`)
}

func TestToolSchemaPreservesConstraints(t *testing.T) {
	// 完整入口保留简写未提供的数值范围、组合约束和扩展字段。
	schema := &jsonschema.Schema{Type: "object", Properties: jsonschema.NewProperties()}
	schema.Properties.Set("limit", &jsonschema.Schema{
		AnyOf: []*jsonschema.Schema{
			{Type: "integer", Minimum: "1", Maximum: "100"},
			{Type: "null"},
		},
		Extras: map[string]any{"x-unit": "items"},
	})
	checkSchema(t, NewParamsOneOfByJSONSchema(schema), `{
		"type":"object","properties":{"limit":{
			"anyOf":[{"type":"integer","minimum":1,"maximum":100},{"type":"null"}],
			"x-unit":"items"
		}}
	}`)
}

func TestNoToolParams(t *testing.T) {
	var spec ToolSpec
	if got, err := spec.Params.ToJSONSchema(); err != nil || got != nil {
		t.Fatalf("无参数工具应省略定义，得到 %v，%v", got, err)
	}
	checkSchema(t, NewParamsOneOfByParams(map[string]*ParameterInfo{}),
		`{"type":"object","properties":{},"additionalProperties":false}`)
}

func TestInvalidToolSchema(t *testing.T) {
	field := func(p *ParameterInfo) *ParamsOneOf {
		return NewParamsOneOfByParams(map[string]*ParameterInfo{"path": p})
	}
	cycle := &ParameterInfo{Type: TypeArray}
	cycle.ElemInfo = cycle
	for name, params := range map[string]*ParamsOneOf{
		"未选择":        {},
		"重复选择":       {params: map[string]*ParameterInfo{}, schema: &jsonschema.Schema{Type: "object"}},
		"空 Schema":   NewParamsOneOfByJSONSchema(nil),
		"顶层类型错误":     NewParamsOneOfByJSONSchema(&jsonschema.Schema{Type: "array"}),
		"顶层类型冲突":     NewParamsOneOfByJSONSchema(&jsonschema.Schema{Type: "object", TypeEnhanced: []string{"null"}}),
		"缺少字段定义":     field(nil),
		"未知类型":       field(&ParameterInfo{Type: "str"}),
		"数组缺少元素类型":   field(&ParameterInfo{Type: TypeArray}),
		"数组元素错误标记必填": field(&ParameterInfo{Type: TypeArray, ElemInfo: &ParameterInfo{Type: TypeString, Required: true}}),
		"负长度":        field(&ParameterInfo{Type: TypeString, MinLength: -1}),
		"约束类型冲突":     field(&ParameterInfo{Type: TypeInteger, MinLength: 1}),
		"循环引用":       field(cycle),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := params.ToJSONSchema(); !errors.Is(err, ErrInvalidToolSchema) {
				t.Fatalf("应返回 ErrInvalidToolSchema，得到 %v", err)
			}
		})
	}
}

func checkSchema(t *testing.T, params *ParamsOneOf, want string) {
	t.Helper()
	schema, err := params.ToJSONSchema()
	if err != nil {
		t.Fatal(err)
	}
	got, err := json.Marshal(schema)
	if err != nil {
		t.Fatal(err)
	}
	var actual, expected any
	if err := json.Unmarshal(got, &actual); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(want), &expected); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("参数定义不一致，得到 %s，期望 %s", got, want)
	}
}
