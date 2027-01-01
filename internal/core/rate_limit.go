package core

import "time"

// RateLimitError 让数据源向工具报告限流，不需要工具依赖 HTTP 协议或具体服务商。
// 同一错误可能由多个读取者共享，接收方只读并单独复制等待时长。
type RateLimitError struct {
	RetryAfter time.Duration // 上游要求的最短等待时长。零表示没有额外等待要求。
	Cause      error         // 数据源本地错误类别，供 errors.Is 查询，不携带响应正文或请求参数。
}

// Error
// 输入：无显式参数。
// 输出：不包含上游响应内容的固定摘要。
// 逻辑简述：等待时长通过字段传递，调用方无需解析错误文本。
func (e *RateLimitError) Error() string { return "数据源请求受到限流" }

// Unwrap
// 输入：无显式参数。
// 输出：数据源原有的限流错误。
// 逻辑简述：让读取器的调用方仍可用 errors.Is 判断原始类别。
func (e *RateLimitError) Unwrap() error { return e.Cause }
