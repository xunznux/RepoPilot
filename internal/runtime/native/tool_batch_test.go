package native

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"reflect"
	"strings"
	"testing"
	"time"

	"xunznux.top/repopilot/internal/core"
	"xunznux.top/repopilot/internal/tools"
)

// batchTestTool 用计数器区分按名查找和真正执行，避免把没有网络请求误判为没有调用。
type batchTestTool struct {
	name     string // 注册时使用的工具名，同时用于构造本轮的候选声明。
	executed int    // 进入 Execute 的次数，预检成功和失败时都应为零。
}

// Spec
// 输入：无显式参数。
// 输出：用于注册和选择本轮候选的声明。
// 逻辑简述：预检只按名称匹配，无须构造参数定义。
func (t *batchTestTool) Spec() core.ToolSpec { return core.ToolSpec{Name: t.name} }

// Execute
// 输入：工具调用上下文、授权范围和实参，本测试均不读取。
// 输出：空集结果与空错误。
// 逻辑简述：只记录是否曾被提前调用，不访问任何数据源。
func (t *batchTestTool) Execute(context.Context, core.Scope, json.RawMessage) (core.ToolResult, error) {
	t.executed++
	return core.ToolResult{Code: "EMPTY"}, nil
}

// TestPrepareBatchRejected
// 输入：已接纳过一个编号的任务，新一轮包含预算不足、编号冲突、未开放名称和声明缺失实现等反例。
// 输出：返回可分类的错误与空计划，工具零执行，预算与已有编号不变。
// 逻辑简述：将错误放在第二项，分别断言查表次数和执行次数，防止边查边执行或返回半批。
func TestPrepareBatchRejected(t *testing.T) {
	first := rootCall("private-first")
	second := rootCall("private-second")
	unknown, hidden, missing := second, second, second
	unknown.Function.Name = "private-unknown"
	hidden.Function.Name = "private-hidden"
	missing.Function.Name = "private-missing"
	spaced := second
	spaced.Function.Name = " list_tree "
	offered := []core.ToolSpec{tools.ListTreeSpec(), {Name: missing.Function.Name}}
	for _, tc := range []struct {
		name      string          // 本例拒绝整轮的原因。
		calls     []core.ToolCall // 待启动的完整调用列表，空列表也不得进入工具分支。
		remaining int             // 本次任务还可执行的工具调用次数。
		// want 是预期错误。errInvalidReply 为空批次，errToolBudgetExhausted 为额度不足。
		// errMissingToolCallID、errDuplicateToolCallID、errReusedToolCallID 分别为缺号、同轮或跨轮重号。
		// errToolNotOffered 为本轮未开放，tools.ErrUnknownTool 为已声明但未注册。
		want    error
		lookups int // 预期已查找的名称数量，超预算或编号非法时无需查表。
	}{
		{"空批次", nil, 2, errInvalidReply, 0},
		{"工具预算为零", []core.ToolCall{first}, 0, errToolBudgetExhausted, 0},
		{"两次调用只剩一次额度", []core.ToolCall{first, second}, 1, errToolBudgetExhausted, 0},
		{"第二项缺号", []core.ToolCall{first, rootCall(" ")}, 2, errMissingToolCallID, 0},
		{"同轮重号", []core.ToolCall{first, first}, 2, errDuplicateToolCallID, 0},
		{"第二项跨轮重号", []core.ToolCall{first, rootCall("old")}, 2, errReusedToolCallID, 0},
		{"模型请求未知名称", []core.ToolCall{first, unknown}, 2, errToolNotOffered, 1},
		{"不改写工具名", []core.ToolCall{first, spaced}, 2, errToolNotOffered, 1},
		{"已注册但本轮未开放", []core.ToolCall{first, hidden}, 2, errToolNotOffered, 1},
		{"本轮已声明却未注册", []core.ToolCall{first, missing}, 2, tools.ErrUnknownTool, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := &batchTestTool{name: "list_tree"}
			other := &batchTestTool{name: hidden.Function.Name}
			registry := tools.NewRegistry()
			for _, tool := range []*batchTestTool{root, other} {
				if err := registry.Register(tool); err != nil {
					t.Fatal(err)
				}
			}
			lookups := 0
			task := taskTools{remaining: tc.remaining, lookup: func(name string) (core.Tool, error) {
				lookups++
				return registry.Lookup(name)
			}}
			if err := task.ids.acceptBatch([]core.ToolCall{rootCall("old")}); err != nil {
				t.Fatal(err)
			}
			before := maps.Clone(task.ids.seenIDs)
			batch, err := task.prepareBatch(t.Context(), tc.calls, offered)
			if !errors.Is(err, tc.want) || batch != nil {
				t.Fatalf("应拒绝整批并返回 %v，实际错误 %v", tc.want, err)
			}
			if tc.want == tools.ErrUnknownTool && !errors.Is(err, errToolLookup) {
				t.Fatal("声明缺少实现时还应保留装配错误分类")
			}
			if tc.lookups > 0 && !strings.Contains(err.Error(), "tool_calls[1]") {
				t.Fatal("第二项名称或实现有误时应指出原始下标")
			}
			if strings.Contains(err.Error(), "private") || strings.Contains(err.Error(), "path") {
				t.Fatal("错误中回显了调用 ID、名称或实参")
			}
			if lookups != tc.lookups || root.executed != 0 || other.executed != 0 {
				t.Fatalf("查表 %d 次，预期 %d 次，工具执行 %d 次", lookups, tc.lookups, root.executed+other.executed)
			}
			if !maps.Equal(before, task.ids.seenIDs) || task.remaining != tc.remaining {
				t.Fatal("被拒绝的批次不应登记调用 ID 或消耗工具预算")
			}
		})
	}
}

