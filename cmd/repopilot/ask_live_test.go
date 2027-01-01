package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"

	"xunznux.top/repopilot/internal/core"
	"xunznux.top/repopilot/internal/model"
	"xunznux.top/repopilot/internal/runtime/native"
	"xunznux.top/repopilot/internal/tools"
)

const (
	liveEinoCommit = "2a53e467b071335fc9010f829f7a9aae76743668"
	liveEinoRoot   = "0c8042133737f262f8c767372f5fd8267456ab98"
)

// TestAskLive
// 输入：显式开启 RP_LIVE=1，使用进程中的 Chat 配置、正式锁清单和 D03 验收问题。
// 输出：真实模型自主查证、工具实际执行、回填和引用均通过时，仅记录脱敏摘要。
// 逻辑简述：两端都走真实传输。缺配置跳过，已经开始的联调失败时不能改用固定响应。
func TestAskLive(t *testing.T) {
	if os.Getenv("RP_LIVE") != "1" {
		t.Skip("设置 RP_LIVE=1 才会请求真实模型和 GitHub，可能产生费用")
	}
	if _, missing := chatConfigFromEnv(); len(missing) > 0 {
		t.Skipf("缺少 %s，未执行真实联调", strings.Join(missing, "、"))
	}
	proof, answer := runObservedAsk(t, "../..", liveEinoCommit)
	t.Logf("真实查证通过 run_id=%s 模型请求=%d GitHub成功读取=%d 工具轮次=%d list_tree调用=%d 执行尝试=%d 格式修正=%t 配对及引用已核验",
		answer.RunID, proof.posts, proof.reads, len(proof.rounds), proof.calls, proof.attempts, proof.repaired)
}

// runObservedAsk
// 输入：清单所在目录和验收提交。离线对照由调用方预先安装内存传输层。
// 输出：本次任务的观察结果和经核验的答复，不输出参数、工具原文或服务端错误。
// 逻辑简述：使用生产装配函数，仅对单次任务的现有接口加上测试观察点。
//
//	prepareAsk → NewChatModel + registerAskTools → native.NewRuntime
//	Run → Generate 记录调用 → Lookup 绑定本项 → Execute 记录实际结果
//	    → RoundTrip 核对后续请求 → 核对答案引用了送出的根目录证据
func runObservedAsk(t *testing.T, dir, commit string) (*askProof, core.Answer) {
	t.Helper()
	input, err := prepareAsk(dir, []string{"--repo", "cloudwego/eino", "--ref", commit, askQuestion})
	if err != nil {
		t.Fatal("验收问题与锁清单不匹配")
	}
	cfg, missing := chatConfigFromEnv()
	chat, err := model.NewChatModel(cfg)
	if len(missing) != 0 || err != nil {
		t.Fatal("模型配置无效")
	}
	proof := &askProof{Registry: tools.NewRegistry(), chat: chat, transport: http.DefaultTransport, commit: commit}
	if registerAskTools(proof.Registry, input.locked) != nil {
		t.Fatal("注册目录工具失败")
	}
	rt, err := native.NewRuntime(proof, proof)
	if err != nil {
		t.Fatal("创建原生运行时失败")
	}
	// 两个生产客户端都使用默认传输层。只在串行用例内替换，退出时恢复原传输层。
	http.DefaultTransport = proof
	defer func() { http.DefaultTransport = proof.transport }()
	answer, err := rt.Run(t.Context(), core.Request{Question: input.question, Scope: input.scope})
	for i, round := range proof.rounds {
		for j, call := range round.calls {
			// 序号只在本次任务内有效。即使大模型把敏感内容写进编号和路径也不回显。
			t.Logf("第 %d 轮第 %d 项 list_tree 路径类别=%s 执行结果=%s", i+1, j+1, call.pathCategory(), call.resultCode())
		}
	}
	if proof.failure != "" {
		t.Fatal(proof.failure)
	}
	if err != nil || !proof.confirmsCompose(answer) {
		// 不回显可能含会话内容的错误对象。状态与停止原因由运行时决定。
		t.Fatalf("未证实完整查证，状态 %s/%s，模型请求 %d，工具调用 %d，执行尝试 %d，GitHub 成功读取 %d",
			answer.Status, answer.StopReason, proof.posts, proof.calls, proof.attempts, proof.reads)
	}
	return proof, answer
}

