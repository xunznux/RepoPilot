package native

import (
	"context"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"testing"

	"xunznux.top/repopilot/internal/core"
	"xunznux.top/repopilot/internal/tools"
)

// checkBadArgs
// 输入：模型实际收到的工具消息、期望的原调用 ID 和本轮能否再修正。
// 输出：编号、错误提示、修正标记或空证据数组不符合约定时中止用例。
// 逻辑简述：从模型收到的消息检查回填结果，避免只验证任务内部的计数。
func checkBadArgs(t *testing.T, msg core.Message, id string, retryable bool) {
	t.Helper()
	var body toolMessageContent
	if msg.Role != core.RoleTool || msg.ToolCallID != id || json.Unmarshal([]byte(msg.Content), &body) != nil ||
		body.Code != "BAD_ARGS" || body.Summary == "" || body.Retryable != retryable || body.Evidence == nil || len(body.Evidence) != 0 {
		t.Fatalf("参数错误应关联 %s，保留字段提示和空证据，retryable=%t", id, retryable)
	}
}

// TestRunLoopCorrectionLimit
// 输入：先漏传 path，后改成数字。第三次生成分别正常回答或违规提出参数正确的请求。
// 输出：两次执行均不读目录，第三次禁用工具，不能登记或执行第三个 ID。
// 逻辑简述：每次改换调用 ID、参数和助手正文，验证循环只依据工具反馈和轮次决定是否允许修正。
func TestRunLoopCorrectionLimit(t *testing.T) {
	for _, tc := range []struct {
		name string       // 收尾请求的响应场景。
		last core.Message // 无调用的候选答案，或未经允许的第三次工具调用。
		want error        // 正常收尾为 nil，违规调用为 errToolNotOffered。
	}{
		{"说明缺口", core.Message{Role: core.RoleAssistant, Content: `{"claims":[],"unknowns":["缺少根目录清单"]}`, ResponseMeta: &core.ResponseMeta{FinishReason: "stop"}}, nil},
		{"第三次参数正确仍拒绝", roundAssistant("call_003"), errToolNotOffered},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repos := []core.Repo{{Name: "cloudwego/eino", SHA: "test-sha", Allow: []string{"compose/"}}}
			registry := tools.NewRegistry()
			if err := registry.Register(tools.NewListTree(repos, func(context.Context, string, string, string) (core.TreeListing, error) {
				t.Fatal("两个错误请求和被禁用的第三个请求都不能读目录")
				return core.TreeListing{}, nil
			})); err != nil {
				t.Fatal(err)
			}
			state := taskState{
				modelRemaining: 6, scope: core.Scope{Repos: repos}, tools: taskTools{remaining: 12, lookup: registry.Lookup},
				messages: []core.Message{{Role: core.RoleUser, Content: "查询根目录并列出 compose 所在路径"}},
			}
			generations := 0
			model := loopModelFunc(func(_ context.Context, history []core.Message, opts core.Options) (core.Message, error) {
				generations++
				switch generations {
				case 1:
					first := roundAssistant("call_001")
					first.Content = ""
					first.ToolCalls[0].Function.Arguments = []byte(`{}`)
					return first, nil
				case 2:
					if opts.ToolChoice != core.ToolChoiceAuto || len(history) != 4 {
						t.Fatal("第一次参数错误后应允许修正")
					}
					checkBadArgs(t, history[3], "call_001", true)
					second := roundAssistant("call_002")
					second.Content = "这是一次全新的查询。"
					second.ToolCalls[0].Function.Arguments = []byte(`{"path":123}`)
					return second, nil
				default:
					if generations != 3 || opts.ToolChoice != core.ToolChoiceForbidden || len(history) != 6 {
						t.Fatal("修正失败后应带着完整历史禁用工具收尾")
					}
					checkBadArgs(t, history[3], "call_001", true)
					checkAskPrompt(t, history, 4, 10, core.ToolChoiceForbidden)
					checkBadArgs(t, history[5], "call_002", false)
					return tc.last, nil
				}
			})
			got, err := state.runLoop(t.Context(), model, registry.Specs())
			if !errors.Is(err, tc.want) || generations != 3 || state.modelRemaining != 3 || state.tools.remaining != 10 ||
				len(state.tools.ids.seenIDs) != 2 || len(state.evidence.trees) != 0 || len(state.messages) != 5 {
				t.Fatalf("应只生成三次、执行两次、无证据，得到 %v", err)
			}
			if (tc.want == nil && got.Content != tc.last.Content) || (tc.want != nil && got.Role != "") {
				t.Fatal("只有正常收尾才能返回候选")
			}
		})
	}
}

