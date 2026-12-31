package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"xunznux.top/repopilot/internal/core"
	"xunznux.top/repopilot/internal/source/github"
	"xunznux.top/repopilot/internal/tools"
)

// doctorReport 仅列出允许展示的字段，避免序列化模型回复正文、调用参数或配置。
type doctorReport struct {
	Status               string            `json:"status"`                // 仅在清单与两项探测均通过时输出 "ok"，失败时不生成报告。
	Repos                []github.Revision `json:"repos"`                 // 按清单顺序列出的仓库名和锁定提交，不含授权路径。
	ModelID              string            `json:"model_id"`              // 普通文本探测时服务端实际返回的模型 ID。
	TextAvailable        bool              `json:"text_available"`        // 为 true 表示模型正常结束并返回了不含工具调用的有效正文。
	ToolModelID          string            `json:"tool_model_id"`         // 按名调用探测时返回的模型 ID，可能与文本探测不同。
	NamedToolAvailable   bool              `json:"named_tool_available"`  // 为 true 表示模型按要求请求了 list_tree，尚未验证实际执行。
	DisabledCapabilities []string          `json:"disabled_capabilities"` // doctor 当前列出 "tool_execution"，表示探测期间不执行工具。
}

// probeChat 复用同一个客户端，分别用独立的消息历史验证文本和按名调用。
func probeChat(ctx context.Context, chat core.Model) (doctorReport, error) {
	textModelID, err := probeText(ctx, chat)
	if err != nil {
		return doctorReport{}, fmt.Errorf("普通文本探测失败：%w", err)
	}
	toolModelID, err := probeNamedTool(ctx, chat)
	if err != nil {
		return doctorReport{}, fmt.Errorf("普通文本探测通过，按名调用 list_tree 探测失败：%w", err)
	}
	// 网关可能将同一别名路由到不同模型，分别报告两次的实际 ID。
	return doctorReport{
		ModelID:            textModelID,
		TextAvailable:      true,
		ToolModelID:        toolModelID,
		NamedToolAvailable: true,
	}, nil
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

// probeNamedTool 只检查服务端返回的调用请求，不执行工具，也不回填结果。
func probeNamedTool(ctx context.Context, chat core.Model) (string, error) {
	listTree := tools.ListTreeSpec()
	// 仅声明一个工具时 required 也可能得到相同回复，必须显式点名才能探测该能力。
	reply, err := chat.Generate(ctx,
		[]core.Message{{Role: core.RoleUser, Content: "请查询仓库根目录。"}},
		core.WithTools([]core.ToolSpec{listTree}),
		core.WithToolChoice(core.ToolChoiceForced, listTree.Name),
	)
	if err != nil {
		return "", err
	}
	if reply.Role != core.RoleAssistant || len(reply.ToolCalls) == 0 {
		return "", errors.New("未收到助手的工具调用")
	}
	meta := reply.ResponseMeta
	if meta == nil || strings.TrimSpace(meta.ModelID) == "" {
		return "", errors.New("缺少实际模型 ID")
	}
	if meta.FinishReason != "tool_calls" {
		return "", errors.New("未以 tool_calls 正常结束")
	}

	// 点名限定了函数名，仍可能返回多次调用。每项都要通过，错误只报告位置和原因。
	for i, call := range reply.ToolCalls {
		if call.Function.Name != listTree.Name {
			return "", fmt.Errorf("tool_calls[%d] 未调用指定函数", i)
		}
		if strings.TrimSpace(call.ID) == "" {
			return "", fmt.Errorf("tool_calls[%d] 缺少调用 ID", i)
		}
		// D01 只验证参数能解成对象。JSON null 也能解码到 map，须额外排除。
		// path 约束和访问权限由 D02 在执行前检查。
		var args map[string]json.RawMessage
		if err := json.Unmarshal(call.Function.Arguments, &args); err != nil || args == nil {
			return "", fmt.Errorf("tool_calls[%d] 参数无法解码为 JSON 对象", i)
		}
	}
	return meta.ModelID, nil
}
