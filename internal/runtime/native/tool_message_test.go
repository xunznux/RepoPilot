package native

import (
	"context"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"reflect"
	"strings"
	"testing"

	"xunznux.top/repopilot/internal/core"
	"xunznux.top/repopilot/internal/tools"
)

// TestBuildToolMessageListTree
// 输入：同一目录工具分别收到根目录请求和缺少 path 的请求，目录读取由本地函数模拟。
// 输出：成功时保留授权后的目录证据，参数错误时只返回字段提示，两条消息各自引用原调用 ID。
// 逻辑简述：直接使用 D02 的执行结果，仅在测试中模拟任务为成功证据分配 E7。
func TestBuildToolMessageListTree(t *testing.T) {
	repo := core.Repo{
		Name: "cloudwego/eino", SHA: "2a53e467b071335fc9010f829f7a9aae76743668",
		Allow: []string{"compose/", "schema/"},
	}
	scope := core.Scope{Repos: []core.Repo{repo}}
	reads := 0
	tool := tools.NewListTree(scope.Repos, func(_ context.Context, name, sha, dir string) (core.TreeListing, error) {
		reads++
		if name != repo.Name || sha != repo.SHA || dir != "." {
			t.Fatal("应读取本次授权的根目录")
		}
		return core.TreeListing{Entries: []core.TreeEntry{
			{Name: "schema", Mode: fs.ModeDir},
			{Name: "hidden", Mode: fs.ModeDir},
			{Name: "compose", Mode: fs.ModeDir},
		}}, nil
	})

	call := rootCall("call_001")
	result, err := tool.Execute(t.Context(), scope, call.Function.Arguments)
	if err != nil || result.Code != "OK" || len(result.Evidence) != 1 {
		t.Fatal("根目录查询应产生一条证据")
	}
	result.Evidence[0].ID = "E7"
	checkToolMessage(t, call.ID, result, map[string]any{
		"code": "OK", "summary": "已列出可见的直接子项", "retryable": false, "truncated": false,
		"evidence": []any{map[string]any{
			"id": "E7", "kind": "tree", "repo": repo.Name, "sha": repo.SHA,
			"path": ".", "text": "compose/\nschema/",
		}},
	})

	bad, err := tool.Execute(t.Context(), scope, []byte(`{}`))
	if err != nil || bad.Code != "BAD_ARGS" || !strings.Contains(bad.Summary, "path") || reads != 1 {
		t.Fatal("缺少 path 时应返回字段提示且不再次读取目录")
	}
	checkToolMessage(t, "call_002", bad, map[string]any{
		"code": "BAD_ARGS", "summary": bad.Summary, "retryable": true, "truncated": false, "evidence": []any{},
	})
}

// TestBuildToolMessageEvidence
// 输入：带截断标记的多条目录证据，含特殊字符和无须交给模型的内部字段。
// 输出：仅保留目录字段，证据和原始编号均不改写。
// 逻辑简述：独立核对每项正文和顺序，防止只取首项、重复编码或将内部对象整体输出。
func TestBuildToolMessageEvidence(t *testing.T) {
	first := core.Evidence{
		ID: "E2", Kind: "tree", Repo: "cloudwego/eino", SHA: "test-sha", Path: ".", Text: "compose/\nschema/",
		URL: "private-url", Blob: "private-blob", RankDense: 1,
	}
	second := core.Evidence{
		ID: "E5", Kind: "tree", Repo: first.Repo, SHA: first.SHA, Path: "schema", Text: "a\"b.go\n目录/",
	}
	result := core.ToolResult{
		Code: "OK", Summary: "目录", Truncated: true, Evidence: []core.Evidence{first, second},
	}
	checkToolMessage(t, " 007 ", result, map[string]any{
		"code": "OK", "summary": "目录", "retryable": false, "truncated": true,
		"evidence": []any{
			map[string]any{"id": "E2", "kind": "tree", "repo": first.Repo, "sha": first.SHA, "path": ".", "text": first.Text},
			map[string]any{"id": "E5", "kind": "tree", "repo": second.Repo, "sha": second.SHA, "path": "schema", "text": second.Text},
		},
	})
	if !reflect.DeepEqual(result.Evidence, []core.Evidence{first, second}) {
		t.Fatal("生成消息时修改了输入证据")
	}
}

