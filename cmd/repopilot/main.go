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
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stopCallback()
	stop()
	os.Exit(code)
}

// run
// 输入：进程上下文、去掉程序名的参数、标准输出和标准错误。
// 输出：由 main 返回给调用进程的退出码。
// 逻辑简述：先选择子命令，只有 doctor 执行协议探测。未知命令不加载配置，也不回显原始参数。
func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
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

// runDoctor
// 输入：进程上下文、标准输出和标准错误。
// 输出：两次探测的脱敏报告和退出码，或失败诊断与非零退出码。
// 逻辑简述：先检查本地配置和清单，再验证普通文本和按名调用协议，不实际执行工具。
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
