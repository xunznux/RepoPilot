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
// 输入：任务上下文、一次生成的模型实现、当前任务的工具声明。调用方预设单仓范围、一条用户问题和两项预算。
// 输出：已核对的目录路径事实和缺口，或零值和可分类的错误。已完成的工具轮次保留在任务中。
// 逻辑简述：生成前扣减模型额度。工具请求整轮回填后再次生成，正常停止时解析正文并按本次目录证据核实结论。
// case：剩两次生成时，先用 auto 取得 list_tree(".") 请求，执行后携带 E1 以 none 生成候选答案。
func (s *taskState) runLoop(ctx context.Context, model core.Model, specs []core.ToolSpec) (answerCandidate, error) {
	if _, ok := ctx.Deadline(); !ok {
		// 只在任务入口设置一次默认截止时间。调用方已设置时沿用原值，不能在每次退避时重置总预算。
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, defaultTaskTimeout)
		defer cancel()
	}
	if err := ctx.Err(); err != nil {
		return answerCandidate{}, err
	}
	if model == nil {
		// 装配失败，没有进入 Generate，不占用请求额度。
		return answerCandidate{}, errMissingModel
	}
	// 同一次 ask 的授权与工具声明不变。固定段只生成一次，不把用户问题写入系统指令。
	fixed, err := s.buildAskPrompt(specs)
	if err != nil {
		return answerCandidate{}, err
	}
	for {
		if err := ctx.Err(); err != nil {
			// 已取消的任务不发请求，不能让预算错误覆盖取消原因。
			return answerCandidate{}, err
		}
		if s.modelRemaining <= 0 {
			return answerCandidate{}, errModelBudgetExhausted
		}

		// 修正失败后即使总额度充足也只允许回答。修正成功后仍可继续查证。
		canCallTools := s.correction != correctionClosed && s.modelRemaining > 1 && s.tools.remaining > 0 && len(specs) > 0
		opts := []core.Option{core.WithTools(specs)}
		if !canCallTools {
			opts = append(opts, core.WithToolChoice(core.ToolChoiceForbidden))
		}

		// 提示和协议选项共用同一次判断。提示中的模型余额包含当前请求，进入 Generate 前才扣减。
		messages := s.requestMessages(fixed, canCallTools)
		s.modelRemaining--
		reply, generateErr := model.Generate(ctx, messages, opts...)
		if err := ctx.Err(); err != nil {
			// 生成期间任务可能已截止。即使模型返回了完整消息，也不能使用迟到的结果。
			return answerCandidate{}, err
		}
		kind, err := classifyReply(reply, generateErr)
		if err != nil {
			return answerCandidate{}, err
		}
		if kind == replyAnswerCandidate {
			candidate, err := parseAnswerCandidate(reply.Content)
			if err != nil {
				// 结构不完整时不能抽取部分结论查表。格式错误与引用失败保留各自的错误类别。
				return answerCandidate{}, err
			}
			// 入口已校验单仓范围，本次请求包含全部工具历史。用应用绑定的版本核实每条引用和路径。
			return s.evidence.checkCitations(s.scope.Repos[0], candidate)
		}
		if !canCallTools {
			// 服务端可能忽略禁用策略。拒绝整批，避免查表、登记 ID 或消耗工具额度。
			return answerCandidate{}, errToolNotOffered
		}
		if err := s.runToolRound(ctx, reply, specs); err != nil {
			// 中止时保留已有完整历史和错误类别，不能再向模型发送部分结果。
			return answerCandidate{}, err
		}
	}
}
