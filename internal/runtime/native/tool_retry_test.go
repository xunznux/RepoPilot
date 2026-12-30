package native

import (
	"context"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"reflect"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"xunznux.top/repopilot/internal/core"
	"xunznux.top/repopilot/internal/tools"
)

// TestToolRetryBudget
// 输入：两项 list_tree 依次查根目录和 compose。根目录首次读取超时，改变总额度和第二次读取的结果。
// 输出：同轮未执行项保留首次机会，每个 ID 只出现一条最终结果，按实际执行次数扣费。
// 逻辑简述：执行 D02 工具，用虚拟时钟和读目录顺序同时检查退避、调用参数、证据和剩余额度。
func TestToolRetryBudget(t *testing.T) {
	for _, tc := range []struct {
		name          string   // 额度与超时组合。
		budget        int      // 本轮开始时的工具剩余额度。
		alwaysTimeout bool     // 为真时，根目录的第二次尝试也超时。
		wantReads     []string // 实际读取目录的顺序，重复路径对应同一请求的内部重试。
		firstCode     string   // 根目录最终返回 OK 或 TIMEOUT。
	}{
		{"两次额度留给两项首试", 2, false, []string{".", "compose"}, "TIMEOUT"},
		{"富余一次允许重试", 3, false, []string{".", ".", "compose"}, "OK"},
		{"额度充足也只重试一次", 6, true, []string{".", ".", "compose"}, "TIMEOUT"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				repos := []core.Repo{{Name: "cloudwego/eino", SHA: "test-sha", Allow: []string{"compose/"}}}
				state := taskState{scope: core.Scope{Repos: repos}, modelRemaining: 3}
				var reads []string
				registry := tools.NewRegistry()
				tool := tools.NewListTree(repos, func(ctx context.Context, repo, sha, path string) (core.TreeListing, error) {
					reads = append(reads, path)
					if repo != repos[0].Name || sha != repos[0].SHA || ctx.Err() != nil ||
						state.tools.remaining != tc.budget-len(reads) || len(state.messages) != 0 || len(state.evidence.trees) != 0 {
						t.Fatal("执行前应先扣费，沿用原授权，整轮完成前不发布结果")
					}
					if path == "." {
						if len(reads) == 1 || tc.alwaysTimeout {
							return core.TreeListing{}, context.DeadlineExceeded
						}
						return core.TreeListing{Entries: []core.TreeEntry{{Name: "compose", Mode: fs.ModeDir}}}, nil
					}
					return core.TreeListing{Entries: []core.TreeEntry{{Name: "example.go"}}}, nil
				})
				if err := registry.Register(tool); err != nil {
					t.Fatal(err)
				}
				state.tools = taskTools{remaining: tc.budget, lookup: registry.Lookup}
				assistant := roundAssistant("call_001", "call_002")
				assistant.ToolCalls[1].Function.Arguments = []byte(`{"path":"compose"}`)
				start := time.Now()
				err := state.runToolRound(t.Context(), assistant, registry.Specs())
				if err != nil || !slices.Equal(reads, tc.wantReads) || state.tools.remaining != tc.budget-len(reads) ||
					time.Since(start) != time.Duration(len(reads)-2)*time.Second || state.modelRemaining != 3 {
					t.Fatalf("读取 %v，剩余 %d，经过 %v，错误 %v", reads, state.tools.remaining, time.Since(start), err)
				}
				if len(state.tools.ids.seenIDs) != 2 || len(state.messages) != 3 || !reflect.DeepEqual(state.messages[0], assistant) {
					t.Fatal("重试不能新增调用 ID、改写助手请求或多回填一条消息")
				}
				wantID := "E1"
				for i, code := range []string{tc.firstCode, "OK"} {
					msg := state.messages[i+1]
					var body toolMessageContent
					if msg.Role != core.RoleTool || msg.ToolCallID != assistant.ToolCalls[i].ID ||
						json.Unmarshal([]byte(msg.Content), &body) != nil || body.Code != code || body.Retryable {
						t.Fatalf("第 %d 项应只回填最终状态 %s，并关闭该次调用的内部重试", i, code)
					}
					if code == "TIMEOUT" {
						if len(body.Evidence) != 0 {
							t.Fatal("超时不能产生证据")
						}
						continue
					}
					entry, ok := state.evidence.lookup(wantID)
					if !ok || len(body.Evidence) != 1 || body.Evidence[0].ID != wantID ||
						entry.evidence.Path != []string{".", "compose"}[i] || body.Evidence[0].Path != entry.evidence.Path {
						t.Fatal("超时不得占用编号，重试成功只能登记一次对应路径的证据")
					}
					wantID = "E2"
				}
			})
		})
	}
}

