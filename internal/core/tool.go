package core

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/eino-contrib/jsonschema"
)

// ToolSpec 描述可供模型选择的工具。实际调用参数保存在 FunctionCall.Arguments 中。
type ToolSpec struct {
	Name        string       // 工具的唯一注册名，模型通过 FunctionCall.Name 指定它。
	Description string       // 向模型说明工具用途、适用条件和输入约定。
	Params      *ParamsOneOf // nil 表示工具无需参数。
}

// DataType 对应 JSON Schema 的基本类型。
type DataType string

const (
	TypeObject  DataType = "object"
	TypeArray   DataType = "array"
	TypeString  DataType = "string"
	TypeInteger DataType = "integer"
	TypeNumber  DataType = "number"
	TypeBoolean DataType = "boolean"
	TypeNull    DataType = "null"
)

// ParameterInfo 用简写方式描述工具参数中的对象字段或数组元素。
// 对象和数组可以递归嵌套。简写无法表达的约束可通过完整的 JSON Schema 声明。
type ParameterInfo struct {
	// Type 指定字段或数组元素的类型。object 表示对象，array 表示数组，string 表示字符串，
	// integer 表示整数，number 表示数值（含整数），boolean 表示布尔值，null 表示空值。
	Type DataType
	// Desc 向模型说明参数的用途和取值含义，例如“根目录用点号表示”。
	Desc string
	// Required 为 true 时，字段名会列入父对象的 required。数组元素不能设置为 true。
	Required bool
	// Enum 列出允许的字符串取值，留空表示不限制枚举值。
	Enum []string
	// MinLength 指定字符串的最小长度。零表示不设下限，负数无效。
	MinLength int
	// ElemInfo 描述数组元素的类型和约束，仅数组类型可用且必填。
	ElemInfo *ParameterInfo
	// SubParams 仅用于对象，按字段名保存子字段定义。生成的对象拒绝未声明的字段。
	SubParams map[string]*ParameterInfo
}

// ParamsOneOf 通过两个构造函数选择一种参数描述方式，适配器统一调用 ToJSONSchema。
type ParamsOneOf struct {
	params map[string]*ParameterInfo // 简写形式，按参数名保存字段定义，由 ToJSONSchema 递归转换。
	schema *jsonschema.Schema        // 完整的对象 Schema，与 params 二选一。校验顶层类型后按只读方式使用。
}

// NewParamsOneOfByParams 接收字段定义。构造后应将参数树视为只读。
func NewParamsOneOfByParams(params map[string]*ParameterInfo) *ParamsOneOf {
	return &ParamsOneOf{params: params}
}

// NewParamsOneOfByJSONSchema 接收完整的 Schema。构造后应将其视为只读。
func NewParamsOneOfByJSONSchema(schema *jsonschema.Schema) *ParamsOneOf {
	return &ParamsOneOf{schema: schema}
}

// ErrInvalidToolSchema 表示工具声明有误，与模型传入的实参错误分开处理。
var ErrInvalidToolSchema = errors.New("工具参数定义无效")

// ToJSONSchema 返回只读的工具参数定义。完整 Schema 只检查顶层对象类型。
// 无参工具返回 nil，由模型适配器决定如何省略参数。
func (p *ParamsOneOf) ToJSONSchema() (*jsonschema.Schema, error) {
	if p == nil {
		return nil, nil
	}
	hasParams, hasSchema := p.params != nil, p.schema != nil
	if hasParams == hasSchema {
		return nil, fmt.Errorf("%w：必须选择一种参数定义方式", ErrInvalidToolSchema)
	}
	if hasSchema {
		if p.schema.Type != string(TypeObject) || p.schema.TypeEnhanced != nil {
			return nil, fmt.Errorf("%w：顶层 type 必须为 object", ErrInvalidToolSchema)
		}
		return p.schema, nil
	}

	root := &ParameterInfo{Type: TypeObject, SubParams: p.params}
	schema, err := parameterSchema(root, make(map[*ParameterInfo]bool))
	if err != nil {
		return nil, fmt.Errorf("%w：%w", ErrInvalidToolSchema, err)
	}
	return schema, nil
}

func parameterSchema(info *ParameterInfo, visiting map[*ParameterInfo]bool) (*jsonschema.Schema, error) {
	if info == nil {
		return nil, errors.New("缺少参数定义")
	}
	// 只检测当前递归路径，允许不同字段共用同一份定义。
	if visiting[info] {
		return nil, errors.New("参数定义存在循环引用")
	}
	visiting[info] = true
	defer delete(visiting, info)

	// SubParams 只适用于对象，ElemInfo 只适用于数组，Enum 和 MinLength 只适用于字符串。
	// 在按类型转换前拒绝不匹配的约束，避免下方 switch 静默忽略它们，例如给整数设置 MinLength。
	if info.Type != TypeObject && info.SubParams != nil ||
		info.Type != TypeArray && info.ElemInfo != nil ||
		info.Type != TypeString && (len(info.Enum) > 0 || info.MinLength != 0) {
		return nil, fmt.Errorf("参数约束与类型 %q 不匹配", info.Type)
	}
	schema := &jsonschema.Schema{Type: string(info.Type), Description: info.Desc}
	switch info.Type {
	case TypeObject:
		schema.Properties = jsonschema.NewProperties()
		schema.AdditionalProperties = jsonschema.FalseSchema
		// 固定 properties 和 required 的顺序，避免 Go map 遍历顺序影响请求和回放。
		for _, name := range slices.Sorted(maps.Keys(info.SubParams)) {
			field := info.SubParams[name]
			child, err := parameterSchema(field, visiting)
			if err != nil {
				return nil, fmt.Errorf("字段 %q：%w", name, err)
			}
			schema.Properties.Set(name, child)
			if field.Required {
				schema.Required = append(schema.Required, name)
			}
		}
	case TypeArray:
		if info.ElemInfo != nil && info.ElemInfo.Required {
			return nil, errors.New("required 只能标记对象字段，不能标记数组元素")
		}
		items, err := parameterSchema(info.ElemInfo, visiting)
		if err != nil {
			return nil, fmt.Errorf("数组元素：%w", err)
		}
		schema.Items = items
	case TypeString:
		if info.MinLength < 0 {
			return nil, errors.New("minLength 不能为负数")
		}
		if info.MinLength > 0 {
			minLength := uint64(info.MinLength)
			schema.MinLength = &minLength
		}
		for _, value := range info.Enum {
			schema.Enum = append(schema.Enum, value)
		}
	case TypeInteger, TypeNumber, TypeBoolean, TypeNull:
		// 这些类型无需附加字段。
	default:
		return nil, fmt.Errorf("未知参数类型 %q", info.Type)
	}
	return schema, nil
}
