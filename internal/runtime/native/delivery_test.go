package native

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"reflect"
	"strings"
	"testing"
	"time"

	"xunznux.top/repopilot/internal/core"
	"xunznux.top/repopilot/internal/tools"
)

// TestDeliveryOutcomes
// 输入：同一轮查根目录与 compose，最后一次生成分别给出完整回答、部分依据、缺证或非法正文。
// 输出：核验后的结论、原编号的证据定位与缺口，或带错误的失败答复。
// 逻辑简述：四组都刚好耗尽两项预算，只有真正被预算阻止的操作才算预算不足。
func TestDeliveryOutcomes(t *testing.T) {
	for _, tc := range []struct {
		name    string       // 交付四问中的场景。
		content string       // 模型的最终正文，应用仍须解析和核对。
		status  string       // answered 全部有据、partial 部分有据、abstained 正常缺证、failed 异常结束。
		reason  string       // complete 完整、insufficient_evidence 依据不足、invalid_output 正文无效。
		claims  []core.Claim // 通过核验的标准句和去重编号。
		gaps    []string     // 模型声明的缺口和核验中发现的问题。
		ids     []string     // 按任务登记顺序展示的证据编号。
		cause   error        // nil 表示正常交付，格式错误须保留可识别的原因。
	}{
		{
			"A 两条结论共用 E2", `{"claims":[{"text":"存在路径「compose/tool_node.go」。","evidence_ids":["E2","E2"]},{"text":"存在路径「compose/graph.go」","evidence_ids":["E2"]}],"unknowns":[]}`,
			"answered", "complete", []core.Claim{
				{Text: "存在路径「compose/tool_node.go」", EvidenceIDs: []string{"E2"}},
				{Text: "存在路径「compose/graph.go」", EvidenceIDs: []string{"E2"}},
			}, []string{}, []string{"E2"}, nil,
		},
		{
			"B 保留一条并说明缺口", `{"claims":[{"text":"根目录有 compose/","evidence_ids":["E1"]},{"text":"未核实的内容","evidence_ids":["E9"]}],"unknowns":["缺少源码"]}`,
			"partial", "insufficient_evidence", []core.Claim{{Text: "存在路径「compose/」", EvidenceIDs: []string{"E1"}}},
			[]string{"缺少源码", "第 2 条候选结论引用了本次未返回的证据，已移除。"}, []string{"E1"}, nil,
		},
		{
			"C 目录无法证明调度行为", `{"claims":[{"text":"采用并发调度","evidence_ids":["E2"]}],"unknowns":[]}`,
			"abstained", "insufficient_evidence", []core.Claim{},
			[]string{"第 1 条候选结论无法从所引目录清单直接确认，已移除。"}, []string{}, nil,
		},
		{
			"D 无法再重写", "private-body", "failed", "invalid_output",
			[]core.Claim{}, []string{}, []string{"E1", "E2"}, errInvalidAnswerFormat,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			scope, messages := testAskInput()
			repo := scope.Repos[0]
			n := 0
			state := testRoundState(2, func(context.Context) (core.ToolResult, error) {
				n++
				e := core.Evidence{Kind: "tree", Repo: repo.Name, SHA: repo.SHA, Path: ".", Text: "compose/",
					URL: "https://private.invalid", RankDense: 2, Symbol: "private-symbol"}
				if n == 2 {
					e.Path, e.Text = "compose", "tool_node.go\ngraph.go"
				}
				return core.ToolResult{Code: "OK", Evidence: []core.Evidence{e}}, nil
			})
			state.scope, state.messages, state.modelRemaining = scope, messages, 2
			model := loopModelFunc(func(_ context.Context, history []core.Message, _ core.Options) (core.Message, error) {
				if len(history) == 2 {
					calls := roundAssistant("a", "b")
					calls.ToolCalls[1].Function.Arguments = []byte(`{"path":"compose"}`)
					return calls, nil
				}
				return core.Message{Role: core.RoleAssistant, Content: tc.content, ResponseMeta: &core.ResponseMeta{FinishReason: "stop"}}, nil
			})
			got, err := state.runAndBuildAnswer(t.Context(), "demo-01", model, []core.ToolSpec{tools.ListTreeSpec()})
			want := core.Answer{RunID: "demo-01", Status: tc.status, StopReason: tc.reason, Claims: tc.claims,
				Evidence: []core.Evidence{}, Unknowns: tc.gaps}
			for _, id := range tc.ids {
				e := core.Evidence{ID: id, Kind: "tree", Repo: repo.Name, SHA: repo.SHA, Path: ".",
					URL: "https://github.com/cloudwego/eino/tree/" + repo.SHA}
				if id == "E2" {
					e.Path, e.URL = "compose", e.URL+"/compose"
				}
				want.Evidence = append(want.Evidence, e)
			}
			if !errors.Is(err, tc.cause) || !reflect.DeepEqual(got, want) {
				t.Fatalf("交付内容或分类错误，得到 %s/%s，错误 %v", got.Status, got.StopReason, err)
			}
			if state.modelRemaining != 0 || state.tools.remaining != 0 || len(state.evidence.trees) != 2 ||
				state.evidence.trees[1].evidence.Text != "tool_node.go\ngraph.go" {
				t.Fatal("筛选对外证据不能消耗额度、删除未引用项或清空内部清单")
			}
		})
	}
}

