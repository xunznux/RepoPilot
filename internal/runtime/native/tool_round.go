package native

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"xunznux.top/repopilot/internal/core"
)

const toolTimeout = 10 * time.Second // 单次工具调用上限，任务自身的截止时间可以更早。

var errToolForbidden = errors.New("工具访问被拒绝")

// argCorrection 表示一次任务内的参数修正状态，按模型看到反馈后的工具轮次计数。
type argCorrection uint8

const (
	// correctionAvailable 尚未使用修正机会，首次 BAD_ARGS 可在预算内请求修正。
	correctionAvailable argCorrection = iota
	// correctionPending 已完整回填参数提示，下一轮若实际执行工具，整轮共用一次修正机会。
	correctionPending
	// correctionUsed 修正轮已启动。修正成功仍可查证，但后续 BAD_ARGS 不能再触发修正。
	correctionUsed
	// correctionClosed 已回填无法再修正的 BAD_ARGS，剩余模型请求只能用于回答。
	correctionClosed
)

// taskState 由一次任务的循环独占。只有完整轮次的消息与证据可以交给模型和答案校验器。
type taskState struct {
	scope          core.Scope     // 应用绑定的只读仓库、锁定提交和路径权限，所有工具调用共用。
	modelRemaining int            // 本任务还能调用 Generate 的次数。最后一次用于生成候选答案。
	correction     argCorrection  // correctionAvailable 未用、correctionPending 待修正、correctionUsed 已用、correctionClosed 仅可回答。
	tools          taskTools      // 预检时登记 ID，进入每次 Execute 前扣减工具额度，后续失败不撤销。
	messages       []core.Message // 用户问题和已完成轮次的消息。每次请求的 system 由循环临时生成，不追加到这里。
	evidence       taskEvidence   // 与已完成历史对应的任务证据表，不含中途终止的轮次产生的新证据。
	// readOutcome 汇总已完成轮次的读取结果。保留首次 OK 或 EMPTY，否则记录最近的读取故障。空值表示尚无读取结果。
	readOutcome string
}

// runToolRound 按原顺序串行执行。中途越权会丢弃本轮消息和证据，已登记的 ID 和消耗的次数仍然保留。
//
//	prepareBatch → 检查整批调用，绑定工具并登记 ID
//	每项执行     → executeWithRetry → executeTool → Tool.Execute
//	每项回填     → recordEvidenceAndBuildMessage，用原 ID 配对最终结果
//	整轮完成     → 按余额调整 BAD_ARGS 提示，一次写入消息和证据
func (s *taskState) runToolRound(ctx context.Context, assistant core.Message, offered []core.ToolSpec) error {
	batch, err := s.tools.prepareBatch(ctx, assistant.ToolCalls, offered)
	if err != nil {
		return err
	}

	// 消息先写入独立切片，避免 append 复用历史的底层数组，留下尚未完成的半轮。
	roundMessages := make([]core.Message, len(batch)+1)
	roundMessages[0] = assistant
	pendingEvidence := taskEvidence{trees: slices.Clone(s.evidence.trees)}
	readOutcome := s.readOutcome
	// 先检查修正机会和模型额度。模型还需生成一次修正请求，再根据执行结果生成答案。
	// 本轮超时重试可能多消耗工具额度，因此要等整批执行完才能确认是否允许修正。
	canCorrect := s.correction == correctionAvailable && s.modelRemaining > 1
	var hasBadArgs bool                        // 即使所有参数错误都不可修正，也要据此让下一轮只生成答案。
	var pendingCorrections []argCorrectionHint // 只保留暂时允许修正的项，便于按最终余额更新对应消息。
	for i, item := range batch {
		// len(batch)-i-1 是当前项之后尚未执行的调用数，每项都要预留一次额度。
		// 例如两项共用两次额度，首项超时后仅剩的一次要留给第二项，不能用于重试。
		result, err := s.executeWithRetry(ctx, item, len(batch)-i-1)
		if err != nil {
			// 停止后续调用。已经接纳的 ID 和实际消耗的额度保留，暂存的消息和证据随函数返回丢弃。
			return fmt.Errorf("tool_calls[%d]：%w", i, err)
		}
		// 只统计重试后的最终结果。BAD_ARGS 没有读取目录，不能掩盖之前的服务故障。
		// 只要有一次正常查证（包括 EMPTY），就不再属于所有读取均失败的任务。
		if readOutcome != "OK" && readOutcome != "EMPTY" && result.Code != "BAD_ARGS" {
			readOutcome = result.Code
		}
		if result.Code == "BAD_ARGS" {
			// 只调整回填副本。工具负责提供字段提示，应用决定本任务还能否尝试修正。
			hasBadArgs = true
			result.Retryable = result.Retryable && canCorrect
			if result.Retryable {
				// 记录原调用下标。同轮可能多次调用 list_tree，按工具名无法定位要更新的消息。
				pendingCorrections = append(pendingCorrections, argCorrectionHint{callIndex: i, result: result})
			}
		}
		// 先校验并暂存每项的最终结果，避免等整批执行完才发现前面的消息无法回填。
		roundMessages[i+1], err = pendingEvidence.recordEvidenceAndBuildMessage(item.call.ID, result)
		if err != nil {
			// 任何一项不可编码或格式无效，都无法向模型提供完整的请求与结果配对。
			return fmt.Errorf("tool_calls[%d]：%w", i, err)
		}
	}
	// 例如初始额度为 3，首项 BAD_ARGS 消耗 1 次，第二项超时后重试又消耗 2 次。
	// 此时下一轮已无额度执行修正请求，不能让模型同时看到 retryable=true 和工具禁用指令。
	if s.tools.remaining == 0 {
		for _, hint := range pendingCorrections {
			hint.result.Retryable = false
			i := hint.callIndex
			// roundMessages[0] 是原始助手消息。沿用第 i 项的 ID，重新编码并覆盖原位置，避免重复回填。
			// BAD_ARGS 不带证据，直接调用 buildToolMessage 即可，无需再次执行工具或更新证据表。
			roundMessages[i+1], err = buildToolMessage(batch[i].call.ID, hint.result)
			if err != nil {
				// 改写失败时不能交付与实际余额矛盾的旧提示，整轮消息和证据一并丢弃。
				return fmt.Errorf("tool_calls[%d]：%w", i, err)
			}
		}
	}
	if err := ctx.Err(); err != nil {
		// 最后一条消息编码期间也可能收到取消，发布之前再确认任务仍在运行。
		return err
	}
	s.messages = append(s.messages, roundMessages...)
	s.evidence = pendingEvidence
	s.readOutcome = readOutcome
	// 只有完整回填的错误才会影响下一轮。中途越权或取消不能留下未交付的修正提示。
	if len(pendingCorrections) > 0 && s.tools.remaining > 0 {
		// 至少一项仍可修正。等下一批首项真正启动时，再消耗本任务共享的修正机会。
		s.correction = correctionPending
	} else if hasBadArgs {
		// 本轮有参数错误，但没有可执行的修正机会。保留错误提示，下一轮禁用工具。
		s.correction = correctionClosed
	}
	return nil
}

