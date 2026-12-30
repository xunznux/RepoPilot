package native

import (
	"context"
	stdjson "encoding/json"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"xunznux.top/repopilot/internal/core"
	"xunznux.top/repopilot/internal/tools"
)

// TestRunToolRoundListTree
// 输入：五次工具额度，首项查询 Eino 根目录，第二项分别缺少 path、越权或重复查根目录。
// 输出：两项都计数。可回填时增加完整三条消息和 E1，越权时不发布本轮消息和证据。
// 逻辑简述：走实际注册表和目录工具，注入本地读目录函数，分别断言调用额度和读取次数。
func TestRunToolRoundListTree(t *testing.T) {
	repo := core.Repo{
		Name: "cloudwego/eino", SHA: "2a53e467b071335fc9010f829f7a9aae76743668",
		Allow: []string{"compose/"},
	}
	for _, tc := range []struct {
		name  string // 第二次调用的输入场景。
		args  string // 第二项原始 JSON 实参，用于核对助手消息是否原样保留。
		code  string // OK 表示成功，BAD_ARGS 表示可修正，FORBIDDEN 表示越权终止。
		reads int    // 两次 Execute 合计应进入读取器的次数。
	}{
		{"缺少路径", `{}`, "BAD_ARGS", 1},
		{"超出本次范围", `{"path":"schema"}`, "FORBIDDEN", 1},
		{"同名同参", `{"path":"."}`, "OK", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := taskState{
				scope: core.Scope{Repos: []core.Repo{repo}},
				messages: []core.Message{
					{Role: core.RoleSystem, Content: "只查询授权目录"},
					{Role: core.RoleUser, Content: "查询 Eino 根目录并列出 compose 所在路径。"},
				},
			}
			before := append([]core.Message(nil), state.messages...)
			registry := tools.NewRegistry()
			reads := 0
			tool := tools.NewListTree(state.scope.Repos, func(_ context.Context, name, sha, dir string) (core.TreeListing, error) {
				reads++
				if name != repo.Name || sha != repo.SHA || dir != "." {
					t.Fatal("只应读取已授权的根目录")
				}
				if state.tools.remaining != 5-reads || len(state.messages) != 2 || len(state.evidence.trees) != 0 {
					t.Fatal("调用前应已扣减额度，整轮完成前不能发布部分消息或证据")
				}
				return core.TreeListing{Entries: []core.TreeEntry{
					{Name: "compose", Mode: fs.ModeDir}, {Name: "schema", Mode: fs.ModeDir},
				}}, nil
			})
			if err := registry.Register(tool); err != nil {
				t.Fatal(err)
			}
			state.tools = taskTools{remaining: 5, lookup: registry.Lookup}
			assistant := roundAssistant("call_001", "call_002")
			assistant.ToolCalls[1].Function.Arguments = []byte(tc.args)
			err := state.runToolRound(t.Context(), assistant, registry.Specs())
			if state.tools.remaining != 3 || reads != tc.reads {
				t.Fatalf("剩余额度 %d，读取 %d 次，期望 3 和 %d", state.tools.remaining, reads, tc.reads)
			}
			for _, id := range []string{"call_001", "call_002"} {
				if _, ok := state.tools.ids.seenIDs[id]; !ok {
					t.Fatal("两项预检均已通过，执行失败也不能释放调用 ID")
				}
			}
			if tc.code == "FORBIDDEN" {
				if !errors.Is(err, errToolForbidden) || !reflect.DeepEqual(state.messages, before) || len(state.evidence.trees) != 0 {
					t.Fatal("越权时只能保留此前的完整历史和证据")
				}
				return
			}
			if err != nil || len(state.messages) != 5 || !reflect.DeepEqual(state.messages[:2], before) {
				t.Fatalf("应在原有历史后追加完整三条消息，得到错误 %v", err)
			}
			want := roundAssistant("call_001", "call_002")
			want.ToolCalls[1].Function.Arguments = []byte(tc.args)
			if !reflect.DeepEqual(state.messages[2], want) || !reflect.DeepEqual(assistant, want) {
				t.Fatal("原助手的正文、调用、参数和响应元数据均须保留")
			}
			entry, ok := state.evidence.lookup("E1")
			if !ok || entry.evidence.Text != "compose/" || entry.evidence.SHA != repo.SHA || len(state.evidence.trees) != 1 {
				t.Fatal("本轮只应发布一份可反查的 E1")
			}
			for i, code := range []string{"OK", tc.code} {
				msg := state.messages[i+3]
				var body toolMessageContent
				if msg.Role != core.RoleTool || msg.ToolCallID != want.ToolCalls[i].ID ||
					json.Unmarshal([]byte(msg.Content), &body) != nil || body.Code != code {
					t.Fatalf("下标 %d 的结果缺失、错配或状态错误", i)
				}
				if code == "OK" && (len(body.Evidence) != 1 || body.Evidence[0].ID != "E1" || body.Evidence[0].Text != "compose/") {
					t.Fatal("成功结果应引用 E1")
				}
				if code == "BAD_ARGS" && (body.Summary == "" || !body.Retryable || len(body.Evidence) != 0) {
					t.Fatal("参数错误只应携带安全修正提示，不应引用证据")
				}
			}
		})
	}
}

