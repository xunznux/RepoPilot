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

// TestRunLoopCitations
// 输入：同一轮查 Eino 根目录和 compose，回答混用有效、重复和未知编号。
// 输出：移除含未知编号或缺乏直接依据的结论，保留已核实的路径和原有缺口，单条内按首次出现去重。
// 逻辑简述：执行真实注册表和 list_tree，核对模型所见的两条工具消息，再检查候选、证据表和余额。
func TestRunLoopCitations(t *testing.T) {
	scope, history := testAskInput()
	registry := tools.NewRegistry()
	var reads []string
	tool := tools.NewListTree(scope.Repos, func(_ context.Context, _, _, path string) (core.TreeListing, error) {
		reads = append(reads, path)
		if path == "." {
			return core.TreeListing{Entries: []core.TreeEntry{{Name: "compose", Mode: fs.ModeDir}}}, nil
		}
		return core.TreeListing{Entries: []core.TreeEntry{{Name: "tool_node.go"}}}, nil
	})
	if err := registry.Register(tool); err != nil {
		t.Fatal(err)
	}
	state := taskState{
		scope: scope, messages: history, modelRemaining: 6,
		tools: taskTools{remaining: 12, lookup: registry.Lookup},
	}
	assistant := roundAssistant("call_001", "call_002")
	assistant.ToolCalls[1].Function.Arguments = []byte(`{"path":"compose"}`)
	requests := 0
	model := loopModelFunc(func(_ context.Context, messages []core.Message, _ core.Options) (core.Message, error) {
		requests++
		if requests == 1 {
			return assistant, nil
		}
		if requests != 2 || len(messages) != 5 || !reflect.DeepEqual(messages[2], assistant) {
			t.Fatal("只应在完整回填后请求一次回答，不能因引用错误重新生成")
		}
		for i, want := range []treeMessageEvidence{
			{ID: "E1", Kind: "tree", Repo: scope.Repos[0].Name, SHA: scope.Repos[0].SHA, Path: ".", Text: "compose/"},
			{ID: "E2", Kind: "tree", Repo: scope.Repos[0].Name, SHA: scope.Repos[0].SHA, Path: "compose", Text: "tool_node.go"},
		} {
			msg := messages[3+i]
			var body toolMessageContent
			if msg.Role != core.RoleTool || msg.ToolCallID != assistant.ToolCalls[i].ID ||
				json.Unmarshal([]byte(msg.Content), &body) != nil || len(body.Evidence) != 1 || body.Evidence[0] != want {
				t.Fatal("模型必须先收到两条对应原请求且带有本次编号的目录结果")
			}
		}
		return core.Message{Role: core.RoleAssistant, ResponseMeta: &core.ResponseMeta{FinishReason: "stop"}, Content: `{
			"claims":[
				{"text":"根目录有 compose/","evidence_ids":["E1","E1"]},
				{"text":"compose/tool_node.go 存在","evidence_ids":["E2","E9"]},
				{"text":"根目录下的 compose/ 非空","evidence_ids":["E2","E1","E2"]},
				{"text":"存在路径「compose/tool_node.go」","evidence_ids":["E2","E2"]}
			],
			"unknowns":["缺少源码"]
		}`}, nil
	})
	got, err := state.runLoop(t.Context(), model, registry.Specs())
	want := answerCandidate{
		Claims: []candidateClaim{
			{Text: "存在路径「compose/」", EvidenceIDs: []string{"E1"}},
			{Text: "存在路径「compose/tool_node.go」", EvidenceIDs: []string{"E2"}},
		},
		Unknowns: []string{"缺少源码", "第 2 条候选结论引用了本次未返回的证据，已移除。", "第 3 条候选结论无法从所引目录清单直接确认，已移除。"},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("应按结论核验、按原顺序保留有效引用并补充缺口，得到错误 %v", err)
	}
	if !reflect.DeepEqual(reads, []string{".", "compose"}) || requests != 2 || state.modelRemaining != 4 ||
		state.tools.remaining != 10 || len(state.messages) != 4 || len(state.evidence.trees) != 2 {
		t.Fatal("引用检查不能修改历史、增删证据或消耗额外预算")
	}
}

