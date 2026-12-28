package main

import (
	"os"
	"strings"

	"xunznux.top/repopilot/internal/model"
)

// chatConfigFromEnv 按声明顺序收集所有缺失的变量名。格式校验交给 model.NewChatModel。
func chatConfigFromEnv() (model.ChatConfig, []string) {
	var missing []string
	required := func(name string) string {
		// 未设置、空串和纯空白都表示缺失，不回退到其他服务的环境变量。
		value := strings.TrimSpace(os.Getenv(name))
		if value == "" {
			missing = append(missing, name)
		}
		return value
	}

	cfg := model.ChatConfig{
		BaseURL: required("RP_CHAT_BASE_URL"),
		ModelID: required("RP_CHAT_MODEL"),
		APIKey:  required("RP_CHAT_KEY"),
	}
	if len(missing) > 0 {
		// 丢弃可能含有凭据的半份配置，调用方只需展示缺失项。
		return model.ChatConfig{}, missing
	}
	return cfg, nil
}
