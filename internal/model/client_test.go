package model

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"xunznux.top/repopilot/internal/core"
)

func TestNewChatModelIsolation(t *testing.T) {
	// 模拟进程中已存在的其他 SDK 配置，两个实例都只能使用显式传入的参数。
	t.Setenv("OPENAI_API_KEY", "unused-test-value")
	t.Setenv("OPENAI_CUSTOM_HEADERS", "X-Unrelated: unexpected")

	newEndpoint := func(prefix, alias, key, actualID string) ChatConfig {
		var requests atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests.Add(1)
			if r.Method != http.MethodPost || r.URL.Path != prefix+"/chat/completions" {
				t.Errorf("%s 请求路径不符合配置", alias)
			}
			auth := r.Header.Values("Authorization")
			if len(auth) != 1 || auth[0] != "Bearer "+key || r.Header.Get("X-Unrelated") != "" {
				t.Errorf("%s 的认证信息或请求头未隔离", alias)
			}
			var body struct {
				Model string `json:"model"` // 本地服务收到的模型名，用于核对请求是否使用该实例的别名。
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Model != alias {
				t.Errorf("%s 收到的请求模型不匹配", alias)
			}
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"model":%q,"choices":[{"index":0,"finish_reason":"stop",
				"message":{"role":"assistant","content":"你好"}}]}`, actualID)
		}))
		t.Cleanup(func() {
			server.Close()
			if n := requests.Load(); n != 1 {
				t.Errorf("%s 应只在 Generate 时请求一次，实际 %d 次", alias, n)
			}
		})
		return ChatConfig{BaseURL: server.URL + prefix, ModelID: alias, APIKey: key}
	}

	a := newEndpoint("/v1", "alias-a", "local-a", "actual-a")
	b := newEndpoint("/compatible-mode/v1", "alias-b", "local-b", "actual-b")
	b.BaseURL += "/"
	t.Setenv("OPENAI_BASE_URL", a.BaseURL)

	// 先构造两个实例，再并发调用，防止第二次构造覆盖第一个实例的配置。
	first, err := NewChatModel(a)
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewChatModel(b)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for _, tc := range []struct {
		model core.Model // 使用独立配置发起请求的模型实例。
		want  string     // 对应服务应在响应中返回的实际模型 ID。
	}{{first, "actual-a"}, {second, "actual-b"}} {
		wg.Go(func() {
			got, err := tc.model.Generate(t.Context(), []core.Message{{Role: core.RoleUser, Content: "问好"}})
			if err != nil || got.ResponseMeta == nil || got.ResponseMeta.ModelID != tc.want || got.Content != "你好" {
				t.Errorf("未收到 %s 的预期回复，错误 %v", tc.want, err)
			}
		})
	}
	wg.Wait()
}

func TestNewChatModelInvalidConfig(t *testing.T) {
	const base = "https://example.invalid/v1"
	for _, tc := range []struct {
		name    string // 配置校验场景。
		baseURL string // 待校验的服务基地址。
		modelID string // 请求使用的模型名，覆盖空白输入。
		key     string // 模拟鉴权值，用于检查空白字符和错误回显。
	}{
		{"空地址", "  ", "model", "local-test"},
		{"相对地址", "/v1", "model", "local-test"},
		{"缺少主机", "https:///v1", "model", "local-test"},
		{"非 HTTP 协议", "file://example.invalid/v1", "model", "local-test"},
		{"解析失败", base + "/private-detail%zz", "model", "local-test"},
		{"内嵌凭据", "https://user:private-detail@example.invalid", "model", "local-test"},
		{"查询参数", base + "?key=private-detail", "model", "local-test"},
		{"片段", base + "#private-detail", "model", "local-test"},
		{"重复接口路径", base + "/chat/completions/", "model", "local-test"},
		{"空模型名", base, " \t", "local-test"},
		{"空凭据", base, "model", "  "},
		{"凭据含换行", base, "model", "private-detail\ninvalid"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, err := NewChatModel(ChatConfig{BaseURL: tc.baseURL, ModelID: tc.modelID, APIKey: tc.key})
			if m != nil || !errors.Is(err, ErrInvalidChatConfig) {
				t.Fatal("无效配置应返回 nil 模型和可识别的配置错误")
			}
			if strings.Contains(err.Error(), "private-detail") || strings.Contains(err.Error(), "local-test") {
				t.Error("配置错误不应回显输入值")
			}
		})
	}
}

func TestNewChatModelRejectsRedirect(t *testing.T) {
	m := testChatModel(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Error("请求被转发到了未配置的路径")
			return
		}
		// 307 会保留原 POST 请求及正文。同一主机换路径也不能转发。
		http.Redirect(w, r, "/another-service", http.StatusTemporaryRedirect)
	})
	_, err := m.Generate(t.Context(), []core.Message{{Role: core.RoleUser, Content: "问好"}})
	if !errors.Is(err, errChatRedirect) || strings.Contains(err.Error(), "another-service") {
		t.Fatal("应拒绝重定向，且错误不应暴露目标地址")
	}
}