// TestRunToolRoundCorrection
// 输入：第一轮先查根目录再漏传 path，下一轮用新 ID 查 compose 并再次查根目录。
// 输出：保留第一轮的参数错误，第二轮按请求顺序引用新证据 E2 和已有证据 E1。
// 逻辑简述：手工提供两轮助手请求，独立核对实际读取顺序、历史前缀与各结果的归属。
func TestRunToolRoundCorrection(t *testing.T) {
	repo := core.Repo{Name: "cloudwego/eino", SHA: "test-sha", Allow: []string{"compose/"}}
	var reads []string
	registry := tools.NewRegistry()
	tool := tools.NewListTree([]core.Repo{repo}, func(_ context.Context, _, _, path string) (core.TreeListing, error) {
		reads = append(reads, path)
		entry := core.TreeEntry{Name: "compose", Mode: fs.ModeDir}
		if path == "compose" {
			entry = core.TreeEntry{Name: "example.go"}
		}
		return core.TreeListing{Entries: []core.TreeEntry{entry}}, nil
	})
	if err := registry.Register(tool); err != nil {
		t.Fatal(err)
	}
	state := taskState{
		scope: core.Scope{Repos: []core.Repo{repo}},
		tools: taskTools{remaining: 5, lookup: registry.Lookup},
	}
	first := roundAssistant("a", "b")
	first.ToolCalls[1].Function.Arguments = []byte(`{}`)
	if err := state.runToolRound(t.Context(), first, registry.Specs()); err != nil {
		t.Fatal(err)
	}
	before := slices.Clone(state.messages)
	second := roundAssistant("c", "d")
	second.ToolCalls[0].Function.Arguments = []byte(`{"path":"compose"}`)
	if err := state.runToolRound(t.Context(), second, registry.Specs()); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(reads, []string{".", "compose", "."}) || state.tools.remaining != 1 ||
		len(state.messages) != 6 || !reflect.DeepEqual(state.messages[:3], before) || !reflect.DeepEqual(state.messages[3], second) {
		t.Fatal("四次调用应按序读取三次，保留两轮完整历史")
	}
	for i, want := range []struct {
		callID string // 第二轮调用的原始编号。
		id     string // 本任务中该目录清单的证据编号。
		text   string // 模拟目录中实际可见的直接子项。
	}{{"c", "E2", "example.go"}, {"d", "E1", "compose/"}} {
		msg := state.messages[4+i]
		entry, ok := state.evidence.lookup(want.id)
		var body toolMessageContent
		if msg.ToolCallID != want.callID || !ok || entry.evidence.Text != want.text ||
			json.Unmarshal([]byte(msg.Content), &body) != nil || len(body.Evidence) != 1 ||
			body.Evidence[0].ID != want.id || body.Evidence[0].Text != want.text {
			t.Fatalf("第二轮第 %d 项与目录证据错配", i+1)
		}
	}
}

// TestRunToolRoundRejected
// 输入：截断、无调用的候选答案或整轮预算不足。
// 输出：首个工具不能执行，任务状态不变。
// 逻辑简述：从工具轮次入口验证分类与预检确实发生在执行前。
func TestRunToolRoundRejected(t *testing.T) {
	conflict := roundAssistant("a")
	conflict.ResponseMeta.FinishReason = "length"
	truncated := core.Message{Role: core.RoleAssistant, Content: "未完", ResponseMeta: &core.ResponseMeta{FinishReason: "length"}}
	answer := core.Message{Role: core.RoleAssistant, Content: "回答", ResponseMeta: &core.ResponseMeta{FinishReason: "stop"}}
	for _, tc := range []struct {
		reply core.Message // 不应启动工具的模型回复。
		want  error        // errReplyTruncated 为纯文本截断，errInvalidReply 为调用冲突或分支不符，errToolBudgetExhausted 为额度不足。
	}{
		// length 携带调用时违反消息约定。只有不带调用的截断正文才属于纯文本截断。
		{conflict, errInvalidReply},
		{truncated, errReplyTruncated},
		{answer, errInvalidReply},
		{roundAssistant("a", "b"), errToolBudgetExhausted},
	} {
		state := testRoundState(1, func(context.Context) (core.ToolResult, error) {
			t.Fatal("未通过检查却执行了工具")
			return core.ToolResult{}, nil
		})
		err := state.runToolRound(t.Context(), tc.reply, []core.ToolSpec{tools.ListTreeSpec()})
		if !errors.Is(err, tc.want) || state.tools.remaining != 1 || len(state.tools.ids.seenIDs) != 0 ||
			len(state.messages) != 0 || len(state.evidence.trees) != 0 {
			t.Fatalf("应在启动前拒绝并保留状态，期望 %v，得到 %v", tc.want, err)
		}
	}
}

