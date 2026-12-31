package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"testing"

	"xunznux.top/repopilot/internal/core"
)

// TestWriteAskAnswer
// 输入：已装配的根目录查询结果，以及缺证、部分回答和异常终止的合成答复。
// 输出：每次只写一份 JSON，保留运行时给出的编号、顺序和缺口，空集合仍为数组。
// 逻辑简述：用独立的 JSON 样例逐层比较全部字段，避免反序列化回生产结构体时忽略多发的字段。
func TestWriteAskAnswer(t *testing.T) {
	const rootURL = "https://github.com/cloudwego/eino/tree/" + askCommit
	const rootFields = `"kind":"tree","repo":"cloudwego/eino","sha":"` + askCommit + `","path":".","url":"` + rootURL + `"`
	const rootJSON = `{"id":"E1",` + rootFields + `}`
	const composeJSON = `{"id":"E2","kind":"tree","repo":"cloudwego/eino","sha":"` + askCommit + `","path":"compose","url":"` + rootURL + `/compose"}`

	answer, err := queryAskRoot(t, askAnswer)
	if err != nil || answer.RunID == "" || len(answer.Evidence) != 1 {
		t.Fatalf("根目录查询应先取得一份已核验证据，错误 %v", err)
	}
	// 模拟内部保留了原文和排名的情况。即使有值，命令也只能输出用于回查的定位。
	root := answer.Evidence[0]
	root.Text, root.Blob, root.Symbol = "private-listing", "private-blob", "private-symbol"
	root.Start, root.End, root.RankBM25, root.RankDense, root.RRFScore = 1, 10, 3, 4, 0.5
	root.Number, root.RetrievedAt, root.MergedAt, root.MergeCommitSHA = 7, "retrieved", "merged", "commit"
	answer.Evidence[0] = root
	compose := core.Evidence{ID: "E2", Kind: "tree", Repo: root.Repo, SHA: askCommit, Path: "compose", URL: rootURL + "/compose"}
	// 假设同一路径的截断清单和完整清单分别登记为 E1、E3。两份定位相同，编号仍要区分。
	anotherRoot := core.Evidence{ID: "E3", Kind: "tree", Repo: root.Repo, SHA: askCommit, Path: ".", URL: rootURL}
	for _, tc := range []struct {
		name   string      // 答复的交付场景。
		answer core.Answer // 运行时已决定哪些结论与定位允许交付。
		want   string      // 完整公开协议，独立于命令包的 JSON 类型。
	}{
		{
			"完整回答只暴露目录定位", answer,
			`{"run_id":"` + answer.RunID + `","status":"answered","stop_reason":"complete",
				"claims":[{"text":"存在路径「compose/」","evidence_ids":["E1"]}],"evidence":[` + rootJSON + `],"unknowns":[]}`,
		},
		{
			"引用顺序与证据登记顺序不同",
			core.Answer{RunID: "a", Status: "answered", StopReason: "complete",
				Claims:   []core.Claim{{Text: "存在路径「compose/」", EvidenceIDs: []string{"E3", "E1"}}},
				Evidence: []core.Evidence{root, anotherRoot}},
			`{"run_id":"a","status":"answered","stop_reason":"complete",
				"claims":[{"text":"存在路径「compose/」","evidence_ids":["E3","E1"]}],
				"evidence":[` + rootJSON + `,{"id":"E3",` + rootFields + `}],"unknowns":[]}`,
		},
		{
			"正常缺证保留空数组",
			core.Answer{RunID: "b", Status: "abstained", StopReason: "insufficient_evidence", Unknowns: []string{"缺少目录证据"}},
			`{"run_id":"b","status":"abstained","stop_reason":"insufficient_evidence",
				"claims":[],"evidence":[],"unknowns":["缺少目录证据"]}`,
		},
		{
			"部分回答共用原编号并保留缺口顺序",
			core.Answer{RunID: "c", Status: "partial", StopReason: "insufficient_evidence",
				Claims: []core.Claim{
					{Text: "存在路径「compose/tool_node.go」", EvidenceIDs: []string{"E2"}},
					{Text: "存在路径「compose/graph.go」", EvidenceIDs: []string{"E2"}},
				},
				Evidence: []core.Evidence{compose}, Unknowns: []string{"缺少 \"Invoke\" 源码", "缺少测试\n无法确认默认行为"}},
			`{"run_id":"c","status":"partial","stop_reason":"insufficient_evidence",
				"claims":[{"text":"存在路径「compose/tool_node.go」","evidence_ids":["E2"]},
					{"text":"存在路径「compose/graph.go」","evidence_ids":["E2"]}],
				"evidence":[` + composeJSON + `],"unknowns":["缺少 \"Invoke\" 源码","缺少测试\n无法确认默认行为"]}`,
		},
		{
			"第三次生成失败仍保留两个定位",
			core.Answer{RunID: "demo-02", Status: "failed", StopReason: "dependency_error", Evidence: []core.Evidence{root, compose}},
			`{"run_id":"demo-02","status":"failed","stop_reason":"dependency_error",
				"claims":[],"evidence":[` + rootJSON + `,` + composeJSON + `],"unknowns":[]}`,
		},
		{
			"越权时运行时已收起全部定位",
			core.Answer{RunID: "e", Status: "failed", StopReason: "forbidden"},
			`{"run_id":"e","status":"failed","stop_reason":"forbidden","claims":[],"evidence":[],"unknowns":[]}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := writeAskAnswer(&buf, tc.answer); err != nil {
				t.Fatal(err)
			}
			if !bytes.HasSuffix(buf.Bytes(), []byte("\n")) {
				t.Fatal("答复末尾应换行，便于下游按行读取")
			}
			var got, want any
			if err := json.Unmarshal([]byte(tc.want), &want); err != nil {
				t.Fatalf("测试预期不是合法 JSON，错误 %v", err)
			}
			// Unmarshal 会拒绝第二个对象或混入的诊断文本。比较对象时不依赖键的排列顺序。
			if err := json.Unmarshal(buf.Bytes(), &got); err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("公开字段、编号或数组与约定不符，错误 %v，得到 %s", err, buf.Bytes())
			}
		})
	}
	if answer.Evidence[0] != root {
		t.Fatal("选择公开字段时不能清空内部证据")
	}
}

// TestWriteAskAnswerUnsupportedEvidence
// 输入：第一份是目录，第二份没有对应的公开结构。
// 输出：返回错误，目标中没有半份答复。
// 逻辑简述：防止以后接入其他证据时静默丢掉定位字段，或留下指向被跳过证据的结论。
func TestWriteAskAnswerUnsupportedEvidence(t *testing.T) {
	answer := core.Answer{RunID: "demo-03", Status: "failed", StopReason: "dependency_error",
		Evidence: []core.Evidence{{ID: "E1", Kind: "tree"}, {ID: "E2", Kind: "unknown"}}}
	var buf bytes.Buffer
	if err := writeAskAnswer(&buf, answer); err == nil || buf.Len() != 0 {
		t.Fatal("遇到不支持的证据类型应在编码前返回错误")
	}
}

// TestWriteAskAnswerClosedPipe
// 输入：运行已正常完成，但下游已经关闭管道。
// 输出：保留写入错误，供调用方单独处理。
// 逻辑简述：模拟使用管道消费 JSON 时读端提前退出，避免把未送达的结果报告为写入成功。
func TestWriteAskAnswerClosedPipe(t *testing.T) {
	reader, writer := io.Pipe()
	reader.Close()
	defer writer.Close()
	answer := core.Answer{RunID: "demo-04", Status: "abstained", StopReason: "insufficient_evidence", Unknowns: []string{"缺少依据"}}
	if err := writeAskAnswer(writer, answer); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("应保留管道写入失败的原因，得到 %v", err)
	}
}
