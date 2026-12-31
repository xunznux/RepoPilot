package native

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"xunznux.top/repopilot/internal/core"
	"xunznux.top/repopilot/internal/tools"
)

// testRootAnswer
// 输入：本次模拟查询是否已经取得根目录证据 E1。
// 输出：模型返回的助手消息和独立写出的预期解析结果。
// 逻辑简述：分别提供有依据的目录结论和无依据时的缺口，避免测试通过调用待测解析器构造期望值。
func testRootAnswer(hasEvidence bool) (core.Message, answerCandidate) {
	reply := core.Message{Role: core.RoleAssistant, ResponseMeta: &core.ResponseMeta{FinishReason: "stop"}}
	if !hasEvidence {
		reply.Content = `{"claims":[],"unknowns":["缺少根目录证据"]}`
		return reply, answerCandidate{Claims: []candidateClaim{}, Unknowns: []string{"缺少根目录证据"}}
	}
	reply.Content = `{"claims":[{"text":"存在路径「compose/」","evidence_ids":["E1"]}],"unknowns":[]}`
	return reply, answerCandidate{
		Claims:   []candidateClaim{{Text: "存在路径「compose/」", EvidenceIDs: []string{"E1"}}},
		Unknowns: []string{},
	}
}

// TestRunLoopAnswerFormat
// 输入：首轮取得 E1，第二轮正常停止，分别返回路径结论、未知编号、越出证据范围的结论或纯文本。
// 输出：A 转为目录事实，B 返回引用错误，C 只保留材料缺口，D 返回格式错误。四组均保留完整工具轮次与实际消耗。
// 逻辑简述：固定同一个根目录结果，只改变模型的最终正文，区分结构解析、编号反查和内容核验。
func TestRunLoopAnswerFormat(t *testing.T) {
	for _, tc := range []struct {
		name     string // 课堂案例及本次核对的边界。
		content  string // 无工具调用且正常停止的助手正文。
		wantErr  error  // nil 表示正常返回，是否有可确认的事实另行断言。
		wantFact bool   // true 表示根目录清单直接支持该路径。
	}{
		{"A 目录位置", `{"claims":[{"text":"compose 位于根目录下的 compose/","evidence_ids":["E1"]}],"unknowns":[]}`, nil, true},
		{"B 未登记编号", `{"claims":[{"text":"compose 位于根目录下的 compose/","evidence_ids":["E9"]}],"unknowns":[]}`, errInvalidCitation, false},
		{"C 无实现依据", `{"claims":[{"text":"compose 内部采用 DAG 实现并发调度","evidence_ids":["E1"]}],"unknowns":[]}`, nil, false},
		{"D 纯文本", "查询成功，compose 位于根目录下。", errInvalidAnswerFormat, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			scope, history := testAskInput()
			generations, calls := 0, 0
			state := testRoundState(12, func(context.Context) (core.ToolResult, error) {
				calls++
				return core.ToolResult{Code: "OK", Evidence: []core.Evidence{{
					Kind: "tree", Repo: scope.Repos[0].Name, SHA: scope.Repos[0].SHA, Path: ".", Text: "compose/",
				}}}, nil
			})
			state.scope, state.messages, state.modelRemaining = scope, history, 2
			model := loopModelFunc(func(context.Context, []core.Message, core.Options) (core.Message, error) {
				generations++
				if generations == 1 {
					return roundAssistant("call_001"), nil
				}
				return core.Message{Role: core.RoleAssistant, Content: tc.content, ResponseMeta: &core.ResponseMeta{FinishReason: "stop"}}, nil
			})
			got, err := state.runLoop(t.Context(), model, []core.ToolSpec{tools.ListTreeSpec()})
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) || !reflect.DeepEqual(got, answerCandidate{}) {
					t.Fatalf("应返回零值与 %v，得到 %v", tc.wantErr, err)
				}
			} else if tc.wantFact {
				_, want := testRootAnswer(true)
				if err != nil || !reflect.DeepEqual(got, want) {
					t.Fatalf("应只返回程序根据 E1 生成的路径事实，得到错误 %v", err)
				}
			} else if err != nil || got.Claims == nil || len(got.Claims) != 0 || len(got.Unknowns) != 1 || strings.Contains(got.Unknowns[0], "DAG") {
				t.Fatalf("目录清单无法证明调度方式，应删除结论并安全说明缺口，得到错误 %v", err)
			}
			if _, ok := state.evidence.lookup("E1"); !ok || len(state.evidence.trees) != 1 ||
				generations != 2 || calls != 1 || state.modelRemaining != 0 || state.tools.remaining != 11 ||
				len(state.messages) != 3 || state.messages[2].ToolCallID != "call_001" {
				t.Fatal("解析与引用核验不得重发请求、撤销已有证据或把候选答案写入工具历史")
			}
		})
	}
}