// TestRunToolRoundAbort
// 输入：上一轮已发布 E1，本轮请求三次，第一项产生新证据，第二项遇到终止错误。
// 输出：保留前一轮和本轮三个已接纳的 ID，仅扣两次额度，不发布 E2，也不执行第三项。
// 逻辑简述：从真实的已完成轮次开始，核对错误分类、脱敏、消耗和历史的一致性。
func TestRunToolRoundAbort(t *testing.T) {
	failure := errors.New("private-upstream")
	for _, tc := range []struct {
		name   string          // 中途终止的具体原因。
		result core.ToolResult // 第二项返回的结果，可能与同时返回的错误冲突。
		err    error           // 第二项的 Go 错误，nil 时仍要检查工具状态。
		want   error           // errToolForbidden 表示拒绝，errInvalidToolResult 表示不能回填，其他错误保留执行原因。
	}{
		{"越权", core.ToolResult{Code: "FORBIDDEN", Summary: "private-path"}, nil, errToolForbidden},
		{"拒绝优先于单项超时", core.ToolResult{Code: "FORBIDDEN"}, context.DeadlineExceeded, errToolForbidden},
		{"依赖错误", core.ToolResult{Code: "EMPTY"}, failure, failure},
		{"工具取消", core.ToolResult{}, context.Canceled, context.Canceled},
		{"编码失败", core.ToolResult{Code: "EMPTY", Summary: "private-\xff"}, nil, errInvalidToolResult},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			state := testRoundState(6, func(context.Context) (core.ToolResult, error) {
				calls++
				if calls == 3 {
					return tc.result, tc.err
				}
				text := "compose/"
				if calls == 2 {
					text = "schema/"
				}
				return core.ToolResult{Code: "OK", Evidence: []core.Evidence{{
					Kind: "tree", Repo: "cloudwego/eino", SHA: "test-sha", Path: ".", Text: text,
				}}}, nil
			})
			offered := []core.ToolSpec{tools.ListTreeSpec()}
			if err := state.runToolRound(t.Context(), roundAssistant("old"), offered); err != nil {
				t.Fatal(err)
			}
			before := slices.Clone(state.messages)
			old, ok := state.evidence.lookup("E1")
			if !ok || old.evidence.Text != "compose/" || len(before) != 2 {
				t.Fatal("上一轮应有完整的请求、结果和证据")
			}
			err := state.runToolRound(t.Context(), roundAssistant("a", "private-id", "c"), offered)
			if !errors.Is(err, tc.want) || !strings.Contains(err.Error(), "tool_calls[1]") || strings.Contains(err.Error(), "private") {
				t.Fatal("应保留第二项错误的下标与类别，隐藏原始内容")
			}
			if calls != 3 || state.tools.remaining != 3 || len(state.tools.ids.seenIDs) != 4 {
				t.Fatal("后一轮只应扣两次额度，三个已接纳的 ID 均须保留")
			}
			if !reflect.DeepEqual(state.messages, before) || !reflect.DeepEqual(state.evidence.trees, []recordedTree{old}) {
				t.Fatal("中止后原始历史与 E1 应保留，未交付的 E2 不能被引用")
			}
		})
	}
}