// TestPrepareBatchContext
// 输入：开始前已取消、已超时，或最后一次查表过程中取消。
// 输出：保留原始上下文错误，拒绝整轮，无新 ID、无执行、无工具预算消耗。
// 逻辑简述：用已过期的截止时间和同步触发的取消覆盖两个边界，不依赖调度时机。
func TestPrepareBatchContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	expired, stop := context.WithDeadline(t.Context(), time.Unix(0, 0))
	defer stop()
	during, interrupt := context.WithCancel(t.Context())
	defer interrupt()
	for _, tc := range []struct {
		name      string          // 取消或超时发生的时机。
		ctx       context.Context // 当前任务使用的上下文。
		remaining int             // 初始剩余额度，设为零时验证取消优先于预算不足。
		want      error           // context.Canceled 表示取消，context.DeadlineExceeded 表示已截止。
		lookups   int             // 取消前允许发生的查表次数。
	}{
		{"开始前取消", ctx, 0, context.Canceled, 0},
		{"开始前超时", expired, 2, context.DeadlineExceeded, 0},
		{"第二次查表时取消", during, 2, context.Canceled, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := &batchTestTool{name: "list_tree"}
			lookups := 0
			task := taskTools{remaining: tc.remaining, lookup: func(string) (core.Tool, error) {
				lookups++
				if lookups == 2 {
					interrupt()
				}
				return root, nil
			}}
			batch, err := task.prepareBatch(tc.ctx, []core.ToolCall{rootCall("a"), rootCall("b")}, []core.ToolSpec{root.Spec()})
			if !errors.Is(err, tc.want) || batch != nil || lookups != tc.lookups || root.executed != 0 {
				t.Fatalf("预检未按上下文停止，错误 %v，查表 %d 次，执行 %d 次", err, lookups, root.executed)
			}
			if len(task.ids.seenIDs) != 0 || task.remaining != tc.remaining {
				t.Fatal("预检中止不应更新任务状态")
			}
		})
	}
}

