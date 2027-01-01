package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"xunznux.top/repopilot/internal/core"
)

// 使用独立于项目清单的版本和排列顺序，验证报告确实来自当前目录。
const doctorLock = `{"schema_version":1,"repos":[
	{"repo":"https://github.com/Tencent/WeKnora","sha":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","allow":["private/"]},
	{"repo":"cloudwego/eino","sha":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","allow":["private/"],"index_include":[]}
]}`

func setupDoctorServer(t *testing.T, handler http.HandlerFunc) {
	t.Helper()
	t.Chdir(t.TempDir())
	if err := os.WriteFile("repos.lock", []byte(doctorLock), 0600); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	t.Setenv("RP_CHAT_BASE_URL", server.URL+"/compatible/v1")
	t.Setenv("RP_CHAT_MODEL", "chat-alias")
	t.Setenv("RP_CHAT_KEY", "private-test-key")
}

func TestDoctorInvalidLock(t *testing.T) {
	for _, tc := range []struct {
		name string // 清单异常场景。
		data string // 写入 repos.lock 的测试内容，空串表示移除文件。
		hint string // 标准错误流中必须出现的脱敏提示。
	}{
		{"缺失", "", "找不到"},
		{"损坏", `{"private-detail":`, "JSON"},
		{"第二个版本无效", strings.Replace(doctorLock, strings.Repeat("b", 40), "private-ref", 1), "sha"},
		{"第二个仓库授权重叠", strings.Replace(doctorLock, `["private/"],"index_include"`, `["private/x/","private/"],"index_include"`, 1), "repos[1].allow[0]"},
		{"索引越权", strings.Replace(doctorLock, "[]", `["other/"]`, 1), "index_include"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setupDoctorServer(t, func(http.ResponseWriter, *http.Request) {
				t.Error("清单校验失败时不应请求模型")
			})
			if tc.data == "" {
				if err := os.Remove("repos.lock"); err != nil {
					t.Fatal(err)
				}
			} else if err := os.WriteFile("repos.lock", []byte(tc.data), 0600); err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			code := runCLI(t.Context(), []string{"doctor"}, &stdout, &stderr)
			if code != 2 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "repos.lock") ||
				!strings.Contains(stderr.String(), tc.hint) || strings.Contains(stderr.String(), "private") {
				t.Fatal("无效清单应退出 2，只提示文件名和脱敏原因")
			}
		})
	}
}

const doctorTextReply = `{"model":"chat-v1","choices":[{"index":0,"finish_reason":"stop",
	"message":{"role":"assistant","content":"private-reply"}}]}`

const doctorToolCall = `{"id":"private-id","type":"function",
	"function":{"name":"list_tree","arguments":"{\"path\":\".\"}"}}`

func doctorToolReply(calls string) string {
	return `{"model":"tool-v1","choices":[{"index":0,"finish_reason":"tool_calls",
		"message":{"role":"assistant","content":null,"tool_calls":[` + calls + `]}}]}`
}

