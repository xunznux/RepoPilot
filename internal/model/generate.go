package model

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"

	"xunznux.top/repopilot/internal/core"
)

// chatModel 只保存可复用的模型配置和 SDK 服务。本轮消息与工具策略随 Generate 传入。
type chatModel struct {
	modelID     string                       // 写入每次请求的模型名或别名，实际响应的模型 ID 可能不同。
	completions openai.ChatCompletionService // 绑定当前服务地址、凭据和 HTTP 客户端的 SDK 调用入口。
}

var _ core.Model = (*chatModel)(nil)

// Generate 通过 buildRequest → completions.New → fromResponse 完成一次非流式生成，工具调用交给上层处理。
func (m *chatModel) Generate(ctx context.Context, messages []core.Message, opts ...core.Option) (core.Message, error) {
	req, err := buildRequest(m.modelID, messages, opts...)
	if err != nil {
		// 输入有误时停止，避免把缺少消息或工具约束的请求发给模型。
		return core.Message{}, err
	}

	// 单次请求先设 30 秒上限。调用方提前取消或给出更短的期限时，沿用调用方的限制。
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// SDK 默认最多重试两次。重试要由上层按剩余预算决定，避免一次生成消耗多次额度。
	resp, err := m.completions.New(ctx, req, option.WithMaxRetries(0))
	if err != nil {
		return core.Message{}, &requestError{cause: err}
	}
	// HTTP 成功只说明收到了响应，候选编号和结束原因等协议约束仍需检查。
	return fromResponse(resp)
}

// requestError 保留错误链供 errors.Is/As 分类，展示时避免输出 URL、响应头或服务端原文。
type requestError struct {
	cause error // SDK 返回的原始错误，供调用方沿错误链判断原因，展示时只取安全摘要。
}

func (e *requestError) Error() string {
	if errors.Is(e.cause, context.Canceled) {
		return "模型请求已取消"
	}
	if errors.Is(e.cause, context.DeadlineExceeded) {
		return "模型请求超时"
	}
	if errors.Is(e.cause, errChatRedirect) {
		return errChatRedirect.Error()
	}
	if apiErr, ok := errors.AsType[*openai.Error](e.cause); ok {
		return fmt.Sprintf("模型请求失败（HTTP %d）", apiErr.StatusCode)
	}
	return "模型请求失败"
}

func (e *requestError) Unwrap() error { return e.cause }