// TestPrepareBatchUnavailable
// 输入：未配置查表方法、未开放任何工具，或查表没有返回实现。
// 输出：区分装配缺失与本轮未开放，任何一种都不得返回可执行计划。
// 逻辑简述：复用同一任务依次排除失败原因，检查失败没有把调用编号登记到历史。
func TestPrepareBatchUnavailable(t *testing.T) {
	task := taskTools{remaining: 1}
	calls := []core.ToolCall{rootCall("call_001")}
	specs := []core.ToolSpec{tools.ListTreeSpec()}
	if batch, err := task.prepareBatch(t.Context(), calls, specs); batch != nil || !errors.Is(err, errToolLookup) {
		t.Fatal("缺少查表入口时应报告装配错误")
	}
	task.lookup = func(string) (core.Tool, error) { return nil, nil }
	if batch, err := task.prepareBatch(t.Context(), calls, nil); batch != nil || !errors.Is(err, errToolNotOffered) {
		t.Fatal("空候选列表不能被解释为开放全部工具")
	}
	if batch, err := task.prepareBatch(t.Context(), calls, specs); batch != nil || !errors.Is(err, errToolLookup) {
		t.Fatal("缺少实现时不得返回包含空工具的计划")
	}
	if len(task.ids.seenIDs) != 0 || task.remaining != 1 {
		t.Fatal("失败后应保留原始任务状态")
	}
}

// TestPrepareBatchOrdered
// 输入：预算恰好够用，三个调用中有两个同名同参，候选声明与请求的顺序不同。
// 输出：原调用与工具逐项对应，保留旧 ID 并登记本轮全部 ID，尚未执行或扣减预算。
// 逻辑简述：按请求下标核对实现和原始字段，再重用历史 ID 验证查重已生效。
func TestPrepareBatchOrdered(t *testing.T) {
	root := &batchTestTool{name: "list_tree"}
	other := &batchTestTool{name: "other"}
	registry := tools.NewRegistry()
	for _, tool := range []*batchTestTool{other, root} {
		if err := registry.Register(tool); err != nil {
			t.Fatal(err)
		}
	}
	middle := core.ToolCall{ID: "b", Function: core.FunctionCall{Name: other.name, Arguments: []byte(`{}`)}}
	calls := []core.ToolCall{rootCall(" a "), middle, rootCall("c")}
	task := taskTools{remaining: len(calls), lookup: registry.Lookup}
	if err := task.ids.acceptBatch([]core.ToolCall{rootCall("old")}); err != nil {
		t.Fatal(err)
	}
	batch, err := task.prepareBatch(t.Context(), calls, registry.Specs())
	if err != nil || len(batch) != len(calls) {
		t.Fatalf("预算刚好够用时应保留全部调用，得到 %d 项，错误 %v", len(batch), err)
	}
	for i, want := range []*batchTestTool{root, other, root} {
		if batch[i].tool != want || !reflect.DeepEqual(batch[i].call, calls[i]) {
			t.Fatalf("下标 %d 的原始请求与工具未按顺序绑定", i)
		}
		if _, ok := task.ids.seenIDs[calls[i].ID]; !ok {
			t.Fatalf("下标 %d 的调用 ID 未登记", i)
		}
	}
	if root.executed != 0 || other.executed != 0 || task.remaining != len(calls) {
		t.Fatal("预检不得执行工具或提前扣减尚未发起的调用")
	}
	// 后续工具接收的实参即使被误写，历史中的原始 assistant 调用也必须保持完整。
	batch[0].call.Function.Arguments[0] = '!'
	if !reflect.DeepEqual(calls[0], rootCall(" a ")) {
		t.Fatal("执行用的实参与原助手消息共享了可变数组")
	}
	if _, err := task.prepareBatch(t.Context(), []core.ToolCall{rootCall("old")}, registry.Specs()); !errors.Is(err, errReusedToolCallID) {
		t.Fatal("接纳新一轮不能清除更早的调用编号")
	}
}
