package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"xunznux.top/repopilot/internal/core"
	"xunznux.top/repopilot/internal/model"
	"xunznux.top/repopilot/internal/tools"
)

const (
	askQuestion = "查询根目录并列出 compose 所在路径"
	askCommit   = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	askTree     = "cccccccccccccccccccccccccccccccccccccccc"
	askCall     = `{"id":"call_001","type":"function","function":{"name":"list_tree","arguments":"{\"path\":\".\"}"}}`
	askAnswer   = `{"model":"test-chat","choices":[{"index":0,"finish_reason":"stop","message":{"role":"assistant",
		"content":"{\"claims\":[{\"text\":\"存在路径「compose/」\",\"evidence_ids\":[\"E1\"]}],\"unknowns\":[]}"}}]}`
)

// askTransport 仅在串行测试中接管两个客户端的请求，任何请求都不会转发给真实服务。
type askTransport func(*http.Request) string

// RoundTrip
// 输入：模型适配器或 GitHub 读取器构造的实际 HTTP 请求。
// 输出：测试预设的 JSON 响应。
// 逻辑简述：在内存中处理请求并负责关闭请求体，保留生产代码的请求构造和响应解析路径。
func (reply askTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Body != nil {
		defer req.Body.Close()
	}
	return &http.Response{
		Request: req, StatusCode: http.StatusOK, Status: "200 OK",
		Header: http.Header{"Content-Type": {"application/json"}},
		Body:   io.NopCloser(strings.NewReader(reply(req))),
	}, nil
}

// interceptAsk
// 输入：预期的总请求数，以及按顺序检查请求并返回合成响应的函数。零请求时传 nil。
// 输出：测试结束时恢复默认传输层，检查缺失或多余的请求。
// 逻辑简述：先隔离环境变量，再接管默认传输层。只用于非并行测试，不在生产代码开放主机替换能力。
func interceptAsk(t *testing.T, want int, reply func(int, *http.Request) string) {
	t.Helper()
	t.Setenv("RP_CHAT_BASE_URL", "https://chat.invalid/v1")
	t.Setenv("RP_CHAT_MODEL", "test-chat")
	t.Setenv("RP_CHAT_KEY", "test-only")
	var calls atomic.Int32
	original := http.DefaultTransport
	t.Cleanup(func() {
		http.DefaultTransport = original
		if n := int(calls.Load()); n != want {
			t.Errorf("预期 %d 次 HTTP 请求，实际 %d 次", want, n)
		}
	})
	http.DefaultTransport = askTransport(func(req *http.Request) string {
		n := int(calls.Add(1))
		if n > want {
			t.Errorf("发生未预期的第 %d 次请求", n)
			return "{}"
		}
		return reply(n, req)
	})
}

// queryAskRoot
// 输入：临时清单第二项 Eino、锁定提交和根目录问题，指定查证后模型返回的候选响应。
// 输出：两次生成之间只读一次提交和一棵树，保留装配入口交付的回答和错误。
// 逻辑简述：检查四个请求的顺序、主机、认证和两次生成的消息。多跑一次 doctor 或提前猜测都会失败。
func queryAskRoot(t *testing.T, finalReply string) (core.Answer, error) {
	t.Helper()
	interceptAskRoot(t, finalReply)
	args := []string{"--repo", "cloudwego/eino", "--ref", askCommit, askQuestion}
	return executeAsk(t.Context(), writeAskLock(t, askTestLock), args)
}

// interceptAskRoot
// 输入：模型收到根目录证据后的最终响应。
// 输出：为当前测试安装四次请求的离线拦截器，返回时尚未开始查询。
// 逻辑简述：让装配测试和命令入口测试共用同一套请求顺序、授权与历史断言。
func interceptAskRoot(t *testing.T, finalReply string) {
	t.Helper()
	const root = "https://api.github.com/repos/cloudwego/eino/"
	interceptAsk(t, 4, func(n int, req *http.Request) string {
		if _, ok := req.Context().Deadline(); !ok {
			t.Error("外部请求必须带截止时间")
		}
		if n == 1 {
			checkAskGeneration(t, req, askCommit, "")
			return doctorToolReply(askCall)
		}
		if n == 4 {
			checkAskGeneration(t, req, askCommit, "", expectedTreeCall{"call_001", `{"path":"."}`, ".", "E1", "compose/"})
			return finalReply
		}
		if req.Method != http.MethodGet || req.Header.Get("Authorization") != "" {
			t.Error("GitHub 请求应为匿名 GET")
		}
		if n == 2 {
			if req.URL.String() != root+"commits/"+askCommit {
				t.Error("应先查所选仓库的锁定提交")
			}
			return `{"sha":"` + askCommit + `","commit":{"tree":{"sha":"` + askTree + `"}}}`
		}
		if req.URL.String() != root+"git/trees/"+askTree {
			t.Error("应按提交指向的根树读取单层目录")
		}
		// 只有 compose 实际存在且被允许。schema 只出现在授权规则，private 只出现在读取结果。
		return `{"sha":"` + askTree + `","truncated":false,"tree":[
			{"path":"private","type":"tree","mode":"040000","sha":"dddddddddddddddddddddddddddddddddddddddd"},
			{"path":"compose","type":"tree","mode":"040000","sha":"eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee"}]}`
	})
}

