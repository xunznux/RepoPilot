package native

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"

	"xunznux.top/repopilot/internal/core"
)

var (
	// errToolBudgetExhausted 表示剩余额度不足以启动整轮，即使还能执行其中一项也要停止。
	errToolBudgetExhausted = errors.New("工具调用预算不足")
	// errToolNotOffered 表示模型请求的名称不在本轮开放范围内，包括未声明和被排除的工具。
	errToolNotOffered = errors.New("本轮未开放该工具")
	// errToolLookup 表示应用无法提供已声明的实现，应检查依赖装配。
	errToolLookup = errors.New("无法取得工具实现")
)

// taskTools 由一次任务的循环独占。注册表可共享，剩余预算和 ID 集合随任务更新。
type taskTools struct {
	lookup    func(string) (core.Tool, error) // 装配时传入 Registry.Lookup，只读查表，错误不得包含外部原文。
	remaining int                             // 任务剩余的工具调用次数。预检只比较数量，实际调用前逐次扣减。
	ids       taskCallIDs                     // 跨模型轮次保留已接纳的原始调用 ID，拒绝整批时保持不变。
}

// boundToolCall 将一个请求和对应的 Go 实现绑定，避免按名称合并同名调用。
type boundToolCall struct {
	call core.ToolCall // 保留原始 ID、名称和实参。实参单独复制，保护历史中的助手消息。
	tool core.Tool     // 已按本轮开放名称查到的实现。执行时仍由工具校验参数和资源权限。
}

// prepareBatch
// 输入：任务上下文、助手本轮的完整调用列表、本轮实际允许调用的工具声明。空声明表示全部禁用。
// 输出：成功时按请求顺序返回执行计划并登记整轮 ID，失败时返回 nil 和分类错误，不占用新 ID。
// 逻辑简述：先检查取消和容量，再在副本上校验 ID，逐项确认候选与实现。全部通过后才接纳本轮。
// case：两个不同 ID 都查根目录，只剩一次额度时不查表。额度充足但第二项未开放时也不执行第一项。
func (t *taskTools) prepareBatch(ctx context.Context, calls []core.ToolCall, offered []core.ToolSpec) ([]boundToolCall, error) {
	if err := ctx.Err(); err != nil {
		// 请求已取消或截止时保留原始原因，不用预算不足覆盖它。
		return nil, err
	}
	if len(calls) == 0 {
		// 无调用的回复应走候选答案或异常分支，不能启动空批次。
		return nil, errInvalidReply
	}
	if t.lookup == nil {
		// 缺少查表入口属于装配问题，模型修改实参无法修复。
		return nil, errToolLookup
	}
	if len(calls) > t.remaining {
		// 工具额度按调用次数计算。即使同名同参或命中缓存，也不能只执行前几项。
		return nil, errToolBudgetExhausted
	}

	// map 直接赋值仍会共享底层数据。先在独立副本上接纳 ID，后续查表失败时丢弃整份副本。
	pendingIDs := taskCallIDs{seenIDs: maps.Clone(t.ids.seenIDs)}
	if err := pendingIDs.acceptBatch(calls); err != nil {
		return nil, err
	}
	batch := make([]boundToolCall, len(calls))
	for i, call := range calls {
		name := call.Function.Name
		if !slices.ContainsFunc(offered, func(spec core.ToolSpec) bool { return spec.Name == name }) {
			// 未开放的名称不查注册表，避免把其他任务可用的实现带入本轮。
			return nil, fmt.Errorf("%w：tool_calls[%d]", errToolNotOffered, i)
		}
		tool, lookupErr := t.lookup(name)
		if err := ctx.Err(); err != nil {
			// 即使最后一次查表成功，已观察到的取消也应阻止登记。
			return nil, err
		}
		if lookupErr != nil {
			// 保留注册表的错误类别与下标，不拼接模型给出的名称、编号和实参。
			return nil, fmt.Errorf("%w：tool_calls[%d]：%w", errToolLookup, i, lookupErr)
		}
		if tool == nil {
			// 装配错误不能延迟到调用 Execute 时才暴露。
			return nil, fmt.Errorf("%w：tool_calls[%d]", errToolLookup, i)
		}
		call.Function.Arguments = bytes.Clone(call.Function.Arguments)
		batch[i] = boundToolCall{call: call, tool: tool}
	}
	t.ids = pendingIDs
	return batch, nil
}