// TestToolRetryContext
// 输入：首次超时后，在退避期间取消、父任务剩余时间不足，或第二次执行时父任务截止。
// 输出：不启动无时间等待的重试，取消不扣未启动的额度，已启动的重试即使中止也计费。
// 逻辑简述：用虚拟时钟隔离等待时间与实际执行时间。终止后不能发布首项失败的临时结果。
func TestToolRetryContext(t *testing.T) {
	for _, tc := range []struct {
		name             string        // 父任务的停止条件。
		limit            time.Duration // 父任务的剩余时限。
		cancelDuringWait bool          // 是否在退避期间主动取消。
		want             error         // nil 表示跳过重试并正常回填 TIMEOUT，其余保留任务错误。
		elapsed          time.Duration // 预期虚拟耗时。
		calls            int           // 实际进入 Execute 的次数。
	}{
		{"不足一次退避", 500 * time.Millisecond, false, nil, 0, 1},
		{"刚好只够等待", time.Second, false, nil, 0, 1},
		{"退避期间取消", time.Minute, true, context.Canceled, 200 * time.Millisecond, 1},
		{"重试期间任务截止", 2 * time.Second, false, context.DeadlineExceeded, 2 * time.Second, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), tc.limit)
				defer cancel()
				if tc.cancelDuringWait {
					time.AfterFunc(200*time.Millisecond, cancel)
				}
				calls := 0
				state := testRoundState(3, func(callCtx context.Context) (core.ToolResult, error) {
					calls++
					if calls == 1 {
						return core.ToolResult{}, context.DeadlineExceeded
					}
					<-callCtx.Done()
					return core.ToolResult{Code: "EMPTY"}, nil
				})
				start := time.Now()
				err := state.runToolRound(ctx, roundAssistant("a"), []core.ToolSpec{tools.ListTreeSpec()})
				if !errors.Is(err, tc.want) || calls != tc.calls || state.tools.remaining != 3-calls ||
					time.Since(start) != tc.elapsed || len(state.tools.ids.seenIDs) != 1 {
					t.Fatalf("执行 %d 次，经过 %v，得到 %v", calls, time.Since(start), err)
				}
				if tc.want != nil {
					if len(state.messages) != 0 || len(state.evidence.trees) != 0 {
						t.Fatal("任务停止时不能发布半轮")
					}
					return
				}
				var body toolMessageContent
				if len(state.messages) != 2 || json.Unmarshal([]byte(state.messages[1].Content), &body) != nil ||
					body.Code != "TIMEOUT" || body.Retryable {
					t.Fatal("退避时间不足应直接回填最终超时")
				}
			})
		})
	}
}