// TestRunLoopCorrectionBatch
// 输入：首轮两个参数错误，下轮一起修正，后续再查子目录，最后再次漏传 path。
// 输出：同轮错误共用一次修正机会，成功后仍可正常查证，新的参数错误不能重置修正额度。
// 逻辑简述：真实执行 list_tree，用读取次数和最终证据表区分参数错误、查证成功与工具禁用。
func TestRunLoopCorrectionBatch(t *testing.T) {
	repos := []core.Repo{{Name: "cloudwego/eino", SHA: "test-sha", Allow: []string{"compose/"}}}
	registry := tools.NewRegistry()
	reads := 0
	if err := registry.Register(tools.NewListTree(repos, func(_ context.Context, _, _, path string) (core.TreeListing, error) {
		reads++
		if path == "compose" {
			return core.TreeListing{Entries: []core.TreeEntry{{Name: "example.go"}}}, nil
		}
		return core.TreeListing{Entries: []core.TreeEntry{{Name: "compose", Mode: fs.ModeDir}}}, nil
	})); err != nil {
		t.Fatal(err)
	}
	state := taskState{scope: core.Scope{Repos: repos}, modelRemaining: 6, tools: taskTools{remaining: 12, lookup: registry.Lookup}}
	state.messages = []core.Message{{Role: core.RoleUser, Content: "查询根目录和 compose 目录"}}
	generations := 0
	model := loopModelFunc(func(_ context.Context, history []core.Message, opts core.Options) (core.Message, error) {
		generations++
		if generations <= 4 && opts.ToolChoice != core.ToolChoiceAuto {
			t.Fatal("应允许修正，且修正成功后还可继续查证")
		}
		switch generations {
		case 1:
			first := roundAssistant("a", "b")
			first.ToolCalls[0].Function.Arguments = []byte(`{}`)
			first.ToolCalls[1].Function.Arguments = []byte(`{"path":123}`)
			return first, nil
		case 2:
			if len(history) != 5 || state.tools.remaining != 10 {
				t.Fatal("同轮两项错误应扣两次工具额度并保留两条结果")
			}
			checkBadArgs(t, history[3], "a", true)
			checkBadArgs(t, history[4], "b", true)
			return roundAssistant("c", "d"), nil
		case 3:
			next := roundAssistant("e")
			next.ToolCalls[0].Function.Arguments = []byte(`{"path":"compose"}`)
			return next, nil
		case 4:
			next := roundAssistant("f")
			next.ToolCalls[0].Function.Arguments = []byte(`{}`)
			return next, nil
		default:
			if generations != 5 || opts.ToolChoice != core.ToolChoiceForbidden || len(history) != 12 {
				t.Fatal("同一个任务不能在成功后重新获得修正机会")
			}
			checkBadArgs(t, history[11], "f", false)
			return core.Message{Role: core.RoleAssistant, Content: "候选", ResponseMeta: &core.ResponseMeta{FinishReason: "stop"}}, nil
		}
	})
	_, err := state.runLoop(t.Context(), model, registry.Specs())
	if err != nil || reads != 3 || generations != 5 || state.modelRemaining != 1 || state.tools.remaining != 6 ||
		len(state.tools.ids.seenIDs) != 6 || len(state.evidence.trees) != 2 {
		t.Fatalf("应执行六次、读取三次并保留两份证据，得到 %v", err)
	}
}

