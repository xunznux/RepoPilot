package model

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/eino-contrib/jsonschema"
	"github.com/openai/openai-go/v3"

	"xunznux.top/repopilot/internal/core"
)

func TestToTools(t *testing.T) {
	all := core.WithTools([]core.ToolSpec{{Name: "list_tree"}, {Name: "read_file"}, {Name: "search_code"}})
	list := map[string]any{"type": "function", "function": map[string]any{"name": "list_tree"}}
	read := map[string]any{"type": "function", "function": map[string]any{"name": "read_file"}}
	search := map[string]any{"type": "function", "function": map[string]any{"name": "search_code"}}
	for _, tc := range []struct {
		name       string        // 候选工具筛选场景。
		opts       []core.Option // 本次请求的声明、选择策略和候选名称。
		wantTools  []any         // 按声明顺序发送的 tools 数组，nil 表示省略该字段。
		wantChoice any           // 预期的 tool_choice，auto 自选，required 至少调用一个，none 禁止调用，function 对象指定函数，nil 省略字段。
	}{
		{"无工具时省略两个字段", nil, nil, nil},
		{"空名单保留全部声明", []core.Option{all}, []any{list, read, search}, "auto"},
		{
			"自动模式只声明候选工具",
			[]core.Option{all, core.WithToolChoice(core.ToolChoiceAuto, "read_file")},
			[]any{read}, "auto",
		},
		{
			"强制指定单个工具",
			[]core.Option{all, core.WithToolChoice(core.ToolChoiceForced, "read_file")},
			[]any{read}, read,
		},
		{
			"强制多候选按声明顺序输出",
			[]core.Option{all, core.WithToolChoice(core.ToolChoiceForced, "search_code", "list_tree")},
			[]any{list, search}, "required",
		},
		{
			"禁止调用仍保留全部声明",
			[]core.Option{all, core.WithToolChoice(core.ToolChoiceForbidden)},
			[]any{list, read, search}, "none",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts, err := core.ResolveOptions(tc.opts...)
			if err != nil {
				t.Fatal(err)
			}
			tools, err := toTools(opts)
			if err != nil {
				t.Fatal(err)
			}
			body := sdkJSONBody(t, openai.ChatCompletionNewParams{Tools: tools, ToolChoice: toToolChoice(opts)})
			if got, ok := body["tools"]; ok != (tc.wantTools != nil) || (ok && !reflect.DeepEqual(got, tc.wantTools)) {
				t.Fatalf("tools 存在=%t，值=%v，期望=%v", ok, got, tc.wantTools)
			}
			if got, ok := body["tool_choice"]; ok != (tc.wantChoice != nil) || !reflect.DeepEqual(got, tc.wantChoice) {
				t.Fatalf("tool_choice 存在=%t，值=%v，期望=%v", ok, got, tc.wantChoice)
			}
		})
	}
}

func TestToToolsInvalidSchema(t *testing.T) {
	all := core.WithTools([]core.ToolSpec{
		{Name: "list_tree"},
		{Name: "read_file", Params: core.NewParamsOneOfByJSONSchema(&jsonschema.Schema{Type: "string"})},
	})
	t.Run("跳过未入选工具的无效定义", func(t *testing.T) {
		opts, err := core.ResolveOptions(all, core.WithToolChoice(core.ToolChoiceAuto, "list_tree"))
		if err != nil {
			t.Fatal(err)
		}
		tools, err := toTools(opts)
		if err != nil || len(tools) != 1 {
			t.Fatalf("期望仅转换 list_tree，得到 %v, %v", tools, err)
		}
	})
	t.Run("入选工具转换失败时丢弃部分结果", func(t *testing.T) {
		opts, err := core.ResolveOptions(all)
		if err != nil {
			t.Fatal(err)
		}
		tools, err := toTools(opts)
		if tools != nil || !errors.Is(err, core.ErrInvalidToolSchema) || !strings.Contains(err.Error(), "read_file") {
			t.Fatalf("期望 nil 和带 read_file 的 ErrInvalidToolSchema，得到 %v, %v", tools, err)
		}
	})
}

func TestToTool(t *testing.T) {
	const desc = "列出当前授权仓库中指定目录的直接子项，根目录使用点号。"
	for _, tc := range []struct {
		name string         // 单个工具声明的编码场景。
		spec core.ToolSpec  // 待转换的工具名、说明和参数定义。
		want map[string]any // 编码后 tools 数组中的函数工具对象，用于核对可选字段是否省略。
	}{
		{
			name: "list_tree 完整声明",
			spec: core.ToolSpec{
				Name:        "list_tree",
				Description: desc,
				Params: core.NewParamsOneOfByParams(map[string]*core.ParameterInfo{
					"path": {Type: core.TypeString, MinLength: 1, Required: true},
				}),
			},
			want: map[string]any{
				"type": "function",
				"function": map[string]any{
					"name":        "list_tree",
					"description": desc,
					"parameters":  wantListTreeParameters(),
				},
			},
		},
		{
			name: "无描述无参数时省略可选字段",
			spec: core.ToolSpec{Name: "status"},
			want: map[string]any{"type": "function", "function": map[string]any{"name": "status"}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tool, err := toTool(tc.spec)
			if err != nil {
				t.Fatal(err)
			}
			req := openai.ChatCompletionNewParams{Tools: []openai.ChatCompletionToolUnionParam{tool}}
			body := sdkJSONBody(t, req)
			if !reflect.DeepEqual(body["tools"], []any{tc.want}) {
				t.Fatalf("tools = %#v，期望仅包含 %#v", body["tools"], tc.want)
			}
		})
	}
}

func TestToToolInvalidSchema(t *testing.T) {
	spec := core.ToolSpec{
		Name:   "list_tree",
		Params: core.NewParamsOneOfByJSONSchema(&jsonschema.Schema{Type: "string"}),
	}
	tool, err := toTool(spec)
	if !errors.Is(err, core.ErrInvalidToolSchema) || !strings.Contains(err.Error(), spec.Name) {
		t.Fatalf("期望带工具名的 ErrInvalidToolSchema，得到 %v", err)
	}
	if !reflect.DeepEqual(tool, openai.ChatCompletionToolUnionParam{}) {
		t.Fatalf("转换失败时返回了部分工具声明：%+v", tool)
	}
}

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
	body := sdkJSONBody(t, openai.FunctionDefinitionParam{Name: "test", Parameters: got})
	value, present := body["parameters"]
	if present != (want != nil) || (present && !reflect.DeepEqual(value, want)) {
		t.Fatalf("SDK 编码结果 %#v，期望 parameters 为 %#v", body, want)
	}
}

func sdkJSONBody(t *testing.T, v any) map[string]any {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&body); err != nil {
		t.Fatal(err)
	}
	return body
}

func wantListTreeParameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path": map[string]any{"type": "string", "minLength": json.Number("1")},
		},
		"required":             []any{"path"},
		"additionalProperties": false,
	}
}

func TestToFunctionParameters(t *testing.T) {
	minLength := uint64(1)
	properties := jsonschema.NewProperties()
	properties.Set("path", &jsonschema.Schema{Type: "string", MinLength: &minLength})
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
			assertFunctionParameters(t, params, wantListTreeParameters())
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
