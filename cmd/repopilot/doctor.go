package main

import (
	"context"
	"errors"
	"strings"

	"xunznux.top/repopilot/internal/core"
)

// doctorReport 仅列出允许展示的字段，避免序列化模型回复正文、调用参数或配置。
type doctorReport struct {
	Status        string `json:"status"`
	ModelID       string `json:"model_id"`
	TextAvailable bool   `json:"text_available"`
}

// probeText 不传工具选项，验证普通对话能否正常结束，返回服务端实际报告的模型 ID。
func probeText(ctx context.Context, chat core.Model) (string, error) {
	reply, err := chat.Generate(ctx, []core.Message{{Role: core.RoleUser, Content: "请简短问好。"}})
	if err != nil {
		return "", err
	}
	// 助手可能先说一句话再请求工具。即使有正文，这也不满足纯文本探测的要求。
	if len(reply.ToolCalls) != 0 {
		return "", errors.New("未声明工具却收到了工具调用")
	}
	if reply.Role != core.RoleAssistant || strings.TrimSpace(reply.Content) == "" {
		return "", errors.New("缺少有效的助手正文")
	}
	meta := reply.ResponseMeta
	if meta == nil || strings.TrimSpace(meta.ModelID) == "" {
		return "", errors.New("缺少实际模型 ID")
	}
	// 适配器会保留截断的正文供上层判断。探测只接受正常结束，不回显未知的服务端字段。
	switch meta.FinishReason {
	case "stop":
		return meta.ModelID, nil
	case "length":
		return "", errors.New("回复因长度限制被截断")
	case "content_filter":
		return "", errors.New("回复受到内容过滤")
	default:
		return "", errors.New("回复未正常结束")
	}
}
