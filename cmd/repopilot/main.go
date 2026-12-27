package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"

	"xunznux.top/repopilot/internal/model"
)

const (
	exitInvalidInput = 2
	exitFailure      = 3
	exitPartial      = 4
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 || args[0] != "doctor" {
		fmt.Fprintln(stderr, "用法：repopilot doctor")
		return exitInvalidInput
	}

	cfg, missing := chatConfigFromEnv()
	if len(missing) > 0 {
		fmt.Fprintln(stderr, "缺少", strings.Join(missing, "、"))
		return exitInvalidInput
	}
	chat, err := model.NewChatModel(cfg)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitInvalidInput
	}

	modelID, err := probeText(ctx, chat)
	if err != nil {
		fmt.Fprintf(stderr, "普通文本探测失败：%v\n", err)
		// 区分调用方中断与服务端失败，便于脚本判断是否需要排查模型。
		if cause := ctx.Err(); cause != nil && errors.Is(err, cause) {
			return exitPartial
		}
		return exitFailure
	}

	// 当前只验证了普通文本，不能据此宣称已支持按名工具调用。
	report := doctorReport{Status: "partial", ModelID: modelID, TextAvailable: true}
	if err := json.NewEncoder(stdout).Encode(report); err != nil {
		fmt.Fprintln(stderr, "无法写入探测结果")
		return exitFailure
	}
	fmt.Fprintln(stderr, "普通文本探测通过，尚未验证按名工具调用和仓库清单")
	return exitPartial
}
