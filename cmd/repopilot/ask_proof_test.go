package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"xunznux.top/repopilot/internal/core"
)

// TestAskProof
// 输入：同轮两次根目录调用，次轮再次查根目录，随后一次格式修正。
// 输出：四次模型请求、两次 GitHub 读取、三次执行，最终只引用一份根目录证据。
// 逻辑简述：让联调观察代码运行在固定响应之上，确认会重查历史但不会重复统计执行。
func TestAskProof(t *testing.T) {
	t.Chdir("../..")
	commit := readTreeSample(t, "eino_commit.json")
	tree := readTreeSample(t, "eino_root_tree.json")
	interceptAsk(t, 6, func(n int, _ *http.Request) string {
		switch n {
		case 1:
			return doctorToolReply(askCall + "," + strings.Replace(askCall, "001", "002", 1))
		case 2:
			return commit
		case 3:
			return tree
		case 4:
			return doctorToolReply(strings.Replace(askCall, "001", "003", 1))
		case 5:
			// 模型只给普通文本，应用应禁用工具并重发已经配对的两轮历史。
			return doctorTextReply
		default:
			return askAnswer
		}
	})
	p, answer := runObservedAsk(t, ".", liveEinoCommit)
	if p.posts != 4 || p.reads != 2 || p.calls != 3 || p.attempts != 3 || len(p.rounds) != 2 || p.auto || !p.repaired {
		t.Fatal("格式修正应禁用工具，复用根树和证据不能省略工具调用或重复计算历史")
	}
	// 不同任务重复使用同号 E1 是合法的，必须同时核对本次提交和路径。
	answer.Evidence[0].SHA = askCommit
	if p.confirmsCompose(answer) {
		t.Fatal("不能接受其他提交的同号证据")
	}
	// 默认传输层在这个用例中是函数值，不能直接比较接口值。
	if _, ok := http.DefaultTransport.(askTransport); !ok {
		t.Fatal("观察结束后应恢复离线传输层")
	}
}

// TestAskProofRejectsMismatch
// 输入：一次成功的工具调用、对应证据和第二次请求的编码内容，每个反例只改变其中一处。
// 输出：正确配对通过，强制调用、错误编号、漏填、重复或清单错配均不通过。
// 逻辑简述：把 GetBody 副本交给联调检查，使用本地代号，不调用任何模型或 GitHub 服务。
func TestAskProofRejectsMismatch(t *testing.T) {
	const args = `{"path":"."}`
	const result = `{"code":"OK","truncated":false,"evidence":[{"id":"E3","kind":"tree","path":".","text":"compose/"}]}`
	quoted, err := json.Marshal(result)
	if err != nil {
		t.Fatal("编码测试结果失败")
	}
	tool := `,{"role":"tool","tool_call_id":"call_001","content":` + string(quoted) + `}`
	const start = `{"tool_choice":"auto","messages":[{"role":"system"},{"role":"user","content":"` + askQuestion +
		`"},{"role":"assistant","tool_calls":[` + askCall + `]}`
	good := start + tool + "]}"
	for _, tc := range []struct {
		name string // 仅一项为通过对照，其余均应拒绝。
		body string // 模拟 SDK 编码后的单份模型请求。
		ok   bool   // 当前请求与原助手调用和实际执行结果是否一致。
	}{
		{"正确配对", good, true},
		{"强制调用", strings.Replace(good, "auto", "required", 1), false},
		{"原始调用变更", strings.Replace(good, "call_001", "call_002", 1), false},
		{"结果编号错配", strings.Replace(good, `"tool_call_id":"call_001"`, `"tool_call_id":"call_002"`, 1), false},
		{"目录正文变更", strings.Replace(good, "compose/", "schema/", 1), false},
		{"既有证据改号", strings.Replace(good, "E3", "E4", 1), false},
		{"缺少结果", start + "]}", false},
		{"重复结果", start + tool + tool + "]}", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			call := &proofCall{id: "call_001", args: args, evidenceID: "E3", result: core.ToolResult{
				Code: "OK", Evidence: []core.Evidence{{Kind: "tree", Path: ".", Text: "compose/"}},
			}}
			p := askProof{rounds: []proofRound{{calls: []*proofCall{call}}}}
			req, err := http.NewRequest(http.MethodPost, "https://chat.invalid", strings.NewReader(tc.body))
			if err != nil {
				t.Fatal("构造测试请求失败")
			}
			defer req.Body.Close()
			if p.checkHistory(req) != tc.ok {
				t.Fatal("历史检查与预期不符")
			}
		})
	}
}

