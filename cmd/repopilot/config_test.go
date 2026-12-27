package main

import (
	"slices"
	"testing"

	"xunznux.top/repopilot/internal/model"
)

func TestChatConfigFromEnv(t *testing.T) {
	t.Setenv("RP_CHAT_BASE_URL", " https://example.invalid/compatible-mode/v1/ ")
	t.Setenv("RP_CHAT_MODEL", " chat-alias\t")
	t.Setenv("RP_CHAT_KEY", " local-test\n")
	cfg, missing := chatConfigFromEnv()
	want := model.ChatConfig{
		BaseURL: "https://example.invalid/compatible-mode/v1/",
		ModelID: "chat-alias",
		APIKey:  "local-test",
	}
	if len(missing) != 0 || cfg != want {
		t.Fatal("三个 Chat 环境变量没有正确映射到对应字段")
	}

	// 同一进程内重新读取也要使用新配置，不能沿用上次读到的值。
	t.Setenv("RP_CHAT_BASE_URL", "")
	t.Setenv("RP_CHAT_MODEL", " \t\n")
	cfg, missing = chatConfigFromEnv()
	if !slices.Equal(missing, []string{"RP_CHAT_BASE_URL", "RP_CHAT_MODEL"}) {
		t.Fatal("应按顺序收集空值和纯空白项")
	}
	if cfg != (model.ChatConfig{}) {
		t.Fatal("缺少配置时不应返回含凭据的部分结果")
	}
}
