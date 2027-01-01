package main

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"xunznux.top/repopilot/internal/core"
	"xunznux.top/repopilot/internal/model"
	"xunznux.top/repopilot/internal/runtime/native"
	"xunznux.top/repopilot/internal/source/github"
	"xunznux.top/repopilot/internal/tools"
)

// errAskInvalidInput 归类命令参数和本地清单错误，保留原始原因，供命令层与运行中故障区分。
var errAskInvalidInput = errors.New("ask 输入无效")

// executeAsk 校验命令行参数，装配依赖并启动一次查证。启动前失败返回空回答，启动后保留回答和错误。
//
//	prepareAsk → chatConfigFromEnv → model.NewChatModel   选定仓库版本，检查配置
//	registerAskTools → native.NewRuntime                  先注册，再保存工具声明
//	Runtime.Run → 返回 Answer 和 error                    仅在运行阶段访问外部服务
func executeAsk(ctx context.Context, dir string, args []string) (core.Answer, error) {
	input, err := prepareAsk(dir, args)
	if err != nil {
		// 仓库与版本必须命中同一条锁记录。失败时不创建客户端，也不让配置错误覆盖输入原因。
		return core.Answer{}, fmt.Errorf("%w：%w", errAskInvalidInput, err)
	}
	cfg, missing := chatConfigFromEnv()
	if len(missing) > 0 {
		// 只提示缺失的配置名，不打印含凭据的配置。
		return core.Answer{}, fmt.Errorf("%w：缺少 %s", model.ErrInvalidChatConfig, strings.Join(missing, "、"))
	}
	// 构造客户端只校验本地配置。doctor 的两次协议探测不属于这次提问。
	chat, err := model.NewChatModel(cfg)
	if err != nil {
		return core.Answer{}, err
	}

	registry := tools.NewRegistry()
	if err := registerAskTools(registry, input.locked); err != nil {
		// 注册失败应立即停止，避免把装配故障误报成正常缺证。
		return core.Answer{}, err
	}
	// NewRuntime 在构造时复制声明。先注册再取快照，确保模型看到的工具与实际查表一致。
	askRuntime, err := native.NewRuntime(chat, registry)
	if err != nil {
		return core.Answer{}, err
	}
	// 只传本次问题和任务范围。运行中即使失败，回答仍可能带有运行编号、停止原因和已取得的证据定位。
	return askRuntime.Run(ctx, core.Request{Question: input.question, Scope: input.scope})
}

// registerAskTools
// 输入：待装配的注册表和从已校验清单选出的单条仓库记录。
// 输出：注册成功返回 nil，失败保留注册表的错误类别。构造期间不访问 GitHub。
// 逻辑简述：读取器和工具分别从同一锁记录复制权限上限。绑定读取方法，实际调用时再由工具检查任务范围。
// case：锁记录允许 compose/ 和 schema/，任务只允许 compose/ 时，列根目录只能展示实际返回的 compose/。
func registerAskTools(registry *tools.Registry, locked github.Repository) error {
	reader := github.NewTreeReader([]github.Repository{locked})
	// Allow 限制读取，IndexInclude 只限制入库。上限不能取自可独立修改的任务 Scope。
	readLimit := core.Repo{Name: locked.Repo, SHA: locked.SHA, Allow: locked.Allow}
	// 方法值绑定当前读取器，同一次提问内的多次查询共用它的目录缓存和限流状态。
	return registry.Register(tools.NewListTree([]core.Repo{readLimit}, reader.ReadDir))
}