// TestDeliveryReadOutcomes
// 输入：工具先返回可回填的故障、空集或无调用，部分用例下一轮恢复。
// 输出：仅故障时保留失败分类，查证成功时按最终结论和缺口正常交付。
// 逻辑简述：对照相同的缺证正文，验证任务依据实际执行结果判断，不能按模型的措辞猜测。
func TestDeliveryReadOutcomes(t *testing.T) {
	for _, tc := range []struct {
		name   string   // 目录查证与恢复的场景。
		codes  []string // 每轮一项，OK 成功、EMPTY 空集、BAD_ARGS 参数错误、TIMEOUT 超时、RATE_LIMITED 限流、UNAVAILABLE 不可用。
		status string   // answered 有据、abstained 正常缺证、failed 读取失败。
		reason string   // complete 完整、insufficient_evidence 缺证、timeout 超时、dependency_error 服务不可用。
		cause  error    // 已恢复或正常结束时为 nil。
	}{
		{"无工具调用", nil, "abstained", "insufficient_evidence", nil},
		{"空集", []string{"EMPTY"}, "abstained", "insufficient_evidence", nil},
		{"无可用服务", []string{"UNAVAILABLE"}, "failed", "dependency_error", errTreeUnavailable},
		{"限流", []string{"RATE_LIMITED"}, "failed", "dependency_error", errTreeUnavailable},
		{"超时后参数错误", []string{"TIMEOUT", "BAD_ARGS"}, "failed", "timeout", errTreeTimeout},
		{"故障后读到空集", []string{"UNAVAILABLE", "EMPTY"}, "abstained", "insufficient_evidence", nil},
		{"先超时后恢复", []string{"TIMEOUT", "OK"}, "answered", "complete", nil},
		{"已有直接依据", []string{"OK", "UNAVAILABLE"}, "answered", "complete", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			scope, messages := testAskInput()
			n := 0
			state := testRoundState(12, func(context.Context) (core.ToolResult, error) {
				result := core.ToolResult{Code: tc.codes[n], Summary: "模拟最终结果"}
				n++
				if result.Code == "OK" {
					result.Evidence = []core.Evidence{{Kind: "tree", Repo: scope.Repos[0].Name, SHA: scope.Repos[0].SHA, Path: ".", Text: "compose/"}}
				}
				return result, nil
			})
			state.scope, state.messages, state.modelRemaining = scope, messages, 6
			model := loopModelFunc(func(context.Context, []core.Message, core.Options) (core.Message, error) {
				if n < len(tc.codes) {
					return roundAssistant(fmt.Sprintf("call_%d", n)), nil
				}
				reply, _ := testRootAnswer(tc.status == "answered")
				return reply, nil
			})
			got, err := state.runAndBuildAnswer(t.Context(), "read", model, []core.ToolSpec{tools.ListTreeSpec()})
			if !errors.Is(err, tc.cause) || got.Status != tc.status || got.StopReason != tc.reason || n != len(tc.codes) ||
				(got.Status == "abstained") != (len(got.Unknowns) == 1) || (got.Status == "answered") != (len(got.Claims) == 1) {
				t.Fatalf("读取结果分类错误，得到 %s/%s，错误 %v", got.Status, got.StopReason, err)
			}
		})
	}
}