// 用独立的请求预期检查两次探测，防止客户端把第一次的消息或回复带入第二次。
func setupDoctorProbes(t *testing.T, toolStatus int, toolReply string) {
	t.Helper()
	const textRequest = `{"model":"chat-alias","messages":[{"role":"user","content":"请简短问好。"}]}`
	const toolRequest = `{
		"model":"chat-alias",
		"messages":[{"role":"user","content":"请查询仓库根目录。"}],
		"tools":[{"type":"function","function":{
			"name":"list_tree","description":"列出当前授权仓库中指定目录的直接子项，根目录使用点号。",
			"parameters":{"type":"object","properties":{"path":{"type":"string","minLength":1}},
				"required":["path"],"additionalProperties":false}
		}}],
		"tool_choice":{"type":"function","function":{"name":"list_tree"}}
	}`
	var requests atomic.Int32
	t.Cleanup(func() {
		if n := requests.Load(); n != 2 {
			t.Errorf("应分别探测文本和按名调用各一次，实际收到 %d 次请求", n)
		}
	})
	setupDoctorServer(t, func(w http.ResponseWriter, r *http.Request) {
		n := requests.Add(1)
		if r.Method != http.MethodPost || r.URL.Path != "/compatible/v1/chat/completions" ||
			r.Header.Get("Authorization") != "Bearer private-test-key" {
			t.Error("请求路径、方法或认证未使用预期配置")
		}
		expected, status, reply := textRequest, http.StatusOK, doctorTextReply
		if n == 2 {
			expected, status, reply = toolRequest, toolStatus, toolReply
		}
		// 只看回复无法发现指定函数对象退化成 "required"，须核对整个请求。
		var body, want map[string]any
		if err := json.Unmarshal([]byte(expected), &want); err != nil {
			t.Error(err)
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || !reflect.DeepEqual(body, want) {
			t.Errorf("第 %d 次探测的请求字段不符", n)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		io.WriteString(w, reply)
	})
}

func TestDoctorTextAndNamedTool(t *testing.T) {
	setupDoctorProbes(t, http.StatusOK, doctorToolReply(doctorToolCall))
	var stdout, stderr bytes.Buffer
	code := runCLI(t.Context(), []string{"doctor"}, &stdout, &stderr)
	if code != 0 || !strings.Contains(stderr.String(), "仓库清单") {
		t.Fatal("清单和两项模型探测都通过时应退出 0")
	}
	// 同一别名的两次响应可以有不同 ID，报告不能把两项能力都归给第一次返回的模型。
	want := map[string]any{
		"status": "ok", "model_id": "chat-v1", "text_available": true,
		"tool_model_id": "tool-v1", "named_tool_available": true,
		"repos": []any{
			map[string]any{"repo": "Tencent/WeKnora", "sha": strings.Repeat("a", 40)},
			map[string]any{"repo": "cloudwego/eino", "sha": strings.Repeat("b", 40)},
		},
		"disabled_capabilities": []any{"tool_execution"},
	}
	var got map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil || !reflect.DeepEqual(got, want) ||
		strings.Contains(stderr.String(), "private") {
		t.Fatal("输出应仅含脱敏的探测结果和进度提示")
	}
}

func TestDoctorNamedToolFailures(t *testing.T) {
	const wrongName = `{"id":"private-other","type":"function","function":{"name":"private-name","arguments":"{}"}}`
	for _, tc := range []struct {
		name   string // 按名调用探测的失败场景。
		status int    // 第二次请求的 HTTP 状态，200 用于测试响应内容，400 模拟服务拒绝。
		body   string // 模型服务返回的模拟响应体。
		hint   string // 标准错误流中用于定位失败原因的片段。
	}{
		{"只回普通文本", 200, doctorTextReply, "未收到助手的工具调用"},
		{"调用错误函数", 200, doctorToolReply(wrongName), "未调用指定函数"},
		{"第一项正确但第二项错误", 200, doctorToolReply(doctorToolCall + "," + wrongName), "tool_calls[1]"},
		{"缺少调用 ID", 200, doctorToolReply(`{"type":"function","function":{"name":"list_tree","arguments":"{}"}}`), "ID"},
		{"参数截断", 200, doctorToolReply(`{"id":"private-id","type":"function",
			"function":{"name":"list_tree","arguments":"{\"private\":"}}`), "arguments"},
		{"服务拒绝指定函数", 400, `{"error":{"message":"private-detail","type":"invalid_request_error"}}`, "HTTP 400"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setupDoctorProbes(t, tc.status, tc.body)
			var stdout, stderr bytes.Buffer
			code := runCLI(t.Context(), []string{"doctor"}, &stdout, &stderr)
			if code != 3 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "按名调用 list_tree 探测失败") ||
				!strings.Contains(stderr.String(), tc.hint) || strings.Contains(stderr.String(), "private") {
				t.Fatal("按名探测失败应退出 3，只提示失败阶段和脱敏原因")
			}
		})
	}
}

func TestDoctorTextFailures(t *testing.T) {
	const prefix = `{"model":"chat-v1","choices":[{"index":0,"message":{"role":"assistant","content":"private-reply"},"finish_reason":`
	for _, tc := range []struct {
		name   string // 普通文本探测的失败场景。
		status int    // 第一次请求的 HTTP 状态，200 用于测试响应内容，400 模拟服务拒绝。
		body   string // 首次探测的模拟响应体，失败后不应发起第二次请求。
		hint   string // 标准错误流中预期出现的脱敏原因。
	}{
		{"长度截断", 200, prefix + `"length"}]}`, "长度限制"},
		{"内容过滤", 200, prefix + `"content_filter"}]}`, "内容过滤"},
		{"未知原因", 200, prefix + `"private-reason"}]}`, "未正常结束"},
		{"空白正文", 200, `{"model":"chat-v1","choices":[{"index":0,"finish_reason":"stop",
			"message":{"role":"assistant","content":"  "}}]}`, "正文"},
		{"缺少实际模型", 200, `{"choices":[{"index":0,"finish_reason":"stop",
			"message":{"role":"assistant","content":"private-reply"}}]}`, "模型 ID"},
		{"同时返回调用和正文", 200, `{"model":"chat-v1","choices":[{"index":0,"finish_reason":"tool_calls",
			"message":{"role":"assistant","content":"private-reply","tool_calls":[
			{"id":"private-id","type":"function","function":{"name":"list_tree","arguments":"{}"}}]}}]}`, "工具调用"},
		{"服务拒绝请求", 400, `{"error":{"message":"private-detail","type":"invalid_request_error"}}`, "HTTP 400"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requests atomic.Int32
			setupDoctorServer(t, func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				io.WriteString(w, tc.body)
			})
			var stdout, stderr bytes.Buffer
			code := runCLI(t.Context(), []string{"doctor"}, &stdout, &stderr)
			if requests.Load() != 1 {
				t.Fatal("文本失败后不应继续按名探测")
			}
			if code != 3 || stdout.Len() != 0 || !strings.Contains(stderr.String(), tc.hint) ||
				strings.Contains(stderr.String(), "private") {
				t.Fatal("探测失败应退出 3，只在标准错误流展示脱敏原因")
			}
		})
	}
}

