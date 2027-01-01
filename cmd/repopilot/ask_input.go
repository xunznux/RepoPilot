package main

import (
	"errors"
	"flag"
	"io"
	"slices"
	"strings"

	"xunznux.top/repopilot/internal/core"
	"xunznux.top/repopilot/internal/source/github"
)

var (
	errAskUsage    = errors.New("用法：repopilot ask --repo owner/repo --ref 完整提交号 \"问题\"")
	errAskRevision = errors.New("--repo 和 --ref 必须匹配 repos.lock 中同一仓库的完整提交号")
)

// askInput 只在命令装配层使用。验证完成后，工具和任务分别持有自己的路径规则。
type askInput struct {
	question string            // 唯一的非空问题，保留原文，后续作为 user 消息。
	locked   github.Repository // 从清单选出的原始授权上限，供 GitHub 读取器和目录工具装配使用。
	scope    core.Scope        // 本次任务的单仓范围。初始读取权限等于选中记录的 Allow，可独立收窄。
}

// prepareAsk
// 输入：包含 repos.lock 的仓库根目录、ask 之后的命令行参数。选项在前，问题在最后。
// 输出：已绑定锁定版本的单仓输入，或零值和可安全提示的参数、清单错误。
// 逻辑简述：只做本地校验。先解析选项和问题，再加载完整清单，最后在同一条记录上核对仓库和提交。
// case：--repo cloudwego/eino --ref <Eino 完整 SHA> "查询根目录" 只绑定 Eino。换成 WeKnora 的 SHA 则拒绝。
func prepareAsk(dir string, args []string) (askInput, error) {
	flags := flag.NewFlagSet("ask", flag.ContinueOnError)
	// ContinueOnError 仍会打印未知选项名或非法参数值。关掉默认输出，也不把原始解析错误交给调用方。
	flags.SetOutput(io.Discard)
	var repo, ref string
	flags.Func("repo", "仓库名称或 GitHub HTTPS 仓库地址", singleAskValue(&repo))
	flags.Func("ref", "清单锁定的完整提交号", singleAskValue(&ref))
	if err := flags.Parse(args); err != nil || repo == "" || ref == "" {
		return askInput{}, errAskUsage
	}
	// flag 遇到第一个位置参数就停止。拼接剩余参数会把放错位置的选项误送给模型。
	if flags.NArg() != 1 || strings.TrimSpace(flags.Arg(0)) == "" {
		return askInput{}, errAskUsage
	}

	records, err := github.LoadLock(dir)
	if err != nil {
		// 即使命中第一项，后续记录也必须通过清单校验。保留缺失文件等可分类原因。
		return askInput{}, err
	}
	// 与 LoadLock 相同，只去掉指定前缀。不要清理路径或截取 SHA，避免把非法输入改成有效授权。
	repo = strings.TrimPrefix(repo, "https://github.com/")
	for _, locked := range records {
		if locked.Repo != repo || locked.SHA != ref {
			// 仓库名和提交号分别存在于两条记录中，也不能组成一次合法请求。
			continue
		}
		// 任务与工具上限分开持有路径。复制时保留显式空的入库规则，读取权限始终来自 Allow。
		taskRepo := core.Repo{
			Name: locked.Repo, SHA: locked.SHA,
			Allow: slices.Clone(locked.Allow), IndexInclude: slices.Clone(locked.IndexInclude),
		}
		return askInput{
			question: flags.Arg(0),
			locked:   locked,
			scope:    core.Scope{Repos: []core.Repo{taskRepo}},
		}, nil
	}
	// 不能静默改用清单中的其他版本，也不联网解析分支。
	return askInput{}, errAskRevision
}

// singleAskValue
// 输入：本次解析中一个必填选项的存储位置，初始为空。
// 输出：供 FlagSet.Func 在每次遇到该选项时调用的赋值函数。
// 逻辑简述：首次只接受非空白原值。再次出现即拒绝，避免后一个值覆盖调用方原先选择的仓库或版本。
func singleAskValue(dst *string) func(string) error {
	return func(value string) error {
		if *dst != "" || strings.TrimSpace(value) == "" {
			return errAskUsage
		}
		*dst = value
		return nil
	}
}
