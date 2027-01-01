package native

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"

	"xunznux.top/repopilot/internal/core"
	"xunznux.top/repopilot/internal/tools"
)

// runtimeScenario 记录同一运行时中一次提问的输入、模型所见的历史与公开答复。
type runtimeScenario struct {
	req      core.Request      // 本次问题和独立的只读范围。
	dir      string            // 仅本次授权可见的直接子目录。
	calls    int               // 模型首轮请求的同名工具调用数量。
	requests [][]core.Message  // 两次生成实际收到的消息，供运行结束后核对。
	choices  []core.ToolChoice // 各轮策略，auto 允许调用，forbidden 只能生成回答。
	answer   core.Answer       // 运行完成后交付的结论和证据定位。
	err      error             // 对外入口返回的任务错误。
}

// TestRuntimeIsolation
// 输入：同一运行时上两个问题，A 用尽 12 次工具额度，B 只用 1 次。两个任务都从 call_001 开始。
// 输出：分别得到 compose/ 和 schema/ 的 E1，独立的用户消息、工具结果、预算及工具开关。
// 逻辑简述：先验证顺序复用，再让 A 停在收尾生成中，等 B 完成后恢复 A，避免仅凭调度时机推测并发。
func TestRuntimeIsolation(t *testing.T) {
	t.Run("顺序复用", func(t *testing.T) { checkRuntimeIsolation(t, false) })
	t.Run("两次运行重叠", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) { checkRuntimeIsolation(t, true) })
	})
}

// checkRuntimeIsolation
// 输入：是否让两次运行重叠。
// 输出：校验生成请求、实际目录读取次数和最终回答。任一任务继承他人的授权、余额或证据均失败。
// 逻辑简述：复用真实 Registry 和 ListTree，模型和目录数据源使用离线输入，分别记录两次提问的模型请求。
func checkRuntimeIsolation(t *testing.T, overlap bool) {
	t.Helper()
	scope, user := testAskInput()
	locked := scope.Repos[0]
	locked.Allow = []string{"compose/", "schema/"}
	registry := tools.NewRegistry()
	reads := 0
	tool := tools.NewListTree([]core.Repo{locked}, func(_ context.Context, name, sha, dir string) (core.TreeListing, error) {
		// A 的读取全部结束时才启动 B，两次运行只在模型收尾阶段交叠。
		reads++
		if name != locked.Name || sha != locked.SHA || dir != "." {
			return core.TreeListing{}, errors.New("应读取锁定的 Eino 根目录")
		}
		return core.TreeListing{Entries: []core.TreeEntry{
			{Name: "compose", Mode: fs.ModeDir}, {Name: "schema", Mode: fs.ModeDir},
		}}, nil
	})
	if err := registry.Register(tool); err != nil {
		t.Fatal(err)
	}

	a := &runtimeScenario{req: core.Request{RunID: "run-A", Question: user[0].Content, Scope: scope}, dir: "compose/", calls: 12}
	bScope, _ := testAskInput()
	bScope.Repos[0].Allow = []string{"schema/"}
	b := &runtimeScenario{req: core.Request{RunID: "run-B", Question: "查询 Eino 根目录并列出 schema 所在路径。", Scope: bScope}, dir: "schema/", calls: 1}

	resume := make(chan struct{})
	model := loopModelFunc(func(_ context.Context, history []core.Message, opts core.Options) (core.Message, error) {
		if len(history) < 2 || !reflect.DeepEqual(opts.Tools, registry.Specs()) {
			return core.Message{}, errors.New("缺少问题或工具声明发生变化")
		}
		current := a
		if history[1].Content == b.req.Question {
			current = b
		} else if history[1].Content != a.req.Question {
			return core.Message{}, errors.New("问题原文发生变化")
		}
		current.requests = append(current.requests, history)
		current.choices = append(current.choices, opts.ToolChoice)
		if len(current.requests) == 1 {
			ids := make([]string, current.calls)
			for i := range ids {
				ids[i] = fmt.Sprintf("call_%03d", i+1)
			}
			return roundAssistant(ids...), nil
		}
		if overlap && current == a {
			<-resume
		}
		body := fmt.Sprintf(`{"claims":[{"text":"存在路径「%s」","evidence_ids":["E1"]}],"unknowns":[]}`, current.dir)
		return core.Message{Role: core.RoleAssistant, Content: body, ResponseMeta: &core.ResponseMeta{FinishReason: "stop"}}, nil
	})
	rt, err := NewRuntime(model, registry)
	if err != nil {
		t.Fatal(err)
	}
	run := func(s *runtimeScenario) { s.answer, s.err = rt.Run(t.Context(), s.req) }
	if overlap {
		go run(a)
		synctest.Wait()
		if len(a.requests) != 2 || reads != 12 {
			close(resume)
			t.Fatal("A 应已耗尽工具额度，正在等待最终回答")
		}
		run(b)
		close(resume)
		synctest.Wait()
	} else {
		run(a)
		run(b)
	}
	if reads != 13 {
		t.Fatalf("两次运行累计应读取 13 次，得到 %d", reads)
	}
	a.check(t, core.ToolChoiceForbidden)
	b.check(t, core.ToolChoiceAuto)
}