// TestRunLoopUnseenCitation
// 输入：没有发起工具调用，模型直接引用系统示例中的 E1。另模拟新任务误带一份旧表。
// 输出：前者拒绝猜测，后者在发请求前拒绝装配，不扣额度也不清空原表。
// 逻辑简述：两次均只有一条用户消息，不能用本地留存的编号替代本次提供给模型的证据。
func TestRunLoopUnseenCitation(t *testing.T) {
	scope, history := testAskInput()
	state := taskState{scope: scope, messages: history, modelRemaining: 6, tools: taskTools{remaining: 12}}
	requests := 0
	model := loopModelFunc(func(context.Context, []core.Message, core.Options) (core.Message, error) {
		requests++
		answer, _ := testRootAnswer(true)
		return answer, nil
	})
	specs := []core.ToolSpec{tools.ListTreeSpec()}
	got, err := state.runLoop(t.Context(), model, specs)
	if !errors.Is(err, errInvalidCitation) || !reflect.DeepEqual(got, answerCandidate{}) || requests != 1 || state.modelRemaining != 5 ||
		state.tools.remaining != 12 || len(state.messages) != 1 || len(state.evidence.trees) != 0 {
		t.Error("即使猜中 compose/，也不能引用系统示例中的 E1")
	}
	stale := core.Evidence{Kind: "tree", Repo: scope.Repos[0].Name, SHA: scope.Repos[0].SHA, Path: ".", Text: "compose/"}
	state.evidence.registerTree(stale, false)
	got, err = state.runLoop(t.Context(), model, specs)
	if !errors.Is(err, errInvalidAskInput) || !reflect.DeepEqual(got, answerCandidate{}) ||
		requests != 1 || state.modelRemaining != 5 || len(state.evidence.trees) != 1 {
		t.Fatal("初始历史只有问题时必须拒绝预置的旧证据")
	}
}

// TestCheckCitationsExactIDs
// 输入：本次只登记 E1。分别用未知编号、相似编号和调用 ID 混在有效引用里，并附上模型给出的缺口。
// 输出：解析原样保留编号，引用核验拒绝整条结论。全部失效时错误可分类且不回显原文。
// 逻辑简述：错误位于首项和末项两种情况都应识别，原有 unknowns 不能掩盖全部引用失败。
func TestCheckCitationsExactIDs(t *testing.T) {
	var table taskEvidence
	table.registerTree(core.Evidence{Kind: "tree", Repo: "cloudwego/eino", SHA: "test-sha", Path: ".", Text: "compose/"}, false)
	for _, id := range []string{"E9", "e1", "E01", " E1 ", "call_001", "private-id"} {
		t.Run(id, func(t *testing.T) {
			body := `{"claims":[
				{"text":"private-a","evidence_ids":["` + id + `","E1"]},
				{"text":"private-b","evidence_ids":["E1","` + id + `"]}
			],"unknowns":["private-gap"]}`
			candidate, err := parseAnswerCandidate(body)
			if err != nil || len(candidate.Claims) != 2 || !reflect.DeepEqual(candidate.Claims[0].EvidenceIDs, []string{id, "E1"}) {
				t.Fatal("解析只检查格式，不能修复或过滤非空编号")
			}
			got, err := table.checkCitations(core.Repo{Name: "cloudwego/eino", SHA: "test-sha"}, candidate)
			if !errors.Is(err, errInvalidCitation) || errors.Is(err, errInvalidAnswerFormat) ||
				!reflect.DeepEqual(got, answerCandidate{}) || strings.Contains(err.Error(), "private") {
				t.Fatalf("全部引用无效时应只返回零值和脱敏的引用错误，得到 %v", err)
			}
		})
	}
}
