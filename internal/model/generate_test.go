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

	"xunznux.top/repopilot/internal/core"
)

func testChatModel(t *testing.T, handler http.HandlerFunc) core.Model {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	m, err := NewChatModel(ChatConfig{
		BaseURL: server.URL + "/v1",
		ModelID: "chat-alias",
		APIKey:  "local-test",
	})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func checkChatRequest(t *testing.T, r *http.Request, want map[string]any) {
	t.Helper()
	if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" {
		t.Error("未按预期请求 POST /v1/chat/completions")
	}
	var body map[string]any
	decoder := json.NewDecoder(r.Body)
	// 保留 Schema 约束的数字类型，与离线序列化测试使用同一份预期。
	decoder.UseNumber()
	if err := decoder.Decode(&body); err != nil {
		t.Errorf("解码请求失败：%v", err)
		return
	}
	// 只报告有差异的字段，避免把对话正文写进测试日志。
	for key, expected := range want {
		if actual, ok := body[key]; !ok || !reflect.DeepEqual(actual, expected) {
			t.Errorf("HTTP 请求字段 %s 缺失或与预期不符", key)
		}
	}
	for key := range body {
		if _, ok := want[key]; !ok {
			t.Errorf("HTTP 请求多发了字段 %s", key)
		}
	}
}

func TestGenerateText(t *testing.T) {
	m := testChatModel(t, func(w http.ResponseWriter, r *http.Request) {
		checkChatRequest(t, r, map[string]any{
			"model":    "chat-alias",
			"messages": []any{map[string]any{"role": "user", "content": "请简短问好。"}},
		})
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

func TestGenerateNamedTool(t *testing.T) {
	for _, tc := range []struct {
		name    string // 按名调用的响应校验场景。
		call    string // 放进 tool_calls 数组的一项 JSON，模拟服务端返回的调用。
		wantErr bool   // 为真时应拒绝整条消息并返回 errInvalidResponse。
	}{
		{
			name: "按名请求并保留服务端调用 ID 和实参",
			call: `{"id":"call_007","type":"function","function":{"name":"list_tree","arguments":"{\"path\":\".\"}"}}`,
		},
		{
			name:    "缺少调用 ID",
			call:    `{"type":"function","function":{"name":"list_tree","arguments":"{\"path\":\".\"}"}}`,
			wantErr: true,
		},
		{
			name:    "外层响应完整但实参被截断",
			call:    `{"id":"call_007","type":"function","function":{"name":"list_tree","arguments":"{\"path\":"}}`,
			wantErr: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := testChatModel(t, func(w http.ResponseWriter, r *http.Request) {
				// 只看返回的函数名无法区分按名强制与 required，必须核对实际收到的请求。
				checkChatRequest(t, r, wantListTreeRequest("chat-alias"))
				w.Header().Set("Content-Type", "application/json")
				io.WriteString(w, `{"model":"chat-v1","choices":[{
					"index":0,"finish_reason":"tool_calls",
					"message":{"role":"assistant","content":null,"tool_calls":[`+tc.call+`]}
				}]}`)
			})
			got, err := m.Generate(t.Context(),
				[]core.Message{{Role: core.RoleUser, Content: "请查询仓库根目录。"}},
				core.WithTools([]core.ToolSpec{testListTreeSpec()}),
				core.WithToolChoice(core.ToolChoiceForced, "list_tree"),
			)
			if tc.wantErr {
				if !errors.Is(err, core.ErrInvalidModelResponse) || !reflect.DeepEqual(got, core.Message{}) {
					t.Fatalf("应拒绝整条消息并返回响应校验错误，得到 %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			want := core.Message{
				Role: core.RoleAssistant,
				ToolCalls: []core.ToolCall{{
					ID:       "call_007",
					Function: core.FunctionCall{Name: "list_tree", Arguments: json.RawMessage(`{"path":"."}`)},
				}},
				ResponseMeta: &core.ResponseMeta{ModelID: "chat-v1", FinishReason: "tool_calls"},
			}
			if !reflect.DeepEqual(got, want) {
				t.Error("返回的助手角色、工具调用或响应元数据与预期不符")
			}
		})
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
		name        string // 模型请求失败的场景。
		status      int    // 模拟 HTTP 状态码，429 表示限流，200 仍需校验响应格式和内容。
		contentType string // 响应媒体类型，使用 application/json 或故意设置的异常类型。
		body        string // 本地服务返回的正文，错误信息不得回显其中的敏感内容。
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