// TestToolRetryAttemptDeadline
// 输入：待修正的一批工具有两个调用。每项首次执行都等到单项截止，第二次执行立即返回空目录。
// 输出：两个原 ID 各回填一次 EMPTY，四次执行共用一轮修正机会，两次重试各有新的十秒上限。
// 逻辑简述：虚拟时钟走过两次单项超时和两次退避，检查迟到的结果不会进入证据表。
func TestToolRetryAttemptDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		calls := 0
		state := testRoundState(4, func(ctx context.Context) (core.ToolResult, error) {
			calls++
			if deadline, ok := ctx.Deadline(); !ok || time.Until(deadline) != 10*time.Second || ctx.Err() != nil {
				t.Fatal("每次尝试都需要独立且有效的十秒子上下文")
			}
			if calls%2 == 1 {
				<-ctx.Done()
				return core.ToolResult{Code: "OK", Evidence: []core.Evidence{{
					Kind: "tree", Repo: "cloudwego/eino", SHA: "test-sha", Path: ".", Text: "compose/",
				}}}, nil
			}
			return core.ToolResult{Code: "EMPTY"}, nil
		})
		state.correction = correctionPending
		start := time.Now()
		err := state.runToolRound(t.Context(), roundAssistant("a", "b"), []core.ToolSpec{tools.ListTreeSpec()})
		if err != nil || calls != 4 || state.tools.remaining != 0 || time.Since(start) != 22*time.Second ||
			len(state.messages) != 3 || len(state.evidence.trees) != 0 || state.correction != correctionUsed {
			t.Fatalf("执行 %d 次，经过 %v，修正状态 %d，错误 %v", calls, time.Since(start), state.correction, err)
		}
		for i, id := range []string{"a", "b"} {
			msg := state.messages[i+1]
			var body toolMessageContent
			if msg.ToolCallID != id || json.Unmarshal([]byte(msg.Content), &body) != nil || body.Code != "EMPTY" || len(body.Evidence) != 0 {
				t.Fatal("每项只应保留独立重试的结果")
			}
		}
	})
}

// TestToolRetryCorrection
// 输入：同批一项参数错误，另一项首次超时、重试后成功。交换两项顺序并改变初始工具余额。
// 输出：本轮实际消耗三次。还有工具额度时允许修正，用尽时关闭修正。
// 逻辑简述：对照参数错误消息的 retryable 与任务修正状态，防止早到的提示高估剩余额度。
func TestToolRetryCorrection(t *testing.T) {
	for _, tc := range []struct {
		name     string        // 两项的执行顺序和重试后的余额。
		budget   int           // 初始工具额度。
		badFirst bool          // 为真时，参数错误先于另一项的超时。
		want     argCorrection // correctionClosed 仅可回答，correctionPending 可以再修正一轮。
	}{
		{"先参数错误再超时且用尽", 3, true, correctionClosed},
		{"先超时再参数错误且用尽", 3, false, correctionClosed},
		{"先参数错误再超时仍有余额", 4, true, correctionPending},
		{"先超时再参数错误仍有余额", 4, false, correctionPending},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				bad := core.ToolResult{Code: "BAD_ARGS", Summary: "缺少 path", Retryable: true}
				results := []core.ToolResult{{Code: "TIMEOUT", Retryable: true}, {Code: "EMPTY"}, bad}
				badIndex := 1
				if tc.badFirst {
					results = []core.ToolResult{bad, results[0], results[1]}
					badIndex = 0
				}
				calls := 0
				state := testRoundState(tc.budget, func(context.Context) (core.ToolResult, error) {
					calls++
					return results[calls-1], nil
				})
				state.modelRemaining = 2
				assistant := roundAssistant("a", "b")
				err := state.runToolRound(t.Context(), assistant, []core.ToolSpec{tools.ListTreeSpec()})
				if err != nil || calls != 3 || state.tools.remaining != tc.budget-3 || len(state.messages) != 3 || state.correction != tc.want {
					t.Fatalf("实际执行 %d 次，修正状态 %d，错误 %v", calls, state.correction, err)
				}
				checkBadArgs(t, state.messages[badIndex+1], assistant.ToolCalls[badIndex].ID, tc.want == correctionPending)
				var body toolMessageContent
				msg := state.messages[2-badIndex]
				if msg.ToolCallID != assistant.ToolCalls[1-badIndex].ID || json.Unmarshal([]byte(msg.Content), &body) != nil || body.Code != "EMPTY" {
					t.Fatal("调整参数提示不能覆盖另一项的最终消息")
				}
			})
		})
	}
}