// TestExecuteAsk
// 输入：列根目录后引用本次 E1 的候选答案。
// 输出：带有运行编号、标准路径结论和提交定位的完整回答。
// 逻辑简述：核对证据绑定的是锁定提交，排除直接交付目录原文或根树对象编号。
func TestExecuteAsk(t *testing.T) {
	got, err := queryAskRoot(t, askAnswer)
	wantClaim := core.Claim{Text: "存在路径「compose/」", EvidenceIDs: []string{"E1"}}
	wantEvidence := core.Evidence{ID: "E1", Kind: "tree", Repo: "cloudwego/eino", SHA: askCommit,
		Path: ".", URL: "https://github.com/cloudwego/eino/tree/" + askCommit}
	if err != nil || got.RunID == "" || got.Status != "answered" || got.StopReason != "complete" ||
		!reflect.DeepEqual(got.Claims, []core.Claim{wantClaim}) || !reflect.DeepEqual(got.Evidence, []core.Evidence{wantEvidence}) ||
		len(got.Unknowns) != 0 {
		t.Fatalf("应交付核验过的 compose/ 和本次提交的根目录定位，错误 %v", err)
	}
}

// TestExecuteAskUnknownCitation
// 输入：已查到 E1，模型却引用本次不存在的 E9。
// 输出：引用错误与失败回答同时返回，保留 E1 的定位，不交付未核验结论。
// 逻辑简述：复用完全相同的查证过程，只改最后的引用，防止装配层遇到错误就丢弃整个回答。
func TestExecuteAskUnknownCitation(t *testing.T) {
	got, err := queryAskRoot(t, strings.Replace(askAnswer, "E1", "E9", 1))
	if !errors.Is(err, core.ErrInvalidCitation) || got.RunID == "" || got.Status != "failed" ||
		got.StopReason != "invalid_output" || len(got.Claims) != 0 || len(got.Evidence) != 1 ||
		got.Evidence[0].ID != "E1" || got.Evidence[0].SHA != askCommit || got.Evidence[0].Text != "" {
		t.Fatal("应原样返回引用错误和已查证的 E1 定位，不能交付目录正文")
	}
}

// expectedTreeCall 把原始请求和本次成功列目录的预期证据放在一起，顺序与助手调用一致。
type expectedTreeCall struct {
	callID     string // 原始调用编号。每个编号必须且只能收到一条结果。
	arguments  string // 原样保留的实参 JSON 字符串，包含模型给出的空白。
	path       string // 返回证据中的查询目录，根目录为 "."。
	evidenceID string // 任务内证据编号，同一份目录清单允许复用。
	text       string // 授权后可见的全部直接子项，按名称排序，以换行分隔。
}