// TestDeliveryStopAfterEvidence
// 输入：根目录已回填，第二次生成触发预算不足、越权、模型协议错误、无效引用或超时。
// 输出：错误链可分类，越权时不交付定位，其余情况只附正式表中的 E1。
// 逻辑简述：先取得同一份依据，再改变终止原因。检查没有把有证据的异常任务当成部分成功。
func TestDeliveryStopAfterEvidence(t *testing.T) {
	guess, _ := testRootAnswer(true)
	guess.Content = strings.Replace(guess.Content, "E1", "E9", 1)
	for _, tc := range []struct {
		name     string       // 第二次模型请求的终止场景。
		reply    core.Message // 受控助手消息，错误时忽略。
		modelErr error        // 生成错误，nil 表示响应到达循环。
		wantErr  error        // 可从返回值追溯到的分类原因。
		reason   string       // budget_exhausted 余额不足、forbidden 越权、invalid_output 输出无效、timeout 超时。
	}{
		{"整批无法启动", roundAssistant("b", "c"), nil, errToolBudgetExhausted, "budget_exhausted"},
		{"第二轮越权", roundAssistant("b"), nil, errToolForbidden, "forbidden"},
		{"缺失调用编号", roundAssistant(""), nil, errMissingToolCallID, "invalid_output"},
		{"跨轮重复", roundAssistant("a"), nil, errReusedToolCallID, "invalid_output"},
		{"本次无效引用", guess, nil, core.ErrInvalidCitation, "invalid_output"},
		{"适配器拒绝响应", core.Message{}, fmt.Errorf("private-response: %w", core.ErrInvalidModelResponse), core.ErrInvalidModelResponse, "invalid_output"},
		{"生成超时", core.Message{}, fmt.Errorf("private-timeout: %w", context.DeadlineExceeded), context.DeadlineExceeded, "timeout"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			scope, messages := testAskInput()
			n := 0
			state := testRoundState(2, func(context.Context) (core.ToolResult, error) {
				n++
				if n > 1 {
					return core.ToolResult{Code: "FORBIDDEN"}, nil
				}
				return core.ToolResult{Code: "OK", Evidence: []core.Evidence{{Kind: "tree", Repo: scope.Repos[0].Name, SHA: scope.Repos[0].SHA, Path: ".", Text: "compose/"}}}, nil
			})
			state.scope, state.messages, state.modelRemaining = scope, messages, 6
			model := loopModelFunc(func(context.Context, []core.Message, core.Options) (core.Message, error) {
				if n == 0 {
					return roundAssistant("a"), nil
				}
				return tc.reply, tc.modelErr
			})
			got, err := state.runAndBuildAnswer(t.Context(), "run-test", model, []core.ToolSpec{tools.ListTreeSpec()})
			if !errors.Is(err, tc.wantErr) || strings.Contains(err.Error(), "private") || got.Status != "failed" || got.StopReason != tc.reason ||
				len(got.Claims) != 0 || len(got.Unknowns) != 0 || len(state.messages) != 3 || len(state.evidence.trees) != 1 || state.modelRemaining != 4 {
				t.Fatalf("终止原因或完整轮次错误，得到 %s/%s", got.Status, got.StopReason)
			}
			if tc.reason == "forbidden" {
				if n != 2 || len(got.Evidence) != 0 {
					t.Fatal("越权应收起定位，正式表仍保留第一轮")
				}
			} else if n != 1 || len(got.Evidence) != 1 || got.Evidence[0].ID != "E1" {
				t.Fatal("未执行第二轮工具时只能返回第一轮的定位")
			}
		})
	}
}

