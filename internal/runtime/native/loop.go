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

// runLoop 在同一预算内生成并核验答案。只有正文格式错误可禁用工具重写一次，引用失败不重写。
//
//	buildAskPrompt → 每轮 requestMessages → Generate → classifyReply
//	  ├─ 请求工具 → runToolRound → 带完整轮次再次生成
//	  └─ 候选正文 → parseAnswerCandidate → checkCitations → 返回核验后的结论和缺口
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
	basePrompt, err := s.buildAskPrompt(specs)
	if err != nil {
		return answerCandidate{}, err
	}
	// 格式修正只影响本次 ask 的最后一次生成。参数修正由工具轮次单独记录，两者共用模型预算。
	repairingFormat := false
	for {
		if err := ctx.Err(); err != nil {
			// 已取消的任务不发请求，不能让预算错误覆盖取消原因。
			return answerCandidate{}, err
		}
		if s.modelRemaining <= 0 {
			return answerCandidate{}, errModelBudgetExhausted
		}

		// 只重写已有答案时不允许重新查证。工具参数修正失败后也只能用现有证据回答。
		canCallTools := !repairingFormat && s.correction != correctionClosed &&
			s.modelRemaining > 1 && s.tools.remaining > 0 && len(specs) > 0
		opts := []core.Option{core.WithTools(specs)}
		if !canCallTools {
			opts = append(opts, core.WithToolChoice(core.ToolChoiceForbidden))
		}

		// 提示和协议选项共用同一次判断。提示中的模型余额包含当前请求，进入 Generate 前才扣减。
		messages := s.requestMessages(basePrompt, canCallTools, repairingFormat)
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
			if errors.Is(err, errInvalidAnswerFormat) && !repairingFormat && s.modelRemaining > 0 {
				// 没有新的 ToolCall，不回填 tool，也不追加错误候选。回到循环入口检查取消，生成前再扣一次额度。
				repairingFormat = true
				continue
			}
			if err != nil {
				// 已经修正过或没有余额时保留本次解析错误，不让下一轮的预算检查覆盖失败原因。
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
