package native

import (
	"context"
	"time"

	"xunznux.top/repopilot/internal/core"
)

// 只读工具超时或限流时的最短退避。写操作需要另行判断重试安全性。
const toolRetryDelay = time.Second

// executeWithRetry
// 输入：任务上下文、已通过预检的调用、同一批中尚未首次执行的调用数。
// 输出：本调用的唯一最终结果，或终止整轮的错误。每次实际进入工具都消耗一次额度。
// 逻辑简述：首次超时或限流后为后续项保留额度。还有富余且父任务允许等待时，沿用原调用最多重试一次。
// case：同轮 a、b 两项，初始额度为 2 时依次执行 a、b。为 3 且 a 首次超时时执行 a、a、b。
func (s *taskState) executeWithRetry(ctx context.Context, item boundToolCall, callsNotStarted int) (core.ToolResult, error) {
	result, err := s.executeTool(ctx, item)
	if err != nil || !result.Retryable || (result.Code != "TIMEOUT" && result.Code != "RATE_LIMITED") {
		// 任务取消、越权、参数错误和普通不可用均不能用原参数自动重试。
		return result, err
	}

	// 是否重试由本层决定。若只能回填最终失败，不再提示模型重发同一调用。
	result.Retryable = false
	if s.tools.remaining <= callsNotStarted {
		// 首次执行已经扣费。余额刚好等于尚未执行的工具项数时，再扣一次就会挤占后续项的额度。
		return result, nil
	}
	delay := toolRetryDelay
	if result.Code == "RATE_LIMITED" {
		// 服务端要求的是最短等待时间。无提示、零秒或已过期时仍执行本地退避。
		delay = max(delay, result.RetryAfter)
	}
	if deadline, ok := ctx.Deadline(); ok && time.Until(deadline) <= delay {
		// 要等 30 秒而任务只剩 15 秒时立即返回当前失败。不能截短服务端要求，也不扣第二次额度。
		return result, nil
	}
	// 重试前复用 buildToolMessage 的回填校验。若首次超时或限流夹带证据或摘要无法编码，
	// 立即中止整轮，避免重试成功后掩盖工具返回的错误数据。
	// 这里只检查 err，用 _ 丢弃临时消息。runToolRound 只为原调用 ID 回填一次最终结果。
	if _, err := buildToolMessage(item.call.ID, result); err != nil {
		return core.ToolResult{}, err
	}

	select {
	case <-ctx.Done():
		// 等待期间取消，未启动的第二次尝试不扣费。
		return core.ToolResult{}, ctx.Err()
	case <-time.After(delay):
	}

	// 再次检查父任务并创建独立的超时上下文。复用查表结果和原始参数，不重新登记 ID。
	result, err = s.executeTool(ctx, item)
	if result.Code == "TIMEOUT" || result.Code == "RATE_LIMITED" {
		// 同一个调用只有一次重试机会。即使先超时再限流，也不能换个失败类别再试第三次。
		result.Retryable = false
	}
	return result, err
}