// check
// 输入：本次运行的两轮模型请求、最终回答和末轮应采用的工具策略。
// 输出：核对每条结果的调用编号、授权范围、证据内容及最终交付的定位。
// 逻辑简述：从请求中的工具条数分别计算历史长度和剩余额度，所有同参调用各收到一条结果，任务内共用 E1。
func (s *runtimeScenario) check(t *testing.T, last core.ToolChoice) {
	t.Helper()
	if s.err != nil || len(s.requests) != 2 {
		t.Fatalf("%s 应完成两次生成，错误 %v", s.req.RunID, s.err)
	}
	first, second := s.requests[0], s.requests[1]
	checkAskPrompt(t, first, 6, 12, core.ToolChoiceAuto)
	checkAskPrompt(t, second, 5, 12-s.calls, last)
	if len(first) != 2 || len(second) != 3+s.calls || first[1].Content != s.req.Question || !reflect.DeepEqual(first[1], second[1]) ||
		!reflect.DeepEqual(s.choices, []core.ToolChoice{core.ToolChoiceAuto, last}) ||
		!strings.Contains(first[0].Content, fmt.Sprintf("允许读取的路径 [%q]", s.dir)) {
		t.Fatalf("%s 历史、工具策略或授权发生串用", s.req.RunID)
	}
	if second[2].Role != core.RoleAssistant || len(second[2].ToolCalls) != s.calls {
		t.Fatal("应保留本次任务原始的 assistant 调用消息")
	}
	for i, msg := range second[3:] {
		var body toolMessageContent
		id := fmt.Sprintf("call_%03d", i+1)
		if second[2].ToolCalls[i].ID != id || msg.Role != core.RoleTool || msg.ToolCallID != id ||
			json.Unmarshal([]byte(msg.Content), &body) != nil || body.Code != "OK" || len(body.Evidence) != 1 ||
			body.Evidence[0].ID != "E1" || body.Evidence[0].Text != s.dir {
			t.Fatalf("%s 的 %s 未按本次权限和原 ID 回填", s.req.RunID, id)
		}
	}
	want := core.Claim{Text: "存在路径「" + s.dir + "」", EvidenceIDs: []string{"E1"}}
	got := s.answer
	if got.RunID != s.req.RunID || got.Status != "answered" || got.StopReason != "complete" ||
		!reflect.DeepEqual(got.Claims, []core.Claim{want}) || len(got.Evidence) != 1 ||
		got.Evidence[0].ID != "E1" || got.Evidence[0].SHA != s.req.Scope.Repos[0].SHA ||
		got.Evidence[0].Path != "." {
		t.Fatalf("%s 应只交付自己查到的 E1 和路径", s.req.RunID)
	}
}

// TestNewRuntimeDependencies
// 输入：缺少模型、注册表，或接口中装有空函数和空指针。
// 输出：在装配时拒绝缺失的依赖，既不启动任务，也不调用空对象的方法。
// 逻辑简述：用可正常使用的空注册表区分「未配置注册表」和「本次没有声明工具」。
func TestNewRuntimeDependencies(t *testing.T) {
	model := loopModelFunc(func(context.Context, []core.Message, core.Options) (core.Message, error) {
		t.Fatal("装配阶段不应请求模型")
		return core.Message{}, nil
	})
	registry := tools.NewRegistry()
	for _, tc := range []struct {
		name     string       // 需要拒绝的装配场景。
		model    core.Model   // 单次生成依赖，可能是接口零值或类型化的 nil。
		registry ToolRegistry // 提供工具声明和查表入口，不能缺失。
		want     error        // 缺少模型或缺少注册表的具体原因。
	}{
		{"缺少模型", nil, registry, errMissingModel},
		{"空模型函数", loopModelFunc(nil), registry, errMissingModel},
		{"缺少注册表", model, nil, errMissingRegistry},
		{"空注册表指针", model, (*tools.Registry)(nil), errMissingRegistry},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if rt, err := NewRuntime(tc.model, tc.registry); rt != nil || !errors.Is(err, tc.want) {
				t.Fatalf("装配时应拒绝缺失的依赖，得到 %v", err)
			}
		})
	}
}

