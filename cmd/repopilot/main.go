package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"strings"

	"xunznux.top/repopilot/internal/model"
	"xunznux.top/repopilot/internal/source/github"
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

	// 创建客户端不发请求。先检查本地清单，避免无效配置消耗模型额度。
	repos, err := github.LoadLock(".")
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			fmt.Fprintln(stderr, "找不到 repos.lock，请在仓库根目录运行")
		} else {
			fmt.Fprintln(stderr, err)
		}
		return exitInvalidInput
	}

	report, err := probeChat(ctx, chat)
	if err != nil {
		fmt.Fprintln(stderr, err)
		// 区分调用方中断与服务端失败，便于脚本判断是否需要排查模型。
		if cause := ctx.Err(); cause != nil && errors.Is(err, cause) {
			return exitPartial
		}
		return exitFailure
	}

	// 两项探测和清单都通过后才报告成功。D01 只验证调用协议，未执行仓库工具。
	report.Status = "ok"
	report.DisabledCapabilities = []string{"tool_execution"}
	for _, repo := range repos {
		report.Repos = append(report.Repos, repo.Revision)
	}
	if err := json.NewEncoder(stdout).Encode(report); err != nil {
		fmt.Fprintln(stderr, "无法写入探测结果")
		return exitFailure
	}
	fmt.Fprintln(stderr, "仓库清单、普通文本和按名调用 list_tree 探测通过")
	return 0
}