// askProof 仅供 D03 串行测试使用。每次 Run 独占一份，原值仅供内存比对。
type askProof struct {
	*tools.Registry                   // 复用生产注册表的声明与查找，Lookup 额外绑定本次调用。
	chat            core.Model        // 生产模型适配器，保留原有请求、响应和超时处理。
	transport       http.RoundTripper // 联调转发到原传输层，离线对照只转发到内存替身。
	commit          string            // 验收指定的 Eino 提交，不使用根树 SHA 代替。
	rounds          []proofRound      // 按助手发起顺序记录的工具轮次，纯回答和格式修正不追加。
	unbound         []*proofCall      // 本轮尚未由 prepareBatch 查表的调用，按原序消费。
	auto            bool              // 当前发出的模型请求是否允许自主选择工具。
	candidate       bool              // 已收到一次无调用的候选，此后只允许一次禁用工具的格式修正。
	repaired        bool              // 观察到候选之后的修正请求，不能将它计入工具轮次。
	posts           int               // 实际进入传输层的模型请求次数。
	reads           int               // 成功返回的匿名 GitHub GET 次数，缓存命中不增加。
	commitRead      bool              // 读取到了验收指定的提交。
	rootRead        bool              // 随后读取到了该提交对应的根树。
	calls           int               // 模型发起的 list_tree 调用数，同参不同 ID 也分别统计。
	attempts        int               // 实际进入工具的次数，包含内部重试。
	failure         string            // 只保存测试写定的失败原因，不保留上游错误。
}

type proofRound struct {
	text  string       // 本条助手正文，用于核对下一次请求是否原样保留。
	calls []*proofCall // 同一条助手消息中的全部调用及其执行记录。
}

type proofCall struct {
	core.Tool                  // Lookup 找到的实际工具。同一项重试时复用此对象。
	proof      *askProof       // 任务级计数器与固定的诊断信息。
	id         string          // 模型原始编号，仅在内存中关联，不输出。
	args       string          // 首次响应中的实参快照，检查执行及重发时是否改变。
	result     core.ToolResult // 同一 ID 最后一次执行的返回值，零值说明没有可回填的结果。
	evidenceID string          // 首次核对成功的目录证据编号，后续重发历史时必须保持一致。
}

// Generate
// 输入：原生循环提供的完整消息和本轮选项。
// 输出：真实适配器解码后的原始回复，或可分类的生成错误。
// 逻辑简述：在交还循环前保存调用快照。禁止把强制调用、未实际发送或上一批未执行算成通过。
func (p *askProof) Generate(ctx context.Context, messages []core.Message, opts ...core.Option) (core.Message, error) {
	before := p.posts
	reply, err := p.chat.Generate(ctx, messages, opts...)
	if err != nil {
		return reply, err
	}
	if p.posts != before+1 || len(p.unbound) != 0 {
		return core.Message{}, errors.New("缺少对应的模型请求或工具查找")
	}
	if len(reply.ToolCalls) == 0 {
		// 一次格式修正会携带相同的历史，不应产生新工具轮次。
		p.candidate = true
		return reply, nil
	}
	if !p.auto {
		return core.Message{}, errors.New("工具调用未由模型自主选择")
	}
	round := proofRound{text: reply.Content}
	for _, call := range reply.ToolCalls {
		if call.Function.Name != "list_tree" || strings.TrimSpace(call.ID) == "" {
			return core.Message{}, errors.New("模型未返回有效的目录调用")
		}
		round.calls = append(round.calls, &proofCall{proof: p, id: call.ID, args: string(call.Function.Arguments)})
	}
	p.rounds = append(p.rounds, round)
	p.unbound = round.calls
	p.calls += len(round.calls)
	return reply, nil
}

// Lookup
// 输入：整批预检按原序查找的工具名。
// 输出：绑定该项原始 ID 的委托工具。
// 逻辑简述：每次查表产生独立记录。D03 先查完整批再执行，不能在查表时统计执行次数。
func (p *askProof) Lookup(name string) (core.Tool, error) {
	tool, err := p.Registry.Lookup(name)
	if err != nil {
		return nil, err
	}
	if len(p.unbound) == 0 || name != "list_tree" {
		return nil, errors.New("缺少模型发起的对应调用")
	}
	call := p.unbound[0]
	p.unbound = p.unbound[1:]
	call.Tool = tool
	return call, nil
}

// Execute
// 输入：运行时传给 list_tree 的实际授权和实参。
// 输出：生产工具的原始执行结果和错误。
// 逻辑简述：每次重试都经过此处，保留最后一次结果。证据编号由运行时稍后生成。
func (c *proofCall) Execute(ctx context.Context, scope core.Scope, args json.RawMessage) (core.ToolResult, error) {
	if string(args) != c.args || len(scope.Repos) != 1 || scope.Repos[0].Name != "cloudwego/eino" || scope.Repos[0].SHA != c.proof.commit {
		return core.ToolResult{}, errors.New("执行实参或任务范围不符")
	}
	c.proof.attempts++
	result, err := c.Tool.Execute(ctx, scope, args)
	c.result = result
	// 单独保留执行时的清单，防止运行时改写同一个切片后，实际值和期望值一起变化。
	c.result.Evidence = slices.Clone(result.Evidence)
	// 原生循环会把单项截止转换成 TIMEOUT。只调整观察快照，保留给运行时的原返回值。
	if result.Code != "FORBIDDEN" && (errors.Is(err, context.DeadlineExceeded) || ctx.Err() == context.DeadlineExceeded) {
		c.result = core.ToolResult{Code: "TIMEOUT"}
	}
	return result, err
}

