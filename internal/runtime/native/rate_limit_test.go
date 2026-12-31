package native

import (
	"context"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"math"
	"reflect"
	"testing"
	"testing/synctest"
	"time"

	"xunznux.top/repopilot/internal/core"
	"xunznux.top/repopilot/internal/tools"
)

// TestRateLimitLoop
// 输入：根目录首次读取受到限流，第二次可取得 compose/。改变等待要求、父任务时限和工具预算。
// 输出：只在预算和时间都允许时重试。模型只看到原 ID 的一条最终消息，不会收到限流调度字段。
// 逻辑简述：用真实注册表与 list_tree，模拟读取器和模型。虚拟时钟同时验证等待时长、取消与计费。
func TestRateLimitLoop(t *testing.T) {
	for _, tc := range []struct {
		name     string        // 本次限流后允许或跳过重试的原因。
		delay    time.Duration // 数据源要求的最短等待。
		deadline time.Duration // 父任务剩余时间，零表示未设置。
		budget   int           // 初始可执行工具的次数。
		cancel   bool          // 是否在退避开始后一秒取消任务。
		elapsed  time.Duration // 执行结束时虚拟时钟应经过的时间。
		calls    int           // 实际进入目录读取器的次数。
	}{
		{"按等待时间重试", 5 * time.Second, 15 * time.Second, 3, false, 5 * time.Second, 2},
		{"无等待要求仍退避", 0, time.Minute, 2, false, time.Second, 2},
		{"等待长于任务时间", 30 * time.Second, 15 * time.Second, 3, false, 0, 1},
		{"等待耗尽任务时间", 15 * time.Second, 15 * time.Second, 3, false, 0, 1},
		{"未指定截止时间也不无限等待", math.MaxInt64, 0, 3, false, 0, 1},
		{"工具无余额", 5 * time.Second, time.Minute, 1, false, 0, 1},
		{"退避时取消", 5 * time.Second, time.Minute, 3, true, time.Second, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				if tc.deadline > 0 {
					var stop context.CancelFunc
					ctx, stop = context.WithTimeout(ctx, tc.deadline)
					defer stop()
				}
				if tc.cancel {
					time.AfterFunc(time.Second, cancel)
				}
				repos := []core.Repo{{Name: "cloudwego/eino", SHA: "test-sha", Allow: []string{"compose/"}}}
				registry := tools.NewRegistry()
				calls, generations := 0, 0
				tool := tools.NewListTree(repos, func(_ context.Context, _, _, path string) (core.TreeListing, error) {
					calls++
					if path != "." || calls > tc.calls {
						t.Fatal("实参改变或额外执行了工具")
					}
					if calls == 1 {
						return core.TreeListing{}, &core.RateLimitError{RetryAfter: tc.delay, Cause: errors.New("private")}
					}
					return core.TreeListing{Entries: []core.TreeEntry{{Name: "compose", Mode: fs.ModeDir}}}, nil
				})
				if err := registry.Register(tool); err != nil {
					t.Fatal(err)
				}
				state := taskState{
					scope: core.Scope{Repos: repos}, modelRemaining: 2,
					tools: taskTools{remaining: tc.budget, lookup: registry.Lookup},
					messages: []core.Message{
						{Role: core.RoleUser, Content: "查询 Eino 根目录并列出 compose 所在路径。"},
					},
				}
				assistant := roundAssistant("call_001")
				answer := core.Message{Role: core.RoleAssistant, Content: "候选", ResponseMeta: &core.ResponseMeta{FinishReason: "stop"}}
				model := loopModelFunc(func(_ context.Context, history []core.Message, opts core.Options) (core.Message, error) {
					generations++
					if generations == 1 {
						return assistant, nil
					}
					if generations != 2 || len(history) != 4 || !reflect.DeepEqual(history[2], assistant) || opts.ToolChoice != core.ToolChoiceForbidden {
						t.Fatal("重试期间不能调用模型，收尾时应保留完整的原始请求和一条结果")
					}
					checkAskPrompt(t, history, 1, tc.budget-tc.calls, core.ToolChoiceForbidden)
					msg := history[3]
					var body map[string]any
					if msg.Role != core.RoleTool || msg.ToolCallID != "call_001" || json.Unmarshal([]byte(msg.Content), &body) != nil ||
						len(body) != 5 || body["retryable"] != false || body["truncated"] != false {
						t.Fatal("最终消息应按原 ID 回填，且只包含五个约定字段")
					}
					if tc.calls == 1 {
						if body["code"] != "UNAVAILABLE" || body["summary"] != "目录读取受到限流" ||
							!reflect.DeepEqual(body["evidence"], []any{}) || len(state.evidence.trees) != 0 {
							t.Fatal("最终限流只应提供安全摘要和空证据")
						}
					} else {
						entry, ok := state.evidence.lookup("E1")
						if body["code"] != "OK" || !ok || entry.evidence.Text != "compose/" || len(state.evidence.trees) != 1 {
							t.Fatal("重试成功只应登记一份根目录证据")
						}
					}
					return answer, nil
				})
				start := time.Now()
				got, err := state.runLoop(ctx, model, registry.Specs())
				if calls != tc.calls || time.Since(start) != tc.elapsed || state.tools.remaining != tc.budget-tc.calls ||
					len(state.tools.ids.seenIDs) != 1 || state.modelRemaining != 2-generations {
					t.Fatalf("执行 %d 次，耗时 %v，余额 %d，错误 %v", calls, time.Since(start), state.tools.remaining, err)
				}
				if tc.cancel {
					if !errors.Is(err, context.Canceled) || generations != 1 || len(state.messages) != 1 || len(state.evidence.trees) != 0 {
						t.Fatal("退避时被取消应保留原始历史，禁止第二次生成")
					}
				} else if err != nil || generations != 2 || !reflect.DeepEqual(got, answer) {
					t.Fatalf("应在两次生成内收尾，得到 %v", err)
				}
			})
		})
	}
}

