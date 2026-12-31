package core

import "context"

// Runtime 负责一次完整任务。即使运行失败，调用方仍应读取 Answer 中的运行编号和停止原因。
type Runtime interface {
	// Run 从本次请求开始执行，任务内可多次调用 Model.Generate。
	Run(ctx context.Context, req Request) (Answer, error)
}

// Request 是应用为一次 ask 准备的输入。可指定运行编号，不能预填工具历史或证据。
type Request struct {
	RunID    string // 可信调用方分配的运行编号，留空时由运行时生成，不作为授权凭据。
	Question string // 非空问题原文，由运行时构造成唯一的初始 user 消息。
	Scope    Scope  // 应用已按锁清单校验的单仓范围，包含锁定提交和本次可读路径。
}