// TestRuntimeEntry
// 输入：同一入口依次收到取消、无授权、空白提问和一次正常提问。
// 输出：前三次均在生成前终止，最后一次保留问题原文并独立取得运行编号。
// 逻辑简述：只通过 core.Runtime 调用，检查取消、输入校验和失败交付沿用包内循环的约定。
func TestRuntimeEntry(t *testing.T) {
	scope, messages := testAskInput()
	question := "  " + messages[0].Content + "  "
	generated := 0
	model := loopModelFunc(func(_ context.Context, history []core.Message, opts core.Options) (core.Message, error) {
		generated++
		checkAskPrompt(t, history, 6, 12, core.ToolChoiceForbidden)
		if len(history) != 2 || history[1].Content != question || len(opts.Tools) != 0 || opts.ToolChoice != core.ToolChoiceForbidden {
			t.Fatal("空注册表只能按本次问题和已有证据回答")
		}
		answer, _ := testRootAnswer(false)
		return answer, nil
	})
	rt, err := NewRuntime(model, tools.NewRegistry())
	if err != nil {
		t.Fatal(err)
	}
	var runner core.Runtime = rt
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	for _, tc := range []struct {
		ctx    context.Context // 任务入口收到的上下文，可能已取消。
		req    core.Request    // 由应用提交的一次提问。
		want   error           // 原有循环识别的停止原因。
		reason string          // cancelled 已取消、forbidden 缺少授权、dependency_error 内部装配无效。
	}{
		{cancelled, core.Request{Question: question, Scope: scope}, context.Canceled, "cancelled"},
		{t.Context(), core.Request{Question: question}, errToolForbidden, "forbidden"},
		{t.Context(), core.Request{Question: "  ", Scope: scope}, errInvalidAskInput, "dependency_error"},
	} {
		got, err := runner.Run(tc.ctx, tc.req)
		if !errors.Is(err, tc.want) || got.Status != "failed" || got.StopReason != tc.reason ||
			got.RunID == "" || len(got.Evidence) != 0 || generated != 0 {
			t.Fatalf("请求模型前应终止为 %s，实际为 %s，错误 %v", tc.reason, got.StopReason, err)
		}
	}
	got, err := runner.Run(t.Context(), core.Request{Question: question, Scope: scope})
	if err != nil || got.RunID == "" || generated != 1 || got.Status != "abstained" || !reflect.DeepEqual(got.Evidence, []core.Evidence{}) {
		t.Fatal("后续正常提问应独立开始，无工具证据时只交付缺口")
	}
}

// borrowedRegistry 模拟只读注册表直接给出原声明切片的实现，用于验证构造时的快照边界。
type borrowedRegistry struct {
	*tools.Registry                 // 沿用真实工具查找方法。
	declarations    []core.ToolSpec // 外部持有的原始切片，嵌套参数仍按只读使用。
}

// Specs
// 输入：无。
// 输出：原始的工具声明切片。
// 逻辑简述：与 D02 的实现形成对照，不主动复制外层切片。
func (r borrowedRegistry) Specs() []core.ToolSpec { return r.declarations }

// TestRuntimeInputSnapshots
// 输入：装配后改写原声明，首次生成期间改写调用方原始的授权路径及提交。
// 输出：本次工具仍按进入 Run 时的范围查询，结果按原提交核验。
// 逻辑简述：在同一个 goroutine 中安排两次改写，分别检查声明、仓库和嵌套路径的复制边界。
func TestRuntimeInputSnapshots(t *testing.T) {
	scope, user := testAskInput()
	sha := scope.Repos[0].SHA
	registry := tools.NewRegistry()
	tree := tools.NewListTree(scope.Repos, func(_ context.Context, _, revision, _ string) (core.TreeListing, error) {
		if revision != sha {
			t.Fatal("实际读取必须使用启动时的提交")
		}
		return core.TreeListing{Entries: []core.TreeEntry{{Name: "compose", Mode: fs.ModeDir}}}, nil
	})
	if err := registry.Register(tree); err != nil {
		t.Fatal(err)
	}
	borrowed := borrowedRegistry{Registry: registry, declarations: registry.Specs()}
	model := loopModelFunc(func(_ context.Context, history []core.Message, opts core.Options) (core.Message, error) {
		if !reflect.DeepEqual(opts.Tools, registry.Specs()) {
			t.Fatal("外部声明切片被修改后，已装配的工具名必须保持不变")
		}
		if len(history) == 2 {
			scope.Repos[0].Allow[0] = "schema/"
			scope.Repos[0].SHA = "changed"
			return roundAssistant("call_001"), nil
		}
		reply, _ := testRootAnswer(true)
		return reply, nil
	})
	rt, err := NewRuntime(model, borrowed)
	if err != nil {
		t.Fatal(err)
	}
	borrowed.declarations[0].Name = "changed"
	got, err := rt.Run(t.Context(), core.Request{Question: user[0].Content, Scope: scope})
	if err != nil || got.Status != "answered" || len(got.Evidence) != 1 || got.Evidence[0].SHA != sha {
		t.Fatalf("外部切片变化不应影响本次任务的声明、授权和证据，得到 %v", err)
	}
}