// pathCategory
// 输入：当前调用的参数快照。
// 输出：固定的路径类别，不能据此判断授权，也不返回路径原文。
// 逻辑简述：只区分可能造成拒绝的几种写法，不参与工具解析或路径修正。
func (c *proofCall) pathCategory() string {
	var args struct {
		Path string `json:"path"` // 原始查询路径，仅在内存中识别根目录和常见格式问题。
	}
	switch {
	case json.Unmarshal([]byte(c.args), &args) != nil || args.Path == "":
		return "缺失或无效"
	case args.Path == ".":
		return "根目录"
	case strings.HasPrefix(args.Path, "/"):
		return "绝对路径"
	case strings.HasPrefix(args.Path, "./"):
		return "点斜杠前缀"
	case strings.HasSuffix(args.Path, "/"):
		return "尾随斜杠"
	default:
		return "其他路径"
	}
}

// resultCode
// 输入：当前项最后一次执行的结果。
// 输出：已知的目录工具状态码或固定占位符。
// 逻辑简述：预检失败或前一项越权时，本项可能没有执行。未知值和原始错误均不输出。
func (c *proofCall) resultCode() string {
	switch c.result.Code {
	case "OK", "EMPTY", "BAD_ARGS", "FORBIDDEN", "TIMEOUT", "RATE_LIMITED", "UNAVAILABLE":
		return c.result.Code
	default:
		return "无已知结果"
	}
}

// RoundTrip
// 输入：SDK 已完成编码的模型 POST，或目录读取器发出的 GitHub GET。
// 输出：原传输层的响应。历史有误时在发送前中止，拒绝把错误配对算成联调成功。
// 逻辑简述：GetBody 读取独立副本，不消费原始请求，不记录请求头或原文。
func (p *askProof) RoundTrip(req *http.Request) (*http.Response, error) {
	switch req.Method {
	case http.MethodPost:
		p.posts++
		if req.GetBody == nil || !p.checkHistory(req) {
			p.failure = "模型请求副本不可用或原始调用与回填历史不一致"
		}
	case http.MethodGet:
		if req.URL.Scheme != "https" || req.URL.Host != "api.github.com" || req.Header.Get("Authorization") != "" ||
			!strings.HasPrefix(req.URL.Path, "/repos/cloudwego/eino/") {
			p.failure = "GitHub 请求超出本次匿名查证范围"
		}
	default:
		p.failure = "出现非预期请求"
	}
	if p.failure != "" {
		if req.Body != nil {
			req.Body.Close()
		}
		return nil, errors.New(p.failure)
	}
	resp, err := p.transport.RoundTrip(req)
	if err == nil && req.Method == http.MethodGet && resp.StatusCode == http.StatusOK {
		p.reads++
		// 两次成功 GET 也可能来自同一 URL。分开检查指定提交和已知根树，允许读取其他子树。
		switch req.URL.RequestURI() {
		case "/repos/cloudwego/eino/commits/" + p.commit:
			p.commitRead = true
		case "/repos/cloudwego/eino/git/trees/" + liveEinoRoot:
			p.rootRead = p.commitRead
		}
	}
	return resp, err
}

