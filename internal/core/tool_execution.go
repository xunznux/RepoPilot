package core

import (
	"context"
	"encoding/json"
	"time"
)

// Tool 提供工具声明和一次执行的入口。调用方按名称选择工具，保留调用 ID 用于关联结果。
type Tool interface {
	// Spec 返回可交给 WithTools 的声明。注册后名称应保持稳定，参数定义按只读共享。
	Spec() ToolSpec

	// Execute 接收应用绑定的范围和本次调用的原始 JSON 对象，两者均只读。
	// 实参不可信，访问数据前须校验参数和权限。外部调用应传递 ctx 并响应取消。
	Execute(ctx context.Context, scope Scope, args json.RawMessage) (ToolResult, error)
}

// ToolResult 记录一次工具执行的结果。即使 error 为 nil，也要检查 Code，
// 例如 BAD_ARGS 表示需要修正实参。调用 ID 和消息角色由外层回填。
type ToolResult struct {
	// Code 记录执行状态。list_tree 用 OK 表示有可见项，EMPTY 表示完整查询后无可见项，
	// BAD_ARGS 表示参数需修正，FORBIDDEN 表示越权并终止，TIMEOUT 表示读取超时，
	// RATE_LIMITED 表示数据源限流，UNAVAILABLE 表示其他不可用或结果不完整且无法确认可见项。
	Code       string
	Summary    string        // 面向模型的结果摘要或修正提示。目录名保存在 Evidence 中。
	Retryable  bool          // 是否可重试，实际重试仍受调用方预算约束。
	Truncated  bool          // 为真时结果不完整，不能据此断言未返回的条目不存在。
	RetryAfter time.Duration `json:"-"` // RATE_LIMITED 的最短等待时长，零值使用本地退避。仅供调度，不发给模型。
	Evidence   []Evidence    // 本次执行取得的可引用依据。list_tree 成功时返回一条目录证据。
}
