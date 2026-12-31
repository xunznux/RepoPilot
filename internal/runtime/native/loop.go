package native

import (
	"context"
	"errors"
	"time"

	"xunznux.top/repopilot/internal/core"
)

const defaultTaskTimeout = 120 * time.Second // 未指定任务截止时间时，所有模型请求、工具执行和退避共享这一时限。

var (
	errModelBudgetExhausted = errors.New("模型请求预算不足")
	errMissingModel         = errors.New("未配置模型")
)

// runLoop
// 输入：任务上下文、一次生成的模型实现、当前任务的工具声明。调用方预先设置初始历史和两项预算。
// 输出：未校验格式与引用的候选答案，或空消息和停止原因。已完成的工具轮次保留在任务中。
// 逻辑简述：调用前扣减模型额度。收到调用时完成整轮回填再生成，最后一次请求只允许回答。
// case：剩两次生成时，先用 auto 取得 list_tree(".") 请求，执行后携带 E1 以 none 生成候选答案。
func (s *taskState) runLoop(ctx context.Context, model core.Model, specs []core.ToolSpec) (core.Message, error) {
	if _, ok := ctx.Deadline(); !ok {
		// 只在任务入口设置一次默认截止时间。调用方已设置时沿用原值，不能在每次退避时重置总预算。
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, defaultTaskTimeout)
		defer cancel()
	}
	for {
		if err := ctx.Err(); err != nil {
			// 已取消的任务不发请求，不能让预算错误覆盖取消原因。
			return core.Message{}, err
		}
		if s.modelRemaining <= 0 {
			return core.Message{}, errModelBudgetExhausted
		}
		if model == nil {
			// 装配失败，没有进入 Generate，不占用请求额度。
			return core.Message{}, errMissingModel
		}

		// 修正失败后即使总额度充足也只允许回答。修正成功后仍可继续查证。
		canCallTools := s.correction != correctionClosed && s.modelRemaining > 1 && s.tools.remaining > 0 && len(specs) > 0
		opts := []core.Option{core.WithTools(specs)}
		if !canCallTools {
			opts = append(opts, core.WithToolChoice(core.ToolChoiceForbidden))
		}

		s.modelRemaining--
		reply, generateErr := model.Generate(ctx, s.messages, opts...)
		if err := ctx.Err(); err != nil {
			// 生成期间任务可能已截止。即使模型返回了完整消息，也不能使用迟到的结果。
			return core.Message{}, err
		}
		kind, err := classifyReply(reply, generateErr)
		if err != nil {
			return core.Message{}, err
		}
		if kind == replyAnswerCandidate {
			// 最后一次请求也可以正常结束。候选尚未核验，单独返回给答案处理层。
			return reply, nil
		}
		if !canCallTools {
			// 服务端可能忽略禁用策略。拒绝整批，避免查表、登记 ID 或消耗工具额度。
			return core.Message{}, errToolNotOffered
		}
		if err := s.runToolRound(ctx, reply, specs); err != nil {
			// 中止时保留已有完整历史和错误类别，不能再向模型发送部分结果。
			return core.Message{}, err
		}
	}
}