// checkAskGeneration
// 输入：模型 HTTP 请求、锁定提交、原助手正文和首轮成功的目录调用。首次请求不传调用。
// 输出：核对两次请求的授权、预算和问题，逐项检查实际发送的原始调用和结果。
// 逻辑简述：前两条为 system 和 user，回填后多一条 assistant 和每项各一条 tool。
// case：查 "." 和 "compose" 后，messages[2] 保存两个调用，后两条分别携带 E1 和 E2。
func checkAskGeneration(t *testing.T, req *http.Request, commit, assistantText string, want ...expectedTreeCall) {
	t.Helper()
	if req.Method != http.MethodPost || req.URL.String() != "https://chat.invalid/v1/chat/completions" ||
		req.Header.Get("Authorization") != "Bearer test-only" || req.Body == nil {
		t.Error("模型请求未使用本次配置")
		return
	}
	var body struct {
		Model      string // 测试配置指定的模型别名。
		ToolChoice string `json:"tool_choice"` // 两次生成均有工具额度，预期 auto。
		Tools      []struct {
			Function struct {
				Name string // 注册表向模型声明的函数名。
			} // 函数声明，只需核对名称。
		} // 只有 list_tree 一项。
		Messages []struct {
			Role       string           // system、user、assistant 或 tool。
			Content    string           // 系统指令、用户问题或序列化的工具结果。
			ToolCalls  []map[string]any `json:"tool_calls"`   // 助手发起的完整调用，保留原始参数字符串。
			ToolCallID string           `json:"tool_call_id"` // 工具结果对应的调用编号。
		} // 首次两条，单调用回填后四条，双调用回填后五条。
	}
	if json.NewDecoder(req.Body).Decode(&body) != nil || body.Model != "test-chat" || body.ToolChoice != "auto" ||
		len(body.Tools) != 1 || body.Tools[0].Function.Name != "list_tree" {
		t.Error("应使用已注册的目录工具和自动调用策略")
		return
	}
	msg := body.Messages
	if len(msg) < 2 || msg[0].Role != "system" || !strings.Contains(msg[0].Content, commit) ||
		!strings.Contains(msg[0].Content, "cloudwego/eino") || strings.Contains(msg[0].Content, "WeKnora") ||
		msg[1].Role != "user" || msg[1].Content != askQuestion {
		t.Error("请求必须保留原始问题，且仅包含选定仓库的授权")
		return
	}
	if len(want) == 0 {
		if len(msg) != 2 || !strings.Contains(msg[0].Content, "模型请求剩余 6 次（含本次），工具执行剩余 12 次") {
			t.Error("首次生成只能携带初始预算、系统要求和用户问题")
		}
		return
	}
	// 此处的成功样例没有重试。两次同参调用也要扣两次额度，即使没有新增 GET。
	budget := fmt.Sprintf("模型请求剩余 5 次（含本次），工具执行剩余 %d 次", 12-len(want))
	if !strings.Contains(msg[0].Content, budget) {
		t.Error("第二次生成的预算应按实际工具调用次数扣减")
	}
	if len(msg) != 3+len(want) || msg[2].Role != "assistant" || len(msg[2].ToolCalls) != len(want) ||
		msg[2].ToolCallID != "" || msg[2].Content != assistantText {
		t.Error("第二次生成应保留一条原始助手消息及每项各一条结果")
		return
	}
	for i, item := range want {
		call := map[string]any{
			"id": item.callID, "type": "function",
			"function": map[string]any{"name": "list_tree", "arguments": item.arguments},
		}
		if !reflect.DeepEqual(msg[2].ToolCalls[i], call) {
			t.Errorf("第 %d 项原始调用的编号、函数或参数发生变化", i+1)
		}
		result := msg[3+i]
		if result.Role != "tool" || result.ToolCallID != item.callID || len(result.ToolCalls) != 0 {
			t.Errorf("第 %d 条工具结果未按原调用 ID 配对", i+1)
		}
		// 只检查 ID 会漏掉两份正文互换。解开内层 JSON，逐项核对全部可见字段。
		content := map[string]any{
			"code": "OK", "summary": "已列出可见的直接子项", "retryable": false, "truncated": false,
			"evidence": []any{map[string]any{
				"id": item.evidenceID, "kind": "tree", "repo": "cloudwego/eino",
				"sha": commit, "path": item.path, "text": item.text,
			}},
		}
		var got map[string]any
		if json.Unmarshal([]byte(result.Content), &got) != nil || !reflect.DeepEqual(got, content) {
			t.Errorf("第 %d 条工具结果的状态、证据或可见字段不符", i+1)
		}
	}
}

