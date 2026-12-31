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
	"syscall"

	"xunznux.top/repopilot/internal/model"
	"xunznux.top/repopilot/internal/source/github"
)

const (
	exitInvalidInput = 2
	exitFailure      = 3
	exitPartial      = 4
	exitRejected     = 5
)

func main() {
	// 下游提前关闭管道时，让标准输出返回写入错误，避免进程先被 SIGPIPE 终止而丢掉诊断和退出码。
	signal.Ignore(syscall.SIGPIPE)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	// 首次中断取消任务并恢复系统处理。若管道仍打开却无人读取，阻塞的 Write 不响应 ctx，
	// 用户可以再次按 Ctrl+C 终止进程。正常返回时撤销回调，直接释放信号监听。
	stopCallback := context.AfterFunc(ctx, stop)
	code := runCLI(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stopCallback()
	stop()
	os.Exit(code)
}

// runCLI 分发子命令并返回进程退出码。未知命令只打印用法，不加载配置或回显参数。
//
//	ask    → executeAsk → finishAsk    查证后分别写答复和诊断
//	doctor → runDoctor                 只探测模型协议，不执行工具
func runCLI(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	switch {
	case len(args) > 0 && args[0] == "ask":
		answer, err := executeAsk(ctx, ".", args[1:])
		return finishAsk(answer, err, stdout, stderr)
	case len(args) == 1 && args[0] == "doctor":
		return runDoctor(ctx, stdout, stderr)
	default:
		fmt.Fprintln(stderr, "用法：repopilot doctor")
		if len(args) == 0 || args[0] != "doctor" {
			fmt.Fprintln(stderr, errAskUsage)
		}
		return exitInvalidInput
	}
}

// runDoctor 先验证配置和清单，两项探测都通过后才向标准输出写入脱敏报告。
//
//	chatConfigFromEnv → model.NewChatModel → github.LoadLock    全部在本地完成
//	probeChat → probeText → probeNamedTool                    前一项失败即停止
func runDoctor(ctx context.Context, stdout, stderr io.Writer) int {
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