// TestDeliveryEarlyStop
// 输入：首次生成前取消、超时或无预算。取消时还模拟误带上次任务的旧证据。
// 输出：每次分配独立运行编号，即便未调用模型也能分类，旧表不外发。
// 逻辑简述：上下文错误优先于预算判断，显式空数组由任务交付入口创建。
func TestDeliveryEarlyStop(t *testing.T) {
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	expired, stop := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
	defer stop()
	ids := map[string]bool{}
	for _, tc := range []struct {
		ctx    context.Context // 进入循环时已取消、已截止或仍有效。
		cause  error           // 导致任务不能开始的原因。
		reason string          // cancelled 取消、timeout 超时、budget_exhausted 无生成额度。
	}{
		{cancelled, context.Canceled, "cancelled"},
		{expired, context.DeadlineExceeded, "timeout"},
		{t.Context(), errModelBudgetExhausted, "budget_exhausted"},
	} {
		scope, messages := testAskInput()
		state := taskState{scope: scope, messages: messages}
		if tc.cause == context.Canceled {
			state.evidence.registerTree(core.Evidence{Kind: "tree", Repo: scope.Repos[0].Name, SHA: scope.Repos[0].SHA, Path: ".", Text: "compose/"}, false)
		}
		model := loopModelFunc(func(context.Context, []core.Message, core.Options) (core.Message, error) {
			t.Fatal("不应发起请求")
			return core.Message{}, nil
		})
		got, err := state.runAndBuildAnswer(tc.ctx, "", model, nil)
		want := core.Answer{RunID: got.RunID, Status: "failed", StopReason: tc.reason, Claims: []core.Claim{}, Evidence: []core.Evidence{}, Unknowns: []string{}}
		if !errors.Is(err, tc.cause) || got.RunID == "" || ids[got.RunID] || !reflect.DeepEqual(got, want) {
			t.Fatalf("首次请求前应有独立运行编号，分类 %s，保留空数组", tc.reason)
		}
		ids[got.RunID] = true
	}
}

// TestDeliveryLocations
// 输入：包含特殊路径、其他版本、错仓和不合法定位的任务表。
// 输出：只生成当前版本的安全目录链接，路径中 #、% 和空格应按字面转义。
// 逻辑简述：模拟没有候选可核验的错误出口，逐项过滤，保留原编号。
func TestDeliveryLocations(t *testing.T) {
	scope, _ := testAskInput()
	repo := scope.Repos[0]
	var table taskEvidence
	for _, e := range []core.Evidence{
		{Kind: "tree", Repo: "other/repo", SHA: repo.SHA, Path: "."},
		{Kind: "tree", Repo: repo.Name, SHA: "wrong", Path: "."},
		{Kind: "code", Repo: repo.Name, SHA: repo.SHA, Path: "compose/file.go"},
		{Kind: "tree", Repo: repo.Name, SHA: repo.SHA, Path: "compose/../private"},
		{Kind: "tree", Repo: repo.Name, SHA: repo.SHA, Path: "compose/bad\nname"},
		{Kind: "tree", Repo: repo.Name, SHA: repo.SHA, Path: "compose/# a%2F", Text: "file.go", URL: "https://private.invalid"},
	} {
		table.registerTree(e, false)
	}
	got := table.locations(repo, nil)
	if len(got) != 1 || got[0].ID != "E6" || got[0].URL != "https://github.com/cloudwego/eino/tree/"+repo.SHA+"/compose/%23%20a%252F" {
		t.Fatal("禁止外部指定定位链接或返回其他来源的材料")
	}
}

