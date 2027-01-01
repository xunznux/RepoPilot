package native

import (
	"reflect"
	"slices"
	"testing"

	"xunznux.top/repopilot/internal/core"
)

// TestTreeFactText
// 输入：Eino 的目录清单和结论原句，每次改变来源、父目录、直接子项或句意。
// 输出：仅直接列出的路径可以转成标准句。不同版本、同名后缀、错误层级和额外推论都不能通过。
// 逻辑简述：对照完整返回值，确保程序没有截取否定句中的路径，也没有把异常路径清理成合法形式。
func TestTreeFactText(t *testing.T) {
	scope, _ := testAskInput()
	repo := scope.Repos[0]
	repo.Allow = []string{"README.md", "compose/", "schema/", "flow/agent/react/"}
	const root = "存在路径「compose/」"
	const file = "存在路径「compose/tool_node.go」"
	for _, tc := range []struct {
		name string // 本组验证的边界。
		dir  string // 证据中的父目录，根目录为 "."。
		list string // 直接子项清单，每行一项。
		text string // 模型原句。
		want string // 期望应用生成的标准句，空串表示证据不足。
	}{
		{"根目录", ".", "README.md\ncompose/\nschema/", root, root},
		{"句号不属于路径", ".", "compose/", root + "。", root},
		{"嵌套文件", "compose", "tool_node.go", file, file},
		{"多层目录", "flow/agent", "react/", "存在路径「flow/agent/react/」", "存在路径「flow/agent/react/」"},
		{"名称保留空格", "compose", "a b.go", "存在路径「compose/a b.go」", "存在路径「compose/a b.go」"},
		{"同名后缀", ".", "decompose/", root, ""},
		{"大小写不同", ".", "Compose/", root, ""},
		{"同名文件", ".", "compose", root, ""},
		{"同名不同父目录", "schema", "compose/", root, ""},
		{"子目录需要另查", ".", "compose/", file, ""},
		{"清单行不能跨层", ".", "compose/tool_node.go", file, ""},
		{"父目录不能跳转", "../compose", "tool_node.go", "存在路径「../compose/tool_node.go」", ""},
		{"句式边界不能来自文件名", "compose", "a」和「b", "存在路径「compose/a」和「b」", ""},
		{"不可打印字符", "compose", "a\tb", "存在路径「compose/a\tb」", ""},
		{"否定", ".", "compose/", "根目录没有 compose/", ""},
		{"未列出的子项", ".", "compose/", "不存在路径「workflow/」", ""},
		{"附加推断", ".", "compose/", root + "，内部使用 DAG", ""},
		{"不能拼接多个事实", ".", "compose/\nschema/", root + "和「schema/」", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := core.Evidence{Kind: "tree", Repo: repo.Name, SHA: repo.SHA, Path: tc.dir, Text: tc.list}
			got, ok := treeFactText(repo, []core.Evidence{source}, tc.text)
			if got != tc.want || ok != (tc.want != "") {
				t.Fatalf("路径事实或核验状态不符，预期可确认=%t，实际=%t", tc.want != "", ok)
			}
		})
	}
}

// TestTreeFactSources
// 输入：同一条结论引用多份证据，分别混入异仓、异版、其他类型或与结论无关的材料。
// 输出：无引用或任一引用不支持该路径时不能输出结论。
// 逻辑简述：将错误来源放在首尾分别检查，防止只查首个编号或只要一个匹配就放行。
func TestTreeFactSources(t *testing.T) {
	scope, _ := testAskInput()
	repo := scope.Repos[0]
	root := core.Evidence{Kind: "tree", Repo: repo.Name, SHA: repo.SHA, Path: ".", Text: "compose/"}
	otherRepo, otherSHA, otherKind, unrelated := root, root, root, root
	otherRepo.Repo = "other/repo"
	otherSHA.SHA = "other-sha"
	otherKind.Kind = "code"
	unrelated.Text = "decompose/"
	const text = "存在路径「compose/」"
	if got, ok := treeFactText(repo, nil, text); ok || got != "" {
		t.Fatal("空来源不能支持路径")
	}
	for _, other := range []core.Evidence{otherRepo, otherSHA, otherKind, unrelated} {
		for _, sources := range [][]core.Evidence{{other, root}, {root, other}} {
			if got, ok := treeFactText(repo, sources, text); ok || got != "" {
				t.Fatal("不能由一份正确材料替另一份不适用的来源背书")
			}
		}
	}
}

// TestCheckCitationsTreeFacts
// 输入：E1 为截断的根目录，E2 为完整清单。E2 有另一项，但首条结论只引用 E1。
// 输出：截断清单仍支持已见项，缺项不借用 E2。跨条复用、单条去重、原序号及原始材料均保留。
// 逻辑简述：核对逐条处理后的内容和顺序，避免扫描全表凑依据或将截断结果整体作废。
func TestCheckCitationsTreeFacts(t *testing.T) {
	scope, _ := testAskInput()
	repo := scope.Repos[0]
	repo.Allow = []string{"compose/", "schema/"}
	var table taskEvidence
	root := core.Evidence{Kind: "tree", Repo: repo.Name, SHA: repo.SHA, Path: ".", Text: "compose/"}
	table.registerTree(root, true)
	root.Text += "\nschema/"
	table.registerTree(root, false)
	before := slices.Clone(table.trees)
	candidate := answerCandidate{
		Claims: []candidateClaim{
			{Text: "存在路径「schema/」", EvidenceIDs: []string{"E1"}},
			{Text: "存在路径「compose/」", EvidenceIDs: []string{"E2", "E1", "E2"}},
			{Text: "存在路径「schema/」", EvidenceIDs: []string{"E2"}},
		},
		Unknowns: []string{"缺少源码"},
	}
	want := answerCandidate{
		Claims: []candidateClaim{
			{Text: "存在路径「compose/」", EvidenceIDs: []string{"E2", "E1"}},
			{Text: "存在路径「schema/」", EvidenceIDs: []string{"E2"}},
		},
		Unknowns: []string{"缺少源码", "第 1 条候选结论无法从所引目录清单直接确认，已移除。"},
	}
	got, err := table.checkCitations(repo, candidate)
	if err != nil || !reflect.DeepEqual(got, want) || !slices.Equal(table.trees, before) ||
		!slices.Equal(candidate.Claims[1].EvidenceIDs, []string{"E2", "E1", "E2"}) {
		t.Fatalf("核验应只使用各自引用的材料，并保留原始输入，得到错误 %v", err)
	}
}