// TestExecuteAskLocalErrors
// 输入：非法参数、错配版本、缺失或损坏的清单与模型配置错误。
// 输出：保留可分类的错误和脱敏提示，没有启动任务，也没有向外部发送请求。
// 逻辑简述：使用独立的环境配置和清单，检查输入错误不会被后续配置检查覆盖。
func TestExecuteAskLocalErrors(t *testing.T) {
	dir := writeAskLock(t, askTestLock)
	args := []string{"--repo", "cloudwego/eino", "--ref", askCommit, askQuestion}
	for _, tc := range []struct {
		name  string   // 本地校验的失败场景。
		dir   string   // 临时清单所在目录。
		args  []string // 命令参数，不含 ask。
		env   string   // 需要覆盖的单项配置名，为空时使用完整测试配置。
		value string   // 覆盖后的配置值，空串表示缺失。
		cause error    // 调用方应能用 errors.Is 识别的原因。
		hint  string   // 对用户可见的定位信息。
	}{
		{"先查参数", dir, nil, "RP_CHAT_KEY", "", errAskUsage, "用法"},
		{"版本错配", dir, []string{"--repo", "cloudwego/eino", "--ref", strings.Repeat("a", 40), "private"}, "", "", errAskRevision, "repos.lock"},
		{"清单缺失", t.TempDir(), args, "", "", fs.ErrNotExist, "repos.lock"},
		{"清单损坏", writeAskLock(t, `{"private":`), args, "", "", errAskInvalidInput, "JSON"},
		{"缺少配置", dir, args, "RP_CHAT_MODEL", "", model.ErrInvalidChatConfig, "RP_CHAT_MODEL"},
		{"服务地址非法", dir, args, "RP_CHAT_BASE_URL", "https://chat.invalid/private%zz", model.ErrInvalidChatConfig, "BaseURL"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			interceptAsk(t, 0, nil)
			if tc.env != "" {
				t.Setenv(tc.env, tc.value)
			}
			got, err := executeAsk(t.Context(), tc.dir, tc.args)
			if !errors.Is(err, tc.cause) || !strings.Contains(err.Error(), tc.hint) ||
				strings.Contains(err.Error(), "private") || !reflect.DeepEqual(got, core.Answer{}) {
				t.Error("本地拒绝时应返回空回答、可分类原因和脱敏提示")
			}
		})
	}
}

// TestRegisterAskTools
// 输入：一条 Eino 锁记录、误扩大的任务授权和两次同名注册。
// 输出：重复注册保留原工具，超出锁记录的范围在访问 GitHub 前被拒绝。
// 逻辑简述：在任务副本里增加 private/，仍然只用原始锁记录装配，检查工具的独立授权上限。
func TestRegisterAskTools(t *testing.T) {
	interceptAsk(t, 0, nil)
	args := []string{"--repo", "cloudwego/eino", "--ref", askCommit, askQuestion}
	input, err := prepareAsk(writeAskLock(t, askTestLock), args)
	if err != nil {
		t.Fatal(err)
	}
	input.scope.Repos[0].Allow[0] = "private/"
	registry := tools.NewRegistry()
	if err := registerAskTools(registry, input.locked); err != nil {
		t.Fatal(err)
	}
	first, err := registry.Lookup("list_tree")
	if err != nil {
		t.Fatal(err)
	}
	if err := registerAskTools(registry, input.locked); !errors.Is(err, tools.ErrDuplicateTool) {
		t.Fatal("不能忽略重复注册")
	}
	tree, err := registry.Lookup("list_tree")
	if err != nil || tree != first {
		t.Fatal("重复注册后应继续使用第一次装配的目录工具")
	}
	got, err := tree.Execute(t.Context(), input.scope, json.RawMessage(`{"path":"."}`))
	if err != nil || got.Code != "FORBIDDEN" || len(got.Evidence) != 0 {
		t.Fatal("查询根目录也不能绕过任务授权上限")
	}
}

// TestExecuteAskFailure
// 输入：已取消的调用，或模型没有查证就直接给出正确路径并引用 E1。
// 输出：两种情况都保留运行编号、停止原因和底层错误，零条结论和证据。
// 逻辑简述：区分本地准备失败与已进入 Run 后的失败。猜中路径仍缺少实际回填的 E1。
func TestExecuteAskFailure(t *testing.T) {
	dir := writeAskLock(t, askTestLock)
	args := []string{"--repo", "cloudwego/eino", "--ref", askCommit, askQuestion}
	for _, tc := range []struct {
		name   string // 运行后失败的场景。
		calls  int    // 已取消时零请求，猜测时只有首次生成。
		reason string // cancelled 表示取消，invalid_output 表示候选引用无效。
		cause  error  // 应保留的上下文错误或引用核验错误。
	}{
		{"提前取消", 0, "cancelled", context.Canceled},
		{"未查证就回答", 1, "invalid_output", core.ErrInvalidCitation},
	} {
		t.Run(tc.name, func(t *testing.T) {
			interceptAsk(t, tc.calls, func(_ int, req *http.Request) string {
				checkAskGeneration(t, req, askCommit, "")
				return askAnswer
			})
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if tc.cause == context.Canceled {
				cancel()
			}
			got, err := executeAsk(ctx, dir, args)
			if !errors.Is(err, tc.cause) || got.RunID == "" || got.Status != "failed" ||
				got.StopReason != tc.reason || len(got.Evidence) != 0 || len(got.Claims) != 0 {
				t.Errorf("应保留失败回答和错误类别，预期 %s，得到 %s", tc.reason, got.StopReason)
			}
		})
	}
}