// TestParseAnswerCandidate
// 输入：多条结论、多个未知项，含重复引用、带空格的编号和 JSON 转义。
// 输出：保留解码后的字符串值、顺序和重复项，允许多条结论复用同一证据。
// 逻辑简述：用不会精确命中 E1 的写法检查解析层没有擅自修正编号，也没有提前核验证据。
func TestParseAnswerCandidate(t *testing.T) {
	content := `
	{
	  "unknowns": ["缺少源码", " 缺少测试 "],
	  "claims": [
	    {"text":" 根目录有 compose/ ","evidence_ids":["E1"," E1 ","E01","E1"]},
	    {"evidence_ids":["E\u0031","call_001"],"text":"第二条结论"}
	  ]
	} `
	want := answerCandidate{
		Claims: []candidateClaim{
			{Text: " 根目录有 compose/ ", EvidenceIDs: []string{"E1", " E1 ", "E01", "E1"}},
			{Text: "第二条结论", EvidenceIDs: []string{"E1", "call_001"}},
		},
		Unknowns: []string{"缺少源码", " 缺少测试 "},
	}
	got, err := parseAnswerCandidate(content)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("多条结论和未知项应完整保留，得到错误 %v", err)
	}
}

// TestParseAnswerCandidateRejected
// 输入：异常 JSON、缺失或冲突字段、部分有效的结论和错误的数组元素。
// 输出：均返回零值与可分类的格式错误，不回显模型提供的字段名、正文或证据编号。
// 逻辑简述：区分空数组、缺失和 null，分别检验解码失败和解码后的逐项检查。
func TestParseAnswerCandidateRejected(t *testing.T) {
	const valid = `{"claims":[],"unknowns":["private"]}`
	for _, tc := range []struct {
		name    string // 违反的输入约束。
		content string // 模拟模型的最终正文，private 用于检查错误脱敏。
	}{
		{"空输入", ""},
		{"纯文本", "private"},
		{"代码围栏", "```json\n" + valid + "\n```"},
		{"尾随说明", valid + " private"},
		{"两个对象", valid + valid},
		{"非法编码", "{\"claims\":[],\"unknowns\":[\"\xff\"]}"},
		{"顶层数组", "[" + valid + "]"},
		{"顶层空值", "null"},
		{"缺少 claims", `{"unknowns":["private"]}`},
		{"缺少 unknowns", `{"claims":[{"text":"private","evidence_ids":["E1"]}]}`},
		{"claims 为 null", `{"claims":null,"unknowns":["private"]}`},
		{"unknowns 为 null", `{"claims":[{"text":"private","evidence_ids":["E1"]}],"unknowns":null}`},
		{"均为空数组", `{"claims":[],"unknowns":[]}`},
		{"额外运行状态", `{"claims":[],"unknowns":["private"],"status":"answered"}`},
		{"模型自行提供证据", `{"claims":[{"text":"private","evidence_ids":["E9"]}],"unknowns":[],"evidence":[{"id":"E9"}]}`},
		{"模型填写运行编号", `{"claims":[],"unknowns":["private"],"run_id":"private"}`},
		{"未知字段名脱敏", `{"claims":[],"unknowns":["缺证"],"private":true}`},
		{"字段大小写", `{"Claims":[],"unknowns":["private"]}`},
		{"重复键", `{"claims":[],"claims":[],"unknowns":["private"]}`},
		{"空结论项", `{"claims":[null],"unknowns":["private"]}`},
		{"缺少正文", `{"claims":[{"evidence_ids":["private"]}],"unknowns":[]}`},
		{"空白正文", `{"claims":[{"text":"\t　","evidence_ids":["private"]}],"unknowns":[]}`},
		{"结论附带额外链接", `{"claims":[{"text":"private","evidence_ids":["E1"],"url":"private"}],"unknowns":[]}`},
		{"嵌套重复键", `{"claims":[{"text":"private","te\u0078t":"重复","evidence_ids":["E1"]}],"unknowns":[]}`},
		{"缺少编号列表", `{"claims":[{"text":"private"}],"unknowns":[]}`},
		{"编号列表为空", `{"claims":[{"text":"private","evidence_ids":[]}],"unknowns":[]}`},
		{"编号列表为 null", `{"claims":[{"text":"private","evidence_ids":null}],"unknowns":[]}`},
		{"编号类型错误", `{"claims":[{"text":"private","evidence_ids":[1]}],"unknowns":[]}`},
		{"编号含 null", `{"claims":[{"text":"private","evidence_ids":["E1",null]}],"unknowns":[]}`},
		{"第二条结论编号空白", `{"claims":[{"text":"有效","evidence_ids":["E1"]},{"text":"private","evidence_ids":["E2"," "]}],"unknowns":[]}`},
		{"未知项含 null", `{"claims":[],"unknowns":["private",null]}`},
		{"未知项为空白", `{"claims":[],"unknowns":["private","\n "]}`},
		{"未知项类型错误", `{"claims":[],"unknowns":["private",false]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseAnswerCandidate(tc.content)
			if !errors.Is(err, errInvalidAnswerFormat) || !reflect.DeepEqual(got, answerCandidate{}) {
				t.Fatal("应返回可分类的格式错误和候选零值")
			}
			if strings.Contains(err.Error(), "private") {
				t.Fatal("错误不应携带模型原文")
			}
		})
	}
}
