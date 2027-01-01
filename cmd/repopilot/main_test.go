package main

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestDoctorMissingConfig(t *testing.T) {
	// 即使进程已有其他 SDK 的配置，doctor 也必须报告缺失的 RepoPilot 变量。
	t.Setenv("OPENAI_API_KEY", "unrelated-test")
	t.Setenv("OPENAI_BASE_URL", "https://example.invalid")
	t.Setenv("OPENAI_MODEL", "unrelated-model")
	for _, tc := range []struct {
		name    string // 缺少配置项的测试场景。
		baseURL string // 模拟的模型服务地址。
		modelID string // 模拟的模型名或别名。
		key     string // 测试用凭据占位值，用于检查空串或空白字符。
		want    string // 应按顺序列出缺失变量名的完整提示。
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
			if code := runCLI(t.Context(), []string{"doctor"}, io.Discard, &stderr); code != 2 || stderr.String() != tc.want {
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
	code := runCLI(t.Context(), []string{"doctor"}, io.Discard, &stderr)
	if code != 2 || !strings.Contains(stderr.String(), "BaseURL") || strings.Contains(stderr.String(), "private") {
		t.Fatal("变量齐全但地址非法时应返回脱敏的配置错误")
	}
}

func TestRunInvalidArgs(t *testing.T) {
	for _, args := range [][]string{nil, {"unknown"}, {"doctor", "unexpected"}} {
		var stderr bytes.Buffer
		want := "用法：repopilot doctor\n"
		if len(args) == 0 || args[0] != "doctor" {
			want += errAskUsage.Error() + "\n"
		}
		if code := runCLI(t.Context(), args, io.Discard, &stderr); code != 2 || stderr.String() != want {
			t.Fatal("命令行参数无效时应仅显示用法")
		}
	}
}
