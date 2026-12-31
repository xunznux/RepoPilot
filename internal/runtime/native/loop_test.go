package native

import (
	"context"
	"encoding/json/v2"
	"errors"
	"reflect"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"xunznux.top/repopilot/internal/core"
	"xunznux.top/repopilot/internal/tools"
)

type loopModelFunc func(context.Context, []core.Message, core.Options) (core.Message, error)

// Generate
// 输入：任务上下文、循环提交的历史和本次模型选项。
// 输出：测试控制的助手消息或错误。
// 逻辑简述：沿用适配层的选项解析，便于在模型入口观察剩余额度和实际工具策略。
func (f loopModelFunc) Generate(ctx context.Context, messages []core.Message, opts ...core.Option) (core.Message, error) {
	options, err := core.ResolveOptions(opts...)
	if err != nil {
		return core.Message{}, err
	}
	return f(ctx, messages, options)
}

// TestRunLoopHistory
// 输入：每轮要返回的调用 ID、两项初始预算和末次预期工具策略。
// 输出：模型逐次收到完整历史，结束时原样返回候选答案，两个计数器独立扣减。
// 逻辑简述：一轮可含多个同参请求。每次生成时检查上一轮的原始请求、结果顺序和证据编号。
func TestRunLoopHistory(t *testing.T) {
	specs := []core.ToolSpec{tools.ListTreeSpec()}
	for _, tc := range []struct {
		name    string          // 本组验证的预算与消息场景。
		models  int             // 初始模型请求额度。
		tools   int             // 初始工具调用额度。
		batches [][]string      // 每个子切片是一条助手消息内的调用 ID。耗尽脚本后返回候选答案。
		last    core.ToolChoice // Auto 允许模型自行作答，Forbidden 要求仅用已有历史收尾。
	}{
		{"无调用直接返回候选", 6, 12, nil, core.ToolChoiceAuto},
		{"一轮后正常回答", 6, 12, [][]string{{"call_001"}}, core.ToolChoiceAuto},
		{"同轮两个编号且恰好用完工具", 6, 2, [][]string{{"call_001", "call_002"}}, core.ToolChoiceForbidden},
		{"第五次后仍有工具额度", 6, 12, [][]string{{"a"}, {"b"}, {"c"}, {"d"}, {"e"}}, core.ToolChoiceForbidden},
		{"只剩最后一次模型请求", 1, 8, nil, core.ToolChoiceForbidden},
		{"工具已用完仍有生成机会", 3, 0, nil, core.ToolChoiceForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls, generations := 0, 0
			scope, history := testAskInput()
			state := testRoundState(tc.tools, func(context.Context) (core.ToolResult, error) {
				calls++
				return core.ToolResult{Code: "OK", Evidence: []core.Evidence{{
					Kind: "tree", Repo: "cloudwego/eino", SHA: scope.Repos[0].SHA, Path: ".", Text: "compose/",
				}}}, nil
			})
			state.modelRemaining = tc.models
			state.scope, state.messages = scope, history
			prefix := slices.Clone(state.messages)
			answer := core.Message{Role: core.RoleAssistant, Content: "候选回答", ResponseMeta: &core.ResponseMeta{FinishReason: "stop"}}
			model := loopModelFunc(func(_ context.Context, history []core.Message, opts core.Options) (core.Message, error) {
				i := generations
				generations++
				if i > len(tc.batches) || state.modelRemaining != tc.models-generations {
					t.Fatal("应在进入 Generate 前扣一次模型额度，不能在回答后继续请求")
				}
				choice := core.ToolChoiceAuto
				if i == len(tc.batches) {
					choice = tc.last
				}
				if opts.ToolChoice != choice || !reflect.DeepEqual(opts.Tools, specs) || len(opts.AllowedToolNames) != 0 {
					t.Fatalf("第 %d 次的声明或工具策略错误，期望 %s", generations, choice)
				}
				// 只有本次请求的 system 会随预算变化，之后的用户问题和完整轮次必须原样保留。
				checkAskPrompt(t, history, tc.models-i, tc.tools-calls, choice)
				history = history[1:]
				if len(history) < len(prefix) || !reflect.DeepEqual(history[:len(prefix)], prefix) {
					t.Fatal("原有历史丢失或被改写")
				}
				added := history[len(prefix):]
				if i == 0 && len(added) != 0 {
					t.Fatal("首轮只能携带初始历史")
				}
				if i > 0 {
					ids := tc.batches[i-1]
					if len(added) != 1+len(ids) || !reflect.DeepEqual(added[0], roundAssistant(ids...)) {
						t.Fatal("缺少原始助手消息或工具结果数量错误")
					}
					for j, id := range ids {
						msg := added[j+1]
						var body toolMessageContent
						if msg.Role != core.RoleTool || msg.ToolCallID != id || json.Unmarshal([]byte(msg.Content), &body) != nil ||
							body.Code != "OK" || len(body.Evidence) != 1 || body.Evidence[0].ID != "E1" || body.Evidence[0].Text != "compose/" {
							t.Fatal("同名同参的请求也必须各有一条对应的目录结果")
						}
					}
				}
				prefix = slices.Clone(history)
				if i == len(tc.batches) {
					return answer, nil
				}
				return roundAssistant(tc.batches[i]...), nil
			})
			got, err := state.runLoop(t.Context(), model, specs)
			if err != nil || !reflect.DeepEqual(got, answer) || !reflect.DeepEqual(state.messages, prefix) {
				t.Fatalf("应返回独立的候选消息并保留完整请求历史，得到错误 %v", err)
			}
			wantCalls := 0
			for _, ids := range tc.batches {
				wantCalls += len(ids)
			}
			if calls != wantCalls || len(state.tools.ids.seenIDs) != wantCalls || state.tools.remaining != tc.tools-wantCalls ||
				generations != len(tc.batches)+1 || state.modelRemaining != tc.models-generations {
				t.Fatalf("模型调用 %d 次，工具调用 %d 次，预算或 ID 数量不符", generations, calls)
			}
		})
	}
}

