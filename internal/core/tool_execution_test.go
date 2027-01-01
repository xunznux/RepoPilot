package core_test

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"xunznux.top/repopilot/internal/core"
)

// treeFixture 只演示单仓目录查询的输入输出，不访问 GitHub，也不代替实际的权限校验。
type treeFixture struct{}

func (treeFixture) Spec() core.ToolSpec {
	return core.ToolSpec{
		Name:        "list_tree",
		Description: "列出目录的直接子项",
		Params: core.NewParamsOneOfByParams(map[string]*core.ParameterInfo{
			"path": {Type: core.TypeString, Required: true, MinLength: 1},
		}),
	}
}

func (treeFixture) Execute(ctx context.Context, scope core.Scope, args json.RawMessage) (core.ToolResult, error) {
	// 取消来自调用方，保留原错误，避免被当成可以修正的参数问题。
	if err := ctx.Err(); err != nil {
		return core.ToolResult{}, err
	}
	if len(scope.Repos) != 1 {
		return core.ToolResult{}, errors.New("测试样例需要一个仓库")
	}
	var input struct {
		Path string `json:"path"` // 模拟工具接收的非空目录路径，根目录用 "." 表示。
	}
	if err := json.Unmarshal(args, &input); err != nil || input.Path == "" {
		return core.ToolResult{Code: "BAD_ARGS", Summary: "需要目录路径"}, nil
	}
	repo := scope.Repos[0]
	return core.ToolResult{
		Code:    "OK",
		Summary: "找到一个直接子项",
		Evidence: []core.Evidence{{
			Kind: "tree", Repo: repo.Name, SHA: repo.SHA, Path: input.Path, Text: "compose/",
		}},
	}, nil
}

func treeScope(sha string) core.Scope {
	return core.Scope{Repos: []core.Repo{{
		Name: "cloudwego/eino", SHA: sha, Allow: []string{"compose/"},
	}}}
}

func TestToolContract(t *testing.T) {
	var tool core.Tool = treeFixture{}
	opts, err := core.ResolveOptions(
		core.WithTools([]core.ToolSpec{tool.Spec()}),
		core.WithToolChoice(core.ToolChoiceForced, "list_tree"),
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(opts.Tools) != 1 || opts.Tools[0].Name != "list_tree" {
		t.Fatal("模型选项应保留工具声明")
	}
	schema, err := opts.Tools[0].Params.ToJSONSchema()
	if err != nil || schema == nil || !reflect.DeepEqual(schema.Required, []string{"path"}) {
		t.Fatalf("list_tree 应声明必填的 path，得到 %v，%v", schema, err)
	}

	// 两次独立测试保持模型实参不变，只切换应用绑定的模拟提交。
	call := core.ToolCall{
		ID:       "call_007",
		Function: core.FunctionCall{Name: "list_tree", Arguments: json.RawMessage(`{"path":"."}`)},
	}
	for _, sha := range []string{strings.Repeat("a", 40), strings.Repeat("b", 40)} {
		got, err := tool.Execute(t.Context(), treeScope(sha), call.Function.Arguments)
		if err != nil {
			t.Fatal(err)
		}
		want := core.Evidence{Kind: "tree", Repo: "cloudwego/eino", SHA: sha, Path: ".", Text: "compose/"}
		if got.Code != "OK" || got.Truncated || len(got.Evidence) != 1 || got.Evidence[0] != want {
			t.Fatalf("目录结果与本次查询不符：%+v", got)
		}
	}
}

func TestToolContractFailures(t *testing.T) {
	var tool core.Tool = treeFixture{}
	scope := treeScope(strings.Repeat("a", 40))

	// 空对象能通过 D01 格式检查，工具仍可以报告缺少业务字段。
	got, err := tool.Execute(t.Context(), scope, json.RawMessage(`{}`))
	if err != nil || got.Code != "BAD_ARGS" || len(got.Evidence) != 0 {
		t.Fatalf("缺少路径应返回 BAD_ARGS 且无证据：%+v，%v", got, err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	got, err = tool.Execute(ctx, scope, json.RawMessage(`{"path":"."}`))
	if !errors.Is(err, context.Canceled) || !reflect.DeepEqual(got, core.ToolResult{}) {
		t.Fatalf("已取消的调用应返回零值和取消错误：%+v，%v", got, err)
	}
}