// TestDeliveryThirdGenerationFails
// 输入：真实注册表和 list_tree 先后取得 E1 和 E2，第三次 Generate 同时返回合法正文与网络错误。
// 输出：保留两份证据的定位和原错误链，不能泄露原文或把未核验的回答当作部分成功。
// 逻辑简述：只替换模型和目录数据源，核对三次请求的历史长度、读取顺序、余额与错误脱敏。
func TestDeliveryThirdGenerationFails(t *testing.T) {
	scope, messages := testAskInput()
	registry := tools.NewRegistry()
	var paths []string
	tree := tools.NewListTree(scope.Repos, func(_ context.Context, _, _, path string) (core.TreeListing, error) {
		paths = append(paths, path)
		if path == "." {
			return core.TreeListing{Entries: []core.TreeEntry{{Name: "compose", Mode: fs.ModeDir}}}, nil
		}
		return core.TreeListing{Entries: []core.TreeEntry{{Name: "tool_node.go"}}}, nil
	})
	if err := registry.Register(tree); err != nil {
		t.Fatal(err)
	}
	state := taskState{scope: scope, messages: messages, modelRemaining: 6, tools: taskTools{remaining: 12, lookup: registry.Lookup}}
	cause := &net.OpError{Op: "read", Net: "tcp", Err: errors.New("private-cause")}
	var sizes []int
	model := loopModelFunc(func(_ context.Context, history []core.Message, _ core.Options) (core.Message, error) {
		sizes = append(sizes, len(history))
		switch len(sizes) {
		case 1:
			return roundAssistant("call_001"), nil
		case 2:
			call := roundAssistant("call_002")
			call.ToolCalls[0].Function.Arguments = []byte(`{"path":"compose"}`)
			return call, nil
		default:
			reply, _ := testRootAnswer(true)
			return reply, cause
		}
	})
	got, err := state.runAndBuildAnswer(t.Context(), "demo-02", model, registry.Specs())
	if original, ok := errors.AsType[*net.OpError](err); !ok || original != cause || !errors.Is(err, cause.Err) ||
		strings.Contains(err.Error(), "private") || got.RunID != "demo-02" || got.Status != "failed" || got.StopReason != "dependency_error" {
		t.Fatalf("应保留运行编号和网络错误链并隐藏错误原文，得到 %s/%s", got.Status, got.StopReason)
	}
	if len(got.Claims) != 0 || len(got.Unknowns) != 0 || len(got.Evidence) != 2 ||
		got.Evidence[0].ID != "E1" || got.Evidence[0].Path != "." || got.Evidence[1].ID != "E2" || got.Evidence[1].Path != "compose" ||
		got.Evidence[0].Text != "" || got.Evidence[1].Text != "" {
		t.Fatal("失败时只能交付已完成轮次的证据定位")
	}
	if !reflect.DeepEqual(sizes, []int{2, 4, 6}) || !reflect.DeepEqual(paths, []string{".", "compose"}) ||
		state.modelRemaining != 3 || state.tools.remaining != 10 || len(state.messages) != 5 {
		t.Fatal("失败后不重发请求，不回退预算，不丢失完整轮次")
	}
}

// TestDeliveryInterruptedRound
// 输入：首轮服务不可用，第二轮一项成功、另一项执行失败。
// 输出：第二轮暂存的 OK 与 E1 都不发布，保留原有读取状态和执行错误。
// 逻辑简述：让失败发生在成功项之后，检查任务交付、正式表和历史都只能看到第一轮。
func TestDeliveryInterruptedRound(t *testing.T) {
	scope, messages := testAskInput()
	cause := errors.New("private-tool")
	calls := 0
	state := testRoundState(12, func(context.Context) (core.ToolResult, error) {
		calls++
		switch calls {
		case 1:
			return core.ToolResult{Code: "UNAVAILABLE"}, nil
		case 2:
			return core.ToolResult{Code: "OK", Evidence: []core.Evidence{{
				Kind: "tree", Repo: scope.Repos[0].Name, SHA: scope.Repos[0].SHA, Path: ".", Text: "compose/",
			}}}, nil
		default:
			return core.ToolResult{}, cause
		}
	})
	state.scope, state.messages, state.modelRemaining = scope, messages, 6
	model := loopModelFunc(func(context.Context, []core.Message, core.Options) (core.Message, error) {
		if calls == 0 {
			return roundAssistant("a"), nil
		}
		return roundAssistant("b", "c"), nil
	})
	got, err := state.runAndBuildAnswer(t.Context(), "abort", model, []core.ToolSpec{tools.ListTreeSpec()})
	if !errors.Is(err, cause) || strings.Contains(err.Error(), "private") || got.Status != "failed" || got.StopReason != "dependency_error" ||
		len(got.Evidence) != 0 || len(state.evidence.trees) != 0 || state.readOutcome != "UNAVAILABLE" || len(state.messages) != 3 ||
		len(state.tools.ids.seenIDs) != 3 || state.tools.remaining != 9 || state.modelRemaining != 4 {
		t.Fatal("只发布完整轮次的材料和读取状态，保留已接纳的编号与实际消耗")
	}
}