// checkHistory
// 输入：具有独立 GetBody 副本的模型请求。
// 输出：是否恰好带有当前任务问题和每个已完整执行的轮次。
// 逻辑简述：逐轮消费一条助手消息和对应的 N 条结果，多一条或少一条都拒绝。
// case：两项调用后为 system、user、assistant、tool、tool。后续格式修正仍复核这五条。
func (p *askProof) checkHistory(req *http.Request) bool {
	copyBody, err := req.GetBody()
	if err != nil {
		return false
	}
	defer copyBody.Close()
	var body struct {
		Choice   string `json:"tool_choice"` // auto 允许自主调用，none 仅收尾，其他模式拒绝。
		Messages []struct {
			Role    string // system、user、assistant 或 tool。
			Content string // 系统指令、问题、助手正文或工具结果，只在本次比对中使用。
			ID      string `json:"tool_call_id"` // 工具结果对应的原始调用编号。
			Calls   []struct {
				ID       string // 模型在上一次响应中生成的原始编号。
				Type     string // D03 只接收 function。
				Function struct {
					Name      string // 声明的工具名称，仅 list_tree。
					Arguments string // SDK 请求中保留的实参字符串。
				} // 函数名称与参数。
			} `json:"tool_calls"` // 原助手消息的全部调用。
		} // 各轮重复携带完整历史。
	}
	if json.NewDecoder(io.LimitReader(copyBody, 8<<20)).Decode(&body) != nil || (body.Choice != "auto" && body.Choice != "none") {
		return false
	}
	p.auto = body.Choice == "auto"
	if p.candidate {
		// 只有格式修正可以在无调用的答复后再次发请求，其间不能重开工具。
		if p.auto || p.repaired {
			return false
		}
		p.repaired = true
	}
	msg := body.Messages
	if len(msg) < 2 || msg[0].Role != "system" || msg[1].Role != "user" || msg[1].Content != askQuestion {
		return false
	}
	msg = msg[2:]
	// 每次 POST 都从头检查本任务的完整历史。新请求重发旧历史合法，历史内两个调用同号则拒绝。
	seenIDs := make(map[string]bool, p.calls)
	for _, round := range p.rounds {
		if len(msg) < 1+len(round.calls) || msg[0].Role != "assistant" || msg[0].ID != "" ||
			msg[0].Content != round.text || len(msg[0].Calls) != len(round.calls) {
			return false
		}
		for i, call := range round.calls {
			original, sent := msg[0].Calls[i], msg[1+i]
			if seenIDs[original.ID] || original.ID != call.id || original.Type != "function" || original.Function.Name != "list_tree" ||
				original.Function.Arguments != call.args || sent.Role != "tool" || len(sent.Calls) != 0 ||
				sent.ID != call.id || !call.matchesResult(sent.Content) {
				return false
			}
			seenIDs[original.ID] = true
		}
		msg = msg[1+len(round.calls):]
	}
	return len(msg) == 0
}

// matchesResult
// 输入：实际 POST 中当前调用对应的 tool 正文。
// 输出：状态和清单是否与实际执行结果一致，成功时还记录本次回填的证据编号。
// 逻辑简述：限流可被转换成不可用，失败不能携带证据。成功时逐项核对目录内容，不能只比 ID。
func (c *proofCall) matchesResult(content string) bool {
	var body struct {
		Code      string          // OK、EMPTY、BAD_ARGS、TIMEOUT 或 UNAVAILABLE。
		Truncated bool            // 必须保留工具给出的清单完整性。
		Evidence  []core.Evidence // 本次 list_tree 成功时恰好一份目录证据。
	}
	if json.Unmarshal([]byte(content), &body) != nil || body.Code == "" || body.Truncated != c.result.Truncated {
		return false
	}
	code := c.result.Code
	if code == "RATE_LIMITED" {
		code = "UNAVAILABLE"
	}
	if body.Code != code {
		return false
	}
	if code != "OK" {
		return len(body.Evidence) == 0
	}
	if len(body.Evidence) != 1 || len(c.result.Evidence) != 1 {
		return false
	}
	got := body.Evidence[0]
	if got.ID == "" || (c.evidenceID != "" && c.evidenceID != got.ID) {
		return false
	}
	want := c.result.Evidence[0]
	want.ID = got.ID
	if got != want {
		return false
	}
	c.evidenceID = got.ID
	return true
}

// confirmsCompose
// 输入：本次运行时的最终答复。
// 输出：是否有同一次实际执行、已回填且被最终结论引用的根目录读取。
// 逻辑简述：证据可复用，模型也可能先查别处。按实际编号贯通工具、消息、结论和锁定版本。
func (p *askProof) confirmsCompose(answer core.Answer) bool {
	if p.posts < 2 || !p.rootRead || p.calls == 0 || p.attempts < p.calls ||
		answer.Status != "answered" || answer.StopReason != "complete" || answer.RunID == "" {
		return false
	}
	for _, round := range p.rounds {
		for _, c := range round.calls {
			if c.evidenceID == "" || c.result.Code != "OK" || len(c.result.Evidence) != 1 {
				continue
			}
			e := c.result.Evidence[0]
			if e.Kind != "tree" || e.Repo != "cloudwego/eino" || e.SHA != p.commit || e.Path != "." ||
				!slices.Contains(strings.Split(e.Text, "\n"), "compose/") {
				continue
			}
			cited := slices.ContainsFunc(answer.Claims, func(claim core.Claim) bool {
				return claim.Text == "存在路径「compose/」" && slices.Contains(claim.EvidenceIDs, c.evidenceID)
			})
			if cited && slices.ContainsFunc(answer.Evidence, func(loc core.Evidence) bool {
				return loc.ID == c.evidenceID && loc.Kind == "tree" && loc.Repo == e.Repo && loc.SHA == e.SHA && loc.Path == "."
			}) {
				return true
			}
		}
	}
	return false
}