// TestCorrectionBudget
// 输入：同轮两项参数错误，分别改变生成余额和工具余额。
// 输出：只有整轮结束后仍有工具额度且能再生成两次，才向模型提供修正机会。
// 逻辑简述：检查第一项没有因第二项尚未扣费就过早承诺可重试，模型直接作答时不消耗修正机会。
func TestCorrectionBudget(t *testing.T) {
	for _, tc := range []struct {
		name   string // 剩余额度的边界。
		models int    // 首次 Generate 前的模型余额。
		tools  int    // 本轮两次 Execute 前的工具余额。
		allow  bool   // 两项 BAD_ARGS 能否在同一个后续轮次中修正。
	}{
		{"只够再生成答案", 2, 12, false},
		{"本轮恰好用完工具", 6, 2, false},
		{"还有一次工具和两次模型请求", 3, 3, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := testRoundState(tc.tools, func(context.Context) (core.ToolResult, error) {
				return core.ToolResult{Code: "BAD_ARGS", Summary: "需要 path", Retryable: true}, nil
			})
			state.modelRemaining = tc.models
			state.scope, state.messages = testAskInput()
			calls := 0
			model := loopModelFunc(func(_ context.Context, history []core.Message, opts core.Options) (core.Message, error) {
				calls++
				if calls == 1 {
					return roundAssistant("a", "b"), nil
				}
				if calls != 2 || len(history) != 5 || (opts.ToolChoice == core.ToolChoiceAuto) != tc.allow {
					t.Fatal("修正提示与后续模型请求的策略应一致")
				}
				checkBadArgs(t, history[3], "a", tc.allow)
				checkBadArgs(t, history[4], "b", tc.allow)
				return core.Message{Role: core.RoleAssistant, Content: "缺少目录证据", ResponseMeta: &core.ResponseMeta{FinishReason: "stop"}}, nil
			})
			_, err := state.runLoop(t.Context(), model, []core.ToolSpec{tools.ListTreeSpec()})
			if err != nil || calls != 2 || state.tools.remaining != tc.tools-2 || state.modelRemaining != tc.models-2 {
				t.Fatalf("直接回答时只应生成两次、执行两次，得到 %v", err)
			}
			if tc.allow && state.correction != correctionPending {
				t.Fatal("没有执行新的工具，不应消耗修正机会")
			}
		})
	}
}

// TestCorrectionAbort
// 输入：分别从未用和待修正开始，第一项返回参数错误，第二项越权。
// 输出：整轮中止不发布字段提示。若本轮已经开始修正，则不退还用过的机会。
// 逻辑简述：先用缺号验证预检失败不消耗机会，再检查工具入口和中止后的状态。
func TestCorrectionAbort(t *testing.T) {
	for _, tc := range []struct {
		name   string        // 首次失败与修正中途失败。
		before argCorrection // correctionAvailable 未用，correctionPending 等待修正。
		after  argCorrection // correctionAvailable 未发布提示，correctionUsed 修正已用。
	}{
		{"未回填的参数错误不触发修正", correctionAvailable, correctionAvailable},
		{"已经启动的修正不退还", correctionPending, correctionUsed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			specs := []core.ToolSpec{tools.ListTreeSpec()}
			calls := 0
			var state taskState
			state = testRoundState(5, func(context.Context) (core.ToolResult, error) {
				calls++
				if state.correction != tc.after {
					t.Fatal("修正机会应在首项启动时扣减，同轮下一项不重复扣减")
				}
				if calls == 1 {
					return core.ToolResult{Code: "BAD_ARGS", Summary: "需要 path", Retryable: true}, nil
				}
				return core.ToolResult{Code: "FORBIDDEN"}, nil
			})
			state.modelRemaining, state.correction = 4, tc.before
			if err := state.runToolRound(t.Context(), roundAssistant(""), specs); !errors.Is(err, errMissingToolCallID) ||
				calls != 0 || state.correction != tc.before {
				t.Fatal("预检失败不能消耗修正机会")
			}
			err := state.runToolRound(t.Context(), roundAssistant("a", "b"), specs)
			if !errors.Is(err, errToolForbidden) || calls != 2 || state.tools.remaining != 3 ||
				state.correction != tc.after || len(state.messages) != 0 {
				t.Fatal("越权中止不能发布本轮提示或退回已启动的调用")
			}
		})
	}
}