// TestRateLimitTaskDeadline
// 输入：父上下文没有截止时间，两项首次尝试都要求等待 90 秒，工具额度足够重试两次。
// 输出：第一项等待后成功，第二项只剩 30 秒，不能再次等待 90 秒。两条最终消息一起交给模型。
// 逻辑简述：用虚拟时钟检查两次生成看到相同的任务截止时间，防止每次重试都获得新的 120 秒。
func TestRateLimitTaskDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		calls := 0
		state := testRoundState(4, func(context.Context) (core.ToolResult, error) {
			calls++
			if calls == 2 {
				return core.ToolResult{Code: "EMPTY"}, nil
			}
			return core.ToolResult{Code: "RATE_LIMITED", Retryable: true, RetryAfter: 90 * time.Second}, nil
		})
		state.modelRemaining = 2
		state.scope, state.messages = testAskInput()
		model := loopModelFunc(func(ctx context.Context, messages []core.Message, _ core.Options) (core.Message, error) {
			if deadline, ok := ctx.Deadline(); !ok || deadline.Sub(start) != 120*time.Second {
				t.Fatal("两次生成应共用从任务开始计算的默认截止时间")
			}
			if len(messages) == 2 {
				return roundAssistant("a", "b"), nil
			}
			checkAskPrompt(t, messages, 1, 1, core.ToolChoiceForbidden)
			var first, second toolMessageContent
			if len(messages) != 5 || messages[3].ToolCallID != "a" || messages[4].ToolCallID != "b" ||
				json.Unmarshal([]byte(messages[3].Content), &first) != nil || first.Code != "EMPTY" ||
				json.Unmarshal([]byte(messages[4].Content), &second) != nil || second.Code != "UNAVAILABLE" || second.Retryable {
				t.Fatal("两项应按原顺序分别回填空目录和限流结果")
			}
			return core.Message{Role: core.RoleAssistant, Content: "候选", ResponseMeta: &core.ResponseMeta{FinishReason: "stop"}}, nil
		})
		_, err := state.runLoop(t.Context(), model, []core.ToolSpec{tools.ListTreeSpec()})
		if err != nil || calls != 3 || time.Since(start) != 90*time.Second || state.tools.remaining != 1 {
			t.Fatalf("实际执行 %d 次，耗时 %v，错误 %v", calls, time.Since(start), err)
		}
	})
}

// TestRateLimitSharedRetry
// 输入：同一 ID 连续遇到超时或限流，或在重试时越权。另验证非法的首次限流结果。
// 输出：两类失败共用一次重试机会，越权和非法结果仍中止整轮。
// 逻辑简述：预算刻意留足，不允许错误类别变化引发第三次执行。
func TestRateLimitSharedRetry(t *testing.T) {
	limited := core.ToolResult{Code: "RATE_LIMITED", Retryable: true, RetryAfter: 3 * time.Second}
	timeout := core.ToolResult{Code: "TIMEOUT", Retryable: true}
	for _, tc := range []struct {
		name    string          // 两次尝试的失败类型或校验失败原因。
		first   core.ToolResult // 首次尝试的结果。
		second  core.ToolResult // 仅在允许重试时返回的结果。
		elapsed time.Duration   // 为零时不应发生重试。
		code    string          // 模型可见的 UNAVAILABLE 或 TIMEOUT，整轮终止时为空。
		want    error           // nil 表示可回填，否则须保留终止原因。
	}{
		{"超时后限流", timeout, limited, time.Second, "UNAVAILABLE", nil},
		{"限流后超时", limited, timeout, 3 * time.Second, "TIMEOUT", nil},
		{"连续限流", limited, limited, 3 * time.Second, "UNAVAILABLE", nil},
		{"限流后越权", limited, core.ToolResult{Code: "FORBIDDEN"}, 3 * time.Second, "", errToolForbidden},
		{"禁止重试", core.ToolResult{Code: "RATE_LIMITED"}, timeout, 0, "UNAVAILABLE", nil},
		{"夹带证据", core.ToolResult{Code: "RATE_LIMITED", Retryable: true, Evidence: []core.Evidence{{}}}, timeout, 0, "", errInvalidToolResult},
		{"负时长", core.ToolResult{Code: "RATE_LIMITED", Retryable: true, RetryAfter: -1}, timeout, 0, "", errInvalidToolResult},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				calls := 0
				state := testRoundState(5, func(context.Context) (core.ToolResult, error) {
					calls++
					if calls == 1 {
						return tc.first, nil
					}
					return tc.second, nil
				})
				start := time.Now()
				err := state.runToolRound(t.Context(), roundAssistant("a"), []core.ToolSpec{tools.ListTreeSpec()})
				wantCalls := 1
				if tc.elapsed > 0 {
					wantCalls++
				}
				if !errors.Is(err, tc.want) || calls != wantCalls || state.tools.remaining != 5-wantCalls ||
					time.Since(start) != tc.elapsed || len(state.evidence.trees) != 0 {
					t.Fatalf("执行 %d 次，耗时 %v，错误 %v", calls, time.Since(start), err)
				}
				if tc.want != nil {
					if len(state.messages) != 0 {
						t.Fatal("中止时不能回填中间结果")
					}
					return
				}
				var body toolMessageContent
				if len(state.messages) != 2 || state.messages[1].ToolCallID != "a" ||
					json.Unmarshal([]byte(state.messages[1].Content), &body) != nil || body.Code != tc.code || body.Retryable {
					t.Fatal("应回填一条不可继续重试的最终失败")
				}
			})
		})
	}
}