// TestBuildToolMessageWithoutEvidence
// 输入：完整空目录、截断后没有可见项和读取超时三种结果。
// 输出：证据均为空数组，状态和两个布尔字段按原值保留。
// 逻辑简述：区分查不到、无法确认和可重试的失败，消息转换不执行重试。
func TestBuildToolMessageWithoutEvidence(t *testing.T) {
	for _, result := range []core.ToolResult{
		{Code: "EMPTY", Summary: "未找到可见的直接子项"},
		{Code: "UNAVAILABLE", Summary: "目录响应不完整，无法确认可见子项", Truncated: true},
		{Code: "TIMEOUT", Summary: "读取目录超时", Retryable: true},
	} {
		t.Run(result.Code, func(t *testing.T) {
			checkToolMessage(t, "call_003", result, map[string]any{
				"code": result.Code, "summary": result.Summary, "retryable": result.Retryable,
				"truncated": result.Truncated, "evidence": []any{},
			})
		})
	}
}

// TestBuildToolMessageInvalid
// 输入：缺少关联编号、不可回填的结果、证据不完整或正文无法编码。
// 输出：只返回可分类的错误和消息零值。
// 逻辑简述：错误不能泄露原始数据，尤其不能在后一项异常时留下部分成功消息。
func TestBuildToolMessageInvalid(t *testing.T) {
	valid := core.Evidence{ID: "E1", Kind: "tree", Repo: "cloudwego/eino", SHA: "test-sha", Path: ".", Text: "compose/"}
	missingID, wrongKind, missingSHA, missingText := valid, valid, valid, valid
	missingID.ID = " "
	wrongKind.Kind = "private-kind"
	missingSHA.SHA = ""
	missingText.Text = ""
	for _, tc := range []struct {
		name   string          // 本例违反的回填约定。
		id     string          // 助手请求的原始调用 ID，含缺失和纯空白的反例。
		result core.ToolResult // 待转换的结果，用于检查状态、证据和正文编码。
		want   error           // 预期错误，errMissingToolCallID 表示缺少调用编号，errInvalidToolResult 表示结果不可回填。
	}{
		{"空编号", "", core.ToolResult{Code: "EMPTY"}, errMissingToolCallID},
		{"空白编号", " \t", core.ToolResult{Code: "EMPTY"}, errMissingToolCallID},
		{"零值结果", "private-id", core.ToolResult{}, errInvalidToolResult},
		{"未知状态", "private-id", core.ToolResult{Code: "private-code"}, errInvalidToolResult},
		{"越权应终止", "private-id", core.ToolResult{Code: "FORBIDDEN"}, errInvalidToolResult},
		{"成功但无证据", "private-id", core.ToolResult{Code: "OK"}, errInvalidToolResult},
		{"参数错误缺少修正提示", "private-id", core.ToolResult{Code: "BAD_ARGS", Summary: " "}, errInvalidToolResult},
		{"失败夹带证据", "private-id", core.ToolResult{Code: "BAD_ARGS", Summary: "缺少 path", Evidence: []core.Evidence{valid}}, errInvalidToolResult},
		{"第二项未编号", "private-id", core.ToolResult{Code: "OK", Evidence: []core.Evidence{valid, missingID}}, errInvalidToolResult},
		{"非目录证据", "private-id", core.ToolResult{Code: "OK", Evidence: []core.Evidence{wrongKind}}, errInvalidToolResult},
		{"缺少锁定提交", "private-id", core.ToolResult{Code: "OK", Evidence: []core.Evidence{missingSHA}}, errInvalidToolResult},
		{"缺少可见子项", "private-id", core.ToolResult{Code: "OK", Evidence: []core.Evidence{missingText}}, errInvalidToolResult},
		{"摘要编码失败", "private-id", core.ToolResult{Code: "EMPTY", Summary: "private-\xff"}, errInvalidToolResult},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := buildToolMessage(tc.id, tc.result)
			if !errors.Is(err, tc.want) || !reflect.DeepEqual(got, core.Message{}) {
				t.Fatal("应拒绝整个结果并保留错误类别")
			}
			if strings.Contains(err.Error(), "private") {
				t.Fatal("错误回显了调用或结果中的原文")
			}
		})
	}
}

// checkToolMessage
// 输入：原始调用 ID、待回填结果、预期的 JSON 对象。
// 输出：消息角色、关联 ID 或正文不符合约定时令测试失败。
// 逻辑简述：只解码一次正文，用独立的键值集合检查字段名、值和多余字段，不依赖 JSON 键的顺序。
func checkToolMessage(t *testing.T, id string, result core.ToolResult, want map[string]any) {
	t.Helper()
	msg, err := buildToolMessage(id, result)
	if err != nil {
		t.Fatal(err)
	}
	if msg.Role != core.RoleTool || msg.ToolCallID != id || msg.ToolCalls != nil || msg.ResponseMeta != nil {
		t.Fatal("结果应为只引用原始编号的 tool 消息")
	}
	var body map[string]any
	if err := json.Unmarshal([]byte(msg.Content), &body); err != nil || !reflect.DeepEqual(body, want) {
		t.Fatal("正文应能一次解码为约定的结果对象，且只含模型可见字段")
	}
}
