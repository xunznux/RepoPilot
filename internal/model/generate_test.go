package model

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"

	"xunznux.top/repopilot/internal/core"
)

func testChatModel(t *testing.T, handler http.HandlerFunc) *chatModel {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	// 只创建 Chat Completions 服务，显式指向本地测试地址，不继承开发机的 OpenAI 配置。
	return &chatModel{
		modelID: "chat-alias",
		completions: openai.NewChatCompletionService(
			option.WithBaseURL(server.URL+"/v1"),
			option.WithHTTPClient(server.Client()),
			option.WithAPIKey("local-test"),
		),
	}
}

func TestGenerateText(t *testing.T) {
	m := testChatModel(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" {
			t.Error("未按预期请求 POST /v1/chat/completions")
		}
		want := map[string]any{
			"model":    "chat-alias",
			"messages": []any{map[string]any{"role": "user", "content": "请简短问好。"}},
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || !reflect.DeepEqual(body, want) {
			t.Error("普通文本请求应只包含指定的模型和历史消息")
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{
			"model":"chat-v1",
			"choices":[{"index":0,"finish_reason":"stop","message":{"role":"assistant","content":"你好！"}}],
			"usage":{"prompt_tokens":6,"completion_tokens":2,"total_tokens":8}
		}`)
	})

	got, err := m.Generate(t.Context(), []core.Message{{Role: core.RoleUser, Content: "请简短问好。"}})
	if err != nil {
		t.Fatal(err)
	}
	// 请求别名和实际模型 ID 可能不同，排查服务端路由时需要后者。
	want := core.Message{
		Role: core.RoleAssistant, Content: "你好！",
		ResponseMeta: &core.ResponseMeta{
			ModelID: "chat-v1", FinishReason: "stop",
			Usage: &core.TokenUsage{PromptTokens: 6, CompletionTokens: 2, TotalTokens: 8},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("助手消息或响应信息不匹配，得到 %+v，元数据 %+v", got, got.ResponseMeta)
	}
}

func TestGenerateBeforeSend(t *testing.T) {
	m := testChatModel(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("选项无效或上下文已过期时不应发送请求")
	})
	messages := []core.Message{{Role: core.RoleUser, Content: "查询目录"}}
	got, err := m.Generate(t.Context(), messages, core.WithToolChoice(core.ToolChoiceForced, "list_tree"))
	if !errors.Is(err, core.ErrInvalidModelOptions) || !reflect.DeepEqual(got, core.Message{}) {
		t.Fatalf("未声明候选工具时应返回消息零值和选项错误，得到 %v", err)
	}

	ctx, cancel := context.WithDeadline(t.Context(), time.Unix(0, 0))
	defer cancel()
	got, err = m.Generate(ctx, messages)
	if !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "超时") || !reflect.DeepEqual(got, core.Message{}) {
		t.Fatalf("应保留上游超时原因，得到 %v", err)
	}
}

func TestGenerateFailures(t *testing.T) {
	for _, tc := range []struct {
		name        string
		status      int
		contentType string
		body        string
	}{
		{"限流不自动重试", http.StatusTooManyRequests, "application/json", `{"error":{"message":"private-detail"}}`},
		{"响应头不回显", http.StatusOK, "text/private-detail", "private-detail"},
		{"成功响应缺少候选", http.StatusOK, "application/json", `{"model":"chat-v1","choices":[]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requests atomic.Int32
			m := testChatModel(t, func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				w.Header().Set("Content-Type", tc.contentType)
				w.WriteHeader(tc.status)
				io.WriteString(w, tc.body)
			})
			got, err := m.Generate(t.Context(), []core.Message{{Role: core.RoleUser, Content: "问好"}})
			if err == nil || !reflect.DeepEqual(got, core.Message{}) || requests.Load() != 1 {
				t.Fatalf("期望一次请求后返回消息零值及错误，请求次数 %d，错误 %v", requests.Load(), err)
			}
			if strings.Contains(err.Error(), "private-detail") {
				t.Error("错误信息泄露了服务端返回的内容")
			}
			switch {
			case tc.status == http.StatusTooManyRequests:
				apiErr, ok := errors.AsType[*openai.Error](err)
				if !ok || apiErr.StatusCode != tc.status || !strings.Contains(err.Error(), "429") {
					t.Errorf("应保留可识别的限流错误和状态码，得到 %v", err)
				}
			case tc.contentType != "application/json":
				if _, ok := errors.AsType[*requestError](err); !ok {
					t.Errorf("应返回 SDK 请求错误，得到 %v", err)
				}
			default:
				if !errors.Is(err, errInvalidResponse) {
					t.Errorf("应保留响应校验错误，得到 %v", err)
				}
			}
		})
	}
}

func TestGenerateCancelInFlight(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	m := testChatModel(t, func(w http.ResponseWriter, r *http.Request) {
		// 等请求到达并读完正文再取消，确保测到的是在途 HTTP 请求。
		io.Copy(io.Discard, r.Body)
		cancel()
		select {
		case <-r.Context().Done():
		case <-time.After(3 * time.Second):
			t.Error("服务端未观察到请求取消")
		}
	})
	got, err := m.Generate(ctx, []core.Message{{Role: core.RoleUser, Content: "问好"}})
	if !errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), "取消") || !reflect.DeepEqual(got, core.Message{}) {
		t.Fatalf("应返回消息零值和可识别的取消错误，得到 %v", err)
	}
}