// TestRunLoopRejected
// 输入：额度不足、生成失败、无效回复及违反工具策略的回复。
// 输出：返回对应错误和空消息，不得启动工具或改写历史。
// 逻辑简述：区分未进入 Generate 和已进入后失败，检查最后一次调用的错误不会被零余额覆盖。
func TestRunLoopRejected(t *testing.T) {
	failure := errors.New("模型服务不可用")
	truncated := roundAssistant("call_001")
	truncated.ResponseMeta.FinishReason = "length"
	request := roundAssistant("call_001")
	unknown := roundAssistant("call_001")
	unknown.ToolCalls[0].Function.Name = "unknown_tool"
	for _, tc := range []struct {
		name   string       // 当前停止条件。
		models int          // 初始模型额度。
		tools  int          // 初始工具额度。
		reply  core.Message // 生成结果，伴随错误返回时也不得执行。
		err    error        // 模型返回的原始错误，nil 表示请求成功。
		want   error        // 预期保留的错误类别。
	}{
		{"没有模型额度", 0, 8, request, nil, errModelBudgetExhausted},
		{"末次生成失败", 1, 8, request, failure, failure},
		{"末次生成超时", 1, 8, request, context.DeadlineExceeded, context.DeadlineExceeded},
		{"末次仍请求工具", 1, 8, request, nil, errToolNotOffered},
		{"工具耗尽仍请求调用", 2, 0, request, nil, errToolNotOffered},
		{"同轮两次超过工具余额", 2, 1, roundAssistant("a", "b"), nil, errToolBudgetExhausted},
		{"同轮第二项缺号", 2, 8, roundAssistant("a", ""), nil, errMissingToolCallID},
		{"同轮两项重号", 2, 8, roundAssistant("a", "a"), nil, errDuplicateToolCallID},
		{"请求未声明工具", 2, 8, unknown, nil, errToolNotOffered},
		{"截断且带调用", 2, 8, truncated, nil, errInvalidReply},
		{"仅有截断正文", 2, 8, core.Message{Role: core.RoleAssistant, Content: "未完", ResponseMeta: &core.ResponseMeta{FinishReason: "length"}}, nil, errReplyTruncated},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := taskState{modelRemaining: tc.models, tools: taskTools{remaining: tc.tools, lookup: func(string) (core.Tool, error) {
				t.Fatal("本轮应在查表前被拒绝")
				return nil, nil
			}}}
			state.scope, state.messages = testAskInput()
			before := slices.Clone(state.messages)
			generations := 0
			model := loopModelFunc(func(context.Context, []core.Message, core.Options) (core.Message, error) {
				generations++
				return tc.reply, tc.err
			})
			got, err := state.runLoop(t.Context(), model, []core.ToolSpec{tools.ListTreeSpec()})
			if !errors.Is(err, tc.want) || !reflect.DeepEqual(got, core.Message{}) || generations != min(1, tc.models) ||
				state.modelRemaining != tc.models-generations || state.tools.remaining != tc.tools || len(state.tools.ids.seenIDs) != 0 ||
				!reflect.DeepEqual(state.messages, before) || len(state.evidence.trees) != 0 {
				t.Fatalf("实际请求 %d 次，错误 %v，期望 %v 且工具状态不变", generations, err, tc.want)
			}
		})
	}
}

