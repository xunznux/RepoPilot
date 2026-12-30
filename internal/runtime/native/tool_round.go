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
	messages       []core.Message // 初始系统指令、用户问题和已完成轮次的消息，按下一次请求的顺序保存。
	evidence       taskEvidence   // 与已完成历史对应的任务证据表，不含中途终止的轮次产生的新证据。
}

// runToolRound
// 输入：任务上下文、已经由 classifyReply 判为 replyToolCalls 的原始助手消息和本轮开放的工具声明。
// 输出：完整回填后返回 nil。预检或执行中止时返回分类错误，原有消息和证据保持不变。
// 逻辑简述：先整轮预检，再逐项执行并暂存结果。所有调用都可回填时才一起发布消息和证据。
// case：从 5 次额度开始，根目录成功后第二项返回 BAD_ARGS 或 FORBIDDEN 均剩 3 次。
// 前者追加 assistant、tool(OK)、tool(BAD_ARGS) 并登记 E1，后者不追加也不登记新证据。
func (s *taskState) runToolRound(ctx context.Context, assistant core.Message, offered []core.ToolSpec) error {
	batch, err := s.tools.prepareBatch(ctx, assistant.ToolCalls, offered)
	if err != nil {
		return err
	}

	// 消息先写入独立切片，避免 append 复用历史的底层数组，留下尚未完成的半轮。
	round := make([]core.Message, len(batch)+1)
	round[0] = assistant
	pending := taskEvidence{trees: slices.Clone(s.evidence.trees)}
	// 按整批执行后的余额判断。再查一次至少需要一项工具额度、一次生成调用请求和一次生成答案。
	// 同一批次的请求都在模型收到提示前产生，因此每项看到相同的修正预算。
	canCorrect := s.correction == correctionAvailable && s.modelRemaining > 1 && s.tools.remaining > len(batch)
	var hasBadArgs, retryableArgs bool
	for i, item := range batch {
		result, err := s.executeTool(ctx, item)
		if err != nil {
			// 停止后续调用。已经接纳的 ID 和实际消耗的额度保留，暂存的消息和证据随函数返回丢弃。
			return fmt.Errorf("tool_calls[%d]：%w", i, err)
		}
		if result.Code == "BAD_ARGS" {
			// 只调整回填副本。工具负责提供字段提示，应用决定本任务还能否尝试修正。
			hasBadArgs = true
			result.Retryable = result.Retryable && canCorrect
			retryableArgs = retryableArgs || result.Retryable
		}
		round[i+1], err = pending.toolMessage(item.call.ID, result)
		if err != nil {
			// 任何一项不可编码或格式无效，都无法向模型提供完整的请求与结果配对。
			return fmt.Errorf("tool_calls[%d]：%w", i, err)
		}
	}
	if err := ctx.Err(); err != nil {
		// 最后一条消息编码期间也可能收到取消，发布之前再确认任务仍在运行。
		return err
	}
	s.messages = append(s.messages, round...)
	s.evidence = pending
	// 只有完整回填的错误才会影响下一轮。中途越权或取消不能留下未交付的修正提示。
	if retryableArgs {
		s.correction = correctionPending
	} else if hasBadArgs {
		s.correction = correctionClosed
	}
	return nil
}

// executeTool
// 输入：任务上下文和本轮已通过预检的一项调用。
// 输出：可回填的结果和 nil，或结果零值和必须终止的错误。消息编码另行校验结果结构。
// 逻辑简述：单项调用使用独立超时。父任务终止、越权与普通执行错误不能转成可继续的消息。
// case：工具进入 Execute 后发现缺少 path，仍消耗一次额度，返回 BAD_ARGS 供模型修正。
func (s *taskState) executeTool(ctx context.Context, item preparedCall) (core.ToolResult, error) {
	if err := ctx.Err(); err != nil {
		// 等待上一项时任务可能已取消，尚未发起的调用不扣额度。
		return core.ToolResult{}, err
	}
	callCtx, cancel := context.WithTimeout(ctx, toolTimeout)
	defer cancel()

	// 首项实际启动时用掉本轮共享的修正机会。直接回答、预检失败或启动前取消都不消耗。
	if s.correction == correctionPending {
		s.correction = correctionUsed
	}
	// prepareBatch 已确认整批额度充足。只有实际发起的调用计数，命中缓存和参数错误也计入。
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
		// 只有单次调用超时。丢弃迟到的结果，是否重试由外层结合剩余预算决定。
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
