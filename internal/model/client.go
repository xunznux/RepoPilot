package model

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"

	"xunznux.top/repopilot/internal/core"
)

// ChatConfig 由装配层提供，每个模型实例使用独立配置。不要记录整份配置。
type ChatConfig struct {
	BaseURL string // 可信的兼容服务基地址，SDK 会追加 /chat/completions。
	ModelID string // 请求使用的模型名或别名，实际返回的 ID 见 ResponseMeta。
	APIKey  string `json:"-"` // 仅供当前模型服务鉴权，禁止记录或序列化到 JSON。
}

// ErrInvalidChatConfig 表示客户端配置有误，尚未访问模型服务。
var ErrInvalidChatConfig = errors.New("聊天模型配置无效")

var errChatRedirect = errors.New("模型请求不跟随重定向，请检查基地址")

// NewChatModel 按显式配置创建可复用的非流式模型。构造时不读取环境变量，也不发送请求。
func NewChatModel(cfg ChatConfig) (core.Model, error) {
	cfg.BaseURL = strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	cfg.ModelID = strings.TrimSpace(cfg.ModelID)
	cfg.APIKey = strings.TrimSpace(cfg.APIKey)

	// URL 解析错误可能包含原始输入，只返回字段名和修正提示。
	base, err := url.Parse(cfg.BaseURL)
	if err != nil || (base.Scheme != "https" && base.Scheme != "http") || base.Hostname() == "" ||
		base.User != nil || base.RawQuery != "" || base.ForceQuery || base.Fragment != "" {
		return nil, fmt.Errorf("%w：BaseURL 需要不含凭据、查询参数和片段的 HTTP(S) 基地址", ErrInvalidChatConfig)
	}
	if strings.HasSuffix(base.Path, "/chat/completions") {
		return nil, fmt.Errorf("%w：BaseURL 请去掉末尾的 /chat/completions", ErrInvalidChatConfig)
	}
	if cfg.ModelID == "" {
		return nil, fmt.Errorf("%w：%w", ErrInvalidChatConfig, errEmptyModelID)
	}
	if cfg.APIKey == "" || strings.ContainsAny(cfg.APIKey, " \t\r\n") {
		return nil, fmt.Errorf("%w：APIKey 不能为空或包含空白字符", ErrInvalidChatConfig)
	}

	// 同一主机的不同路径也可能属于不同服务，禁止重定向转发凭据和消息。
	client := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return errChatRedirect },
	}
	// 直接创建所需的服务，避免 SDK 顶层客户端自动加载 OPENAI_* 配置和附加请求头。
	return &chatModel{
		modelID: cfg.ModelID,
		completions: openai.NewChatCompletionService(
			option.WithBaseURL(cfg.BaseURL),
			option.WithAPIKey(cfg.APIKey),
			option.WithHTTPClient(client),
		),
	}, nil
}