// TestToolRetryClassification
// 输入：明确不可重试的超时、一般不可用或不符合消息约定的超时。
// 输出：即使有富余额度也不重新执行。无效结果必须立即拒绝。
// 逻辑简述：分别核对状态码、重试标志及消息内容，避免一次成功重试掩盖错误。
func TestToolRetryClassification(t *testing.T) {
	for _, tc := range []struct {
		name   string          // 首次结果不应触发重试的原因。
		result core.ToolResult // TIMEOUT 还需允许重试，UNAVAILABLE 不能推断为限流。
		want   error           // nil 表示可以回填，errInvalidToolResult 表示消息无效。
	}{
		{"工具明确禁止重试", core.ToolResult{Code: "TIMEOUT"}, nil},
		{"不可用不等于超时", core.ToolResult{Code: "UNAVAILABLE", Retryable: true}, nil},
		{"超时夹带证据", core.ToolResult{Code: "TIMEOUT", Retryable: true, Evidence: []core.Evidence{{}}}, errInvalidToolResult},
		{"超时摘要无法编码", core.ToolResult{Code: "TIMEOUT", Retryable: true, Summary: "\xff"}, errInvalidToolResult},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				calls := 0
				state := testRoundState(3, func(context.Context) (core.ToolResult, error) {
					calls++
					return tc.result, nil
				})
				start := time.Now()
				err := state.runToolRound(t.Context(), roundAssistant("a"), []core.ToolSpec{tools.ListTreeSpec()})
				if !errors.Is(err, tc.want) || calls != 1 || state.tools.remaining != 2 || time.Since(start) != 0 || len(state.evidence.trees) != 0 {
					t.Fatalf("执行 %d 次，经过 %v，错误 %v", calls, time.Since(start), err)
				}
				if tc.want != nil {
					if len(state.messages) != 0 {
						t.Fatal("不应交付无效结果")
					}
					return
				}
				var body toolMessageContent
				if len(state.messages) != 2 || json.Unmarshal([]byte(state.messages[1].Content), &body) != nil || body.Code != tc.result.Code {
					t.Fatal("应回填原始失败类别")
				}
			})
		})
	}
}

// TestToolRetryForbidden
// 输入：第一项已取得证据，第二项超时后重试时被拒绝，第三项尚未执行。
// 输出：保留三个已接纳的 ID 与三次消耗，丢弃本轮全部消息与证据。
// 逻辑简述：越权优先于超时。即使第三项仍有额度，也不得继续。
func TestToolRetryForbidden(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		calls := 0
		state := testRoundState(4, func(context.Context) (core.ToolResult, error) {
			calls++
			switch calls {
			case 1:
				return core.ToolResult{Code: "OK", Evidence: []core.Evidence{{
					Kind: "tree", Repo: "cloudwego/eino", SHA: "test-sha", Path: ".", Text: "compose/",
				}}}, nil
			case 2:
				return core.ToolResult{}, context.DeadlineExceeded
			default:
				return core.ToolResult{Code: "FORBIDDEN"}, nil
			}
		})
		start := time.Now()
		err := state.runToolRound(t.Context(), roundAssistant("a", "b", "c"), []core.ToolSpec{tools.ListTreeSpec()})
		if !errors.Is(err, errToolForbidden) || time.Since(start) != time.Second || calls != 3 || state.tools.remaining != 1 ||
			len(state.tools.ids.seenIDs) != 3 || len(state.messages) != 0 || len(state.evidence.trees) != 0 {
			t.Fatalf("执行 %d 次，剩余 %d，错误 %v", calls, state.tools.remaining, err)
		}
	})
}
