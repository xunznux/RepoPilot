package main

import (
	"errors"
	"fmt"
	"io"

	"xunznux.top/repopilot/internal/core"
	"xunznux.top/repopilot/internal/model"
)

// finishAsk
// 输入：executeAsk 返回的答复和运行错误，以及命令的标准输出和标准错误。
// 输出：运行后尝试写一份 JSON，诊断单独写入标准错误，返回最终进程退出码。
// 逻辑简述：先区分任务是否启动。已启动时分别处理运行结果与写入错误，不因运行失败丢掉已有定位。
// case：第三次生成失败仍交付 E1、E2 的定位。若下游又断开管道，保留两项诊断，不重发答复。
func finishAsk(answer core.Answer, runErr error, stdout, stderr io.Writer) int {
	if answer.RunID == "" {
		// 启动前没有任务答复。只展示本地参数、清单和模型配置校验产生的脱敏提示。
		if errors.Is(runErr, errAskInvalidInput) || errors.Is(runErr, model.ErrInvalidChatConfig) {
			fmt.Fprintln(stderr, runErr)
			return exitInvalidInput
		}
		fmt.Fprintln(stderr, "无法初始化 ask 的工具或运行时")
		return exitFailure
	}

	// 运行编号和停止原因由应用生成。模型、工具及写入器返回的底层错误可能含敏感原文。
	code := askExitCode(answer, runErr)
	fmt.Fprintf(stderr, "run_id=%s status=%s stop_reason=%s\n", answer.RunID, answer.Status, answer.StopReason)
	if errors.Is(runErr, core.ErrInvalidCitation) {
		fmt.Fprintln(stderr, "引用核验失败，请核对本次实际返回的证据编号")
	}
	if err := writeAskAnswer(stdout, answer); err != nil {
		// 可能已有部分字节送达，从头写会拼出损坏的 JSON。保留要求停止自动操作的拒绝信号。
		fmt.Fprintln(stderr, "无法写入 ask 答复，请检查标准输出")
		if code != exitRejected {
			return exitFailure
		}
	}
	return code
}

// askExitCode
// 输入：运行后生成的答复和本地可分类的错误链。
// 输出：0 表示正常完成，3 表示失败，4 表示部分完成或中断，5 表示授权或引用核验拒绝。
// 逻辑简述：先识别必须停止自动操作的情况，再看中断与错误，最后处理正常交付状态。
// case：同为 invalid_output，引用核验失败退出 5，格式修正后仍不合法退出 3。
func askExitCode(answer core.Answer, err error) int {
	switch {
	case answer.StopReason == "forbidden" || errors.Is(err, core.ErrInvalidCitation):
		return exitRejected
	case answer.StopReason == "cancelled" || answer.StopReason == "timeout" || answer.StopReason == "budget_exhausted":
		// 运行时用 timeout 同时表示任务和调用超时，统一按未完成处理。
		return exitPartial
	case err != nil:
		return exitFailure
	case answer.Status == "partial":
		// 运行正常返回仍可能只有部分结论，脚本需要知道还有缺口。
		return exitPartial
	case answer.Status == "answered" || answer.Status == "abstained":
		return 0
	default:
		// 未识别的交付状态不能误报成功。
		return exitFailure
	}
}