func TestDoctorTextCanceled(t *testing.T) {
	setupDoctorServer(t, func(http.ResponseWriter, *http.Request) {
		t.Error("已取消的探测不应发出 HTTP 请求")
	})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var stdout, stderr bytes.Buffer
	code := runCLI(ctx, []string{"doctor"}, &stdout, &stderr)
	if code != 4 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "取消") {
		t.Fatal("调用方取消后应退出 4，不应输出成功结果")
	}
}

// 不经过 HTTP 适配器，直接验证探测对 core.Model 返回值的要求。
type fixedReply struct {
	msg core.Message // Generate 直接返回的预设消息，用于绕过 HTTP 层测试探测条件。
}

func (f fixedReply) Generate(context.Context, []core.Message, ...core.Option) (core.Message, error) {
	return f.msg, nil
}

func TestProbeTextIncompleteMessage(t *testing.T) {
	validMeta := &core.ResponseMeta{ModelID: "chat-v1", FinishReason: "stop"}
	for _, msg := range []core.Message{
		{Role: core.RoleUser, Content: "你好", ResponseMeta: validMeta},
		{Role: core.RoleAssistant, Content: "  ", ResponseMeta: validMeta},
		{Role: core.RoleAssistant, Content: "你好"},
		{Role: core.RoleAssistant, Content: "你好", ResponseMeta: &core.ResponseMeta{ModelID: " ", FinishReason: "stop"}},
	} {
		if id, err := probeText(t.Context(), fixedReply{msg}); err == nil || id != "" {
			t.Fatal("角色错误、正文或实际模型信息缺失时不能报告探测通过")
		}
	}
}

func TestProbeNamedToolReply(t *testing.T) {
	valid := core.ToolCall{
		ID: "call_1", Function: core.FunctionCall{Name: "list_tree", Arguments: json.RawMessage(`{"path":"."}`)},
	}
	validMeta := &core.ResponseMeta{ModelID: "actual-model", FinishReason: "tool_calls"}
	reply := core.Message{
		Role: core.RoleAssistant, Content: "我先查看目录。", ResponseMeta: validMeta,
		ToolCalls: []core.ToolCall{valid, {ID: "call_2", Function: valid.Function}},
	}
	if id, err := probeNamedTool(t.Context(), fixedReply{reply}); err != nil || id != validMeta.ModelID {
		t.Fatal("应允许说明正文和多次同名调用")
	}
	for _, tc := range []struct {
		name string              // 应拒绝的助手回复类型。
		edit func(*core.Message) // 修改一份有效回复，单独触发待验证的错误分支。
	}{
		{"角色错误", func(m *core.Message) { m.Role = core.RoleUser }},
		{"无响应信息", func(m *core.Message) { m.ResponseMeta = nil }},
		{"缺少模型 ID", func(m *core.Message) { m.ResponseMeta = &core.ResponseMeta{FinishReason: "tool_calls"} }},
		{"结束原因冲突", func(m *core.Message) { m.ResponseMeta = &core.ResponseMeta{ModelID: "m", FinishReason: "stop"} }},
		{"空白调用 ID", func(m *core.Message) { m.ToolCalls[0].ID = " \t" }},
		{"参数为 null", func(m *core.Message) { m.ToolCalls[0].Function.Arguments = json.RawMessage("null") }},
		{"参数为数组", func(m *core.Message) { m.ToolCalls[0].Function.Arguments = json.RawMessage("[]") }},
		{"参数截断", func(m *core.Message) { m.ToolCalls[0].Function.Arguments = json.RawMessage("{") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			msg := reply
			msg.ToolCalls = []core.ToolCall{valid}
			tc.edit(&msg)
			if id, err := probeNamedTool(t.Context(), fixedReply{msg}); err == nil || id != "" {
				t.Fatal("不完整的调用回复不能通过探测")
			}
		})
	}
}

func TestDoctorOutputError(t *testing.T) {
	setupDoctorProbes(t, http.StatusOK, doctorToolReply(doctorToolCall))
	reader, writer := io.Pipe()
	reader.Close()
	defer writer.Close()
	var stderr bytes.Buffer
	if code := runCLI(t.Context(), []string{"doctor"}, writer, &stderr); code != 3 || stderr.String() != "无法写入探测结果\n" {
		t.Fatal("报告写入失败时不能给出正常完成的提示")
	}
}