// TestRunLoopMissingModel
// 输入：模型未装配，任务仍有一次请求机会。
// 输出：本地装配错误，初始余额不变。
// 逻辑简述：在真实调用前发现缺少依赖，避免空接口调用和错误扣减。
func TestRunLoopMissingModel(t *testing.T) {
	state := taskState{modelRemaining: 1}
	if _, err := state.runLoop(t.Context(), nil, nil); !errors.Is(err, errMissingModel) || state.modelRemaining != 1 {
		t.Fatal("未装配模型时应在扣减前停止")
	}
}

// TestRunLoopStopsAfterRound
// 输入：首轮成功取得 E1，第二轮复用 ID 或请求越权。
// 输出：仅发两次模型请求，保留第一轮历史，第二轮按实际启动次数扣工具额度。
// 逻辑简述：校验同一循环内的跨轮查重与中途停止，不能在出错后继续请求模型。
func TestRunLoopStopsAfterRound(t *testing.T) {
	for _, tc := range []struct {
		id       string // 第二轮新请求使用的原始 ID。
		want     error  // 重号在预检拒绝，新号在执行时触发权限拒绝。
		executed int    // 两轮合计应启动的工具次数。
	}{
		{"call_001", errReusedToolCallID, 1},
		{"call_002", errToolForbidden, 2},
	} {
		t.Run(tc.id, func(t *testing.T) {
			calls, generations := 0, 0
			scope, history := testAskInput()
			state := testRoundState(12, func(context.Context) (core.ToolResult, error) {
				calls++
				if calls == 1 {
					return core.ToolResult{Code: "OK", Evidence: []core.Evidence{{
						Kind: "tree", Repo: "cloudwego/eino", SHA: scope.Repos[0].SHA, Path: ".", Text: "compose/",
					}}}, nil
				}
				return core.ToolResult{Code: "FORBIDDEN"}, nil
			})
			state.modelRemaining = 6
			state.scope, state.messages = scope, history
			model := loopModelFunc(func(context.Context, []core.Message, core.Options) (core.Message, error) {
				generations++
				if generations == 1 {
					return roundAssistant("call_001"), nil
				}
				return roundAssistant(tc.id), nil
			})
			_, err := state.runLoop(t.Context(), model, []core.ToolSpec{tools.ListTreeSpec()})
			if !errors.Is(err, tc.want) || generations != 2 || state.modelRemaining != 4 || calls != tc.executed ||
				state.tools.remaining != 12-calls || len(state.messages) != 3 || len(state.evidence.trees) != 1 {
				t.Fatalf("第二轮失败应保留首轮历史及实际消耗，得到 %v", err)
			}
		})
	}
}

// TestRunLoopContext
// 输入：进入前取消，或等待最后一次生成时到达任务截止时间。
// 输出：未发起不扣减，已发起扣一次，迟到的候选答案不得交付。
// 逻辑简述：用虚拟时钟模拟模型在父任务截止后仍返回成功，验证返回后的取消检查。
func TestRunLoopContext(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		state := taskState{modelRemaining: 1}
		state.scope, state.messages = testAskInput()
		model := loopModelFunc(func(callCtx context.Context, _ []core.Message, _ core.Options) (core.Message, error) {
			if callCtx != ctx {
				t.Fatal("应传入本次任务上下文")
			}
			<-callCtx.Done()
			return core.Message{Role: core.RoleAssistant, Content: "迟到", ResponseMeta: &core.ResponseMeta{FinishReason: "stop"}}, nil
		})
		stopped, stop := context.WithCancel(ctx)
		stop()
		if _, err := state.runLoop(stopped, model, nil); !errors.Is(err, context.Canceled) || state.modelRemaining != 1 {
			t.Fatal("请求前取消应保留额度")
		}
		if got, err := state.runLoop(ctx, model, nil); !errors.Is(err, context.DeadlineExceeded) || got.Content != "" || state.modelRemaining != 0 {
			t.Fatal("任务截止后不能接受迟到的回答")
		}
	})
}
