package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"xunznux.top/repopilot/internal/model"
)

const (
	exitInvalidInput = 2
	exitPartial      = 4
)

func main() {
	os.Exit(run(os.Args[1:], os.Stderr))
}

func run(args []string, stderr io.Writer) int {
	if len(args) != 1 || args[0] != "doctor" {
		fmt.Fprintln(stderr, "用法：repopilot doctor")
		return exitInvalidInput
	}

	cfg, missing := chatConfigFromEnv()
	if len(missing) > 0 {
		fmt.Fprintln(stderr, "缺少", strings.Join(missing, "、"))
		return exitInvalidInput
	}
	if _, err := model.NewChatModel(cfg); err != nil {
		fmt.Fprintln(stderr, err)
		return exitInvalidInput
	}

	// 客户端构造成功只能证明配置通过本地校验，不能把未执行的模型探测报为成功。
	fmt.Fprintln(stderr, "Chat 配置检查通过，尚未执行模型探测")
	return exitPartial
}
