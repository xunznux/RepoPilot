package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDoctorMissingConfig(t *testing.T) {
	// 即使进程已有其他 SDK 的配置，doctor 也必须报告缺失的 RepoPilot 变量。
	t.Setenv("OPENAI_API_KEY", "unrelated-test")
	t.Setenv("OPENAI_BASE_URL", "https://example.invalid")
	t.Setenv("OPENAI_MODEL", "unrelated-model")
	for _, tc := range []struct {
		name, baseURL, modelID, key, want string
	}{
		{"全部为空", "", "", "", "缺少 RP_CHAT_BASE_URL、RP_CHAT_MODEL、RP_CHAT_KEY\n"},
		{"地址与凭据为空白", "\t", "local-model", " \n", "缺少 RP_CHAT_BASE_URL、RP_CHAT_KEY\n"},
		{"优先报告缺项", "bad%zz", "", "local-test", "缺少 RP_CHAT_MODEL\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("RP_CHAT_BASE_URL", tc.baseURL)
			t.Setenv("RP_CHAT_MODEL", tc.modelID)
			t.Setenv("RP_CHAT_KEY", tc.key)
			var stderr bytes.Buffer
			if code := run([]string{"doctor"}, &stderr); code != 2 || stderr.String() != tc.want {
				t.Fatal("应以退出码 2 结束，且只提示缺失的变量名")
			}
		})
	}
}

func TestDoctorInvalidConfig(t *testing.T) {
	t.Setenv("RP_CHAT_BASE_URL", "https://example.invalid/private-detail%zz")
	t.Setenv("RP_CHAT_MODEL", "private-model")
	t.Setenv("RP_CHAT_KEY", "private-key")
	var stderr bytes.Buffer
	code := run([]string{"doctor"}, &stderr)
	if code != 2 || !strings.Contains(stderr.String(), "BaseURL") || strings.Contains(stderr.String(), "private") {
		t.Fatal("变量齐全但地址非法时应返回脱敏的配置错误")
	}
}

func TestDoctorConfigOnly(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("配置检查不应发送模型请求")
	}))
	defer server.Close()
	t.Setenv("RP_CHAT_BASE_URL", server.URL+"/v1")
	t.Setenv("RP_CHAT_MODEL", "chat-alias")
	t.Setenv("RP_CHAT_KEY", "local-test")
	var stderr bytes.Buffer
	code := run([]string{"doctor"}, &stderr)
	if code != 4 || stderr.String() != "Chat 配置检查通过，尚未执行模型探测\n" {
		t.Fatal("尚未探测模型时应明确报告部分完成")
	}
}

func TestRunInvalidArgs(t *testing.T) {
	for _, args := range [][]string{nil, {"unknown"}, {"doctor", "unexpected"}} {
		var stderr bytes.Buffer
		if code := run(args, &stderr); code != 2 || stderr.String() != "用法：repopilot doctor\n" {
			t.Fatal("命令行参数无效时应仅显示用法")
		}
	}
}