// TestRunToolRoundCanceled
// 输入：第一项执行期间父任务取消，但工具返回成功。另检查已取消时尚未发起的调用。
// 输出：只扣已发起的一次，不发布迟到结果，保留原始取消原因。
// 逻辑简述：分别覆盖执行返回后的检查和进入下一项前的检查。
func TestRunToolRoundCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	calls := 0
	state := testRoundState(5, func(context.Context) (core.ToolResult, error) {
		calls++
		cancel()
		return core.ToolResult{Code: "EMPTY"}, nil
	})
	err := state.runToolRound(ctx, roundAssistant("a", "b"), []core.ToolSpec{tools.ListTreeSpec()})
	if !errors.Is(err, context.Canceled) || calls != 1 || state.tools.remaining != 4 || len(state.messages) != 0 {
		t.Fatal("取消后不能使用迟到结果或执行第二项")
	}
	if _, err := state.executeTool(ctx, preparedCall{}); !errors.Is(err, context.Canceled) || state.tools.remaining != 4 {
		t.Fatal("已取消时不能启动新的调用或扣减额度")
	}
}

// TestRunToolRoundTimeout
// 输入：工具等到上下文截止，分别让单次工具和父任务先超时。
// 输出：单项超时可按原 ID 回填 TIMEOUT，父任务截止则终止整轮。
// 逻辑简述：使用标准库虚拟时钟，独立核对 10 秒单次时限、较短的总时限与下一项的上下文。
func TestRunToolRoundTimeout(t *testing.T) {
	for _, limit := range []time.Duration{time.Second, time.Minute} {
		t.Run(limit.String(), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), limit)
				defer cancel()
				start := time.Now()
				calls := 0
				state := testRoundState(5, func(callCtx context.Context) (core.ToolResult, error) {
					calls++
					if calls == 1 {
						<-callCtx.Done()
						return core.ToolResult{}, callCtx.Err()
					}
					if callCtx.Err() != nil {
						t.Fatal("第二项不应继承第一项已经结束的上下文")
					}
					return core.ToolResult{Code: "EMPTY"}, nil
				})
				err := state.runToolRound(ctx, roundAssistant("a", "b"), []core.ToolSpec{tools.ListTreeSpec()})
				if time.Since(start) != min(limit, 10*time.Second) {
					t.Fatal("应由较早的截止时间结束首次调用")
				}
				if limit == time.Second {
					if !errors.Is(err, context.DeadlineExceeded) || calls != 1 || state.tools.remaining != 4 || len(state.messages) != 0 {
						t.Fatal("任务截止应停止后续执行，不得作为普通工具超时回填")
					}
					return
				}
				if err != nil || calls != 2 || state.tools.remaining != 3 || len(state.messages) != 3 {
					t.Fatal("单项超时应能继续后续调用并写入完整轮次")
				}
				var body toolMessageContent
				if json.Unmarshal([]byte(state.messages[1].Content), &body) != nil || body.Code != "TIMEOUT" ||
					!body.Retryable || state.messages[1].ToolCallID != "a" || state.messages[2].ToolCallID != "b" {
					t.Fatal("超时消息应关联原调用 ID，不能错配或丢失后续结果")
				}
			})
		})
	}
}

type roundTestTool func(context.Context) (core.ToolResult, error)

// Spec
// 输入：无显式参数。
// 输出：供测试模拟的目录工具声明。
// 逻辑简述：复用 D02 的工具名和参数定义，测试只替换执行行为。
func (f roundTestTool) Spec() core.ToolSpec { return tools.ListTreeSpec() }

// Execute
// 输入：单项上下文，测试不读取授权和实参。
// 输出：由用例控制的结果和错误。
// 逻辑简述：把执行时收到的真实上下文交给测试函数以观察取消和截止时间。
func (f roundTestTool) Execute(ctx context.Context, _ core.Scope, _ stdjson.RawMessage) (core.ToolResult, error) {
	return f(ctx)
}

// testRoundState
// 输入：初始工具额度和受控的工具行为。
// 输出：空历史、独立证据表与调用 ID 集合的任务状态。
// 逻辑简述：通过查表函数注入工具，避免在异常测试中访问网络。
func testRoundState(remaining int, tool roundTestTool) taskState {
	return taskState{tools: taskTools{
		remaining: remaining,
		lookup:    func(string) (core.Tool, error) { return tool, nil },
	}}
}

// roundAssistant
// 输入：按请求顺序给出的调用 ID。
// 输出：含调用前说明和原始响应元数据的助手消息。
// 逻辑简述：每次构造独立参数，默认查询根目录，个别用例再替换某项实参。
func roundAssistant(ids ...string) core.Message {
	reply := core.Message{
		Role: core.RoleAssistant, Content: "我先查看目录。",
		ResponseMeta: &core.ResponseMeta{FinishReason: "tool_calls", ModelID: "local-test"},
	}
	for _, id := range ids {
		reply.ToolCalls = append(reply.ToolCalls, rootCall(id))
	}
	return reply
}