// TestAskProofDiagnostics
// 输入：含标记的调用编号、实参、工具摘要和未知状态码。
// 输出：仅能取得预设的路径类别和状态码。
// 逻辑简述：逐项对照固定字符串，保证失败时也不会透传上游内容。
func TestAskProofDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		args string // 模拟模型返回的完整或缺损实参。
		want string // 诊断使用的固定类别，不能包含原始路径。
	}{
		{`{"path":"."}`, "根目录"},
		{`{"path":"marker/"}`, "尾随斜杠"},
		{`{"path":"./marker"}`, "点斜杠前缀"},
		{`{"path":"/marker"}`, "绝对路径"},
		{`{"path":"marker"}`, "其他路径"},
		{`{"path":"marker"`, "缺失或无效"},
	} {
		call := proofCall{id: "marker", args: tc.args, result: core.ToolResult{Code: "marker", Summary: "marker"}}
		if call.pathCategory() != tc.want || call.resultCode() != "无已知结果" {
			t.Fatal("只能记录路径类别和已知状态码")
		}
		call.result.Code = "FORBIDDEN"
		if call.resultCode() != "FORBIDDEN" {
			t.Fatal("需要区分明确拒绝和未执行")
		}
	}
}

// TestAskProofRejectsUnsafeRequest
// 输入：没有可复读副本的模型请求，或意外携带认证头的 GitHub 请求。
// 输出：观察器立即终止，错误不包含标记，两种请求均未进入下游传输层。
// 逻辑简述：使用不可联网的替身，验证核对失败时不继续发送，也不以跳过代替失败。
func TestAskProofRejectsUnsafeRequest(t *testing.T) {
	for _, method := range []string{http.MethodPost, http.MethodGet} {
		p := askProof{transport: askTransport(func(*http.Request) string {
			t.Fatal("不应向下游发送无法核对或含意外凭据的请求")
			return ""
		})}
		req, err := http.NewRequest(method, "https://api.github.com/repos/cloudwego/eino/marker", strings.NewReader("marker"))
		if err != nil {
			t.Fatal("构造本地测试请求失败")
		}
		req.GetBody = nil
		req.Header.Set("Authorization", "marker")
		if _, err := p.RoundTrip(req); err == nil || p.failure == "" || strings.Contains(err.Error(), "marker") {
			t.Fatal("失败必须有固定诊断且不含原文")
		}
	}
}

// TestAskProofRejectsReusedID
// 输入：原始调用与回填结果逐项匹配，但两个调用在同轮或跨轮重用了编号。
// 输出：两种历史都拒绝，不依赖运行时的预检实现。
// 逻辑简述：手工构造观察快照与请求，避免由生产预检提前拦截，掩盖观察器漏检。
func TestAskProofRejectsReusedID(t *testing.T) {
	const prefix = `{"tool_choice":"auto","messages":[{"role":"system"},{"role":"user","content":"` + askQuestion + `"}`
	const assistant = `,{"role":"assistant","tool_calls":[` + askCall + `]}`
	const tool = `,{"role":"tool","tool_call_id":"call_001","content":"{\"code\":\"TIMEOUT\",\"evidence\":[]}"}`
	call := proofCall{id: "call_001", args: `{"path":"."}`, result: core.ToolResult{Code: "TIMEOUT"}}
	other := call
	for _, tc := range []struct {
		name   string       // 区分同轮和跨轮冲突。
		rounds []proofRound // 原始模型调用顺序。
		sent   string       // 随后请求中对应的助手与工具消息。
	}{
		{"同轮", []proofRound{{calls: []*proofCall{&call, &other}}}, strings.Replace(assistant, askCall, askCall+","+askCall, 1) + tool + tool},
		{"跨轮", []proofRound{{calls: []*proofCall{&call}}, {calls: []*proofCall{&other}}}, assistant + tool + assistant + tool},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := askProof{rounds: tc.rounds}
			req, err := http.NewRequest(http.MethodPost, "https://chat.invalid", strings.NewReader(prefix+tc.sent+"]}"))
			if err != nil {
				t.Fatal("构造测试请求失败")
			}
			defer req.Body.Close()
			if p.checkHistory(req) {
				t.Fatal("两次不同调用不能重用同一编号")
			}
		})
	}
}