// argCorrectionHint 将可修正的参数错误关联到原调用，便于重试耗尽预算后改写对应提示。
type argCorrectionHint struct {
	callIndex int             // 原始调用列表下标，回填位置为 callIndex+1。
	result    core.ToolResult // BAD_ARGS 结果副本，保留字段提示，余额用尽时只改 Retryable。
}

// executeTool
// 输入：任务上下文和本轮已通过预检的一项调用。
// 输出：可回填的结果和 nil，或结果零值和必须终止的错误。消息编码另行校验结果结构。
// 逻辑简述：单项调用使用独立超时。父任务终止、越权与普通执行错误不能转成可继续的消息。
// case：工具进入 Execute 后发现缺少 path，仍消耗一次额度，返回 BAD_ARGS 供模型修正。
func (s *taskState) executeTool(ctx context.Context, item boundToolCall) (core.ToolResult, error) {
	if err := ctx.Err(); err != nil {
		// 等待上一项时任务可能已取消，尚未发起的调用不扣额度。
		return core.ToolResult{}, err
	}
	// 每次尝试都从父任务创建子上下文，避免重试复用首次尝试已经超时的上下文。
	callCtx, cancel := context.WithTimeout(ctx, toolTimeout)
	defer cancel()

	// 首项实际启动时用掉本轮共享的修正机会。直接回答、预检失败或启动前取消都不消耗。
	if s.correction == correctionPending {
		s.correction = correctionUsed
	}
	// 同一 ID 首次执行和重试各扣一次工具额度。重试沿用原参数，不额外消耗参数修正机会。
	// 在 Execute 前扣减，保证缓存命中、参数错误和执行失败都计入实际消耗。
	s.tools.remaining--
	result, err := item.tool.Execute(callCtx, s.scope, item.call.Function.Arguments)
	if cause := ctx.Err(); cause != nil {
		// 任务取消或总时限已到，即使工具同时返回成功也不能继续本轮。
		return core.ToolResult{}, cause
	}
	if result.Code == "FORBIDDEN" {
		// 业务拒绝可以伴随 nil 错误，必须在转换消息或判断可重试超时之前终止。
		return core.ToolResult{}, errToolForbidden
	}
	if errors.Is(err, context.Canceled) {
		return core.ToolResult{}, context.Canceled
	}
	if callCtx.Err() == context.DeadlineExceeded || errors.Is(err, context.DeadlineExceeded) {
		// 父任务仍有效，只有本次尝试超时。丢弃迟到的结果，避免把它登记为有效证据。
		// Retryable 仅表示可以尝试恢复，是否重试由 executeWithRetry 核对剩余次数和时间后决定。
		return core.ToolResult{Code: "TIMEOUT", Summary: "工具调用超时", Retryable: true}, nil
	}
	if err != nil {
		// 未经工具分类的 Go 错误可能包含原始实参或上游响应，不向模型或日志透传。
		return core.ToolResult{}, &toolExecutionError{cause: err}
	}
	return result, nil
}

// toolExecutionError 在展示时隐藏底层原文，保留错误链供调用方判断原因。
type toolExecutionError struct {
	cause error // 工具执行返回的原始错误，仅供本地 errors.Is 或 errors.As 分类。
}

// Error
// 输入：无显式参数。
// 输出：固定的安全错误摘要。
// 逻辑简述：不拼接原始错误，调用下标由外层附加。
func (e *toolExecutionError) Error() string { return "工具执行失败" }

// Unwrap
// 输入：无显式参数。
// 输出：工具返回的原始错误。
// 逻辑简述：保留错误链，不将原文编码为工具消息。
func (e *toolExecutionError) Unwrap() error { return e.cause }
