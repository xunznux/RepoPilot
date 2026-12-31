package native

import (
	"context"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"reflect"
	"slices"
	"strings"
	"testing"

	"xunznux.top/repopilot/internal/core"
	"xunznux.top/repopilot/internal/tools"
)

// TestTaskEvidenceListTree
// 输入：同轮两次根目录调用，名称和实参相同，调用 ID 不同。注入本地目录读取函数。
// 输出：执行两次，各有一条关联原 ID 的消息，均引用仅含获准子项的 E1。
// 逻辑简述：从 D02 的未编号结果开始，分别检查回填正文、输入未被改写和任务内反查。
func TestTaskEvidenceListTree(t *testing.T) {
	repo := core.Repo{
		Name: "cloudwego/eino", SHA: "2a53e467b071335fc9010f829f7a9aae76743668",
		Allow: []string{"compose/", "schema/"},
	}
	scope := core.Scope{Repos: []core.Repo{repo}}
	reads := 0
	tool := tools.NewListTree(scope.Repos, func(_ context.Context, name, sha, dir string) (core.TreeListing, error) {
		reads++
		if name != repo.Name || sha != repo.SHA || dir != "." {
			t.Fatal("应查询锁定提交下的根目录")
		}
		return core.TreeListing{Entries: []core.TreeEntry{
			{Name: "schema", Mode: fs.ModeDir}, {Name: "hidden", Mode: fs.ModeDir}, {Name: "compose", Mode: fs.ModeDir},
		}}, nil
	})
	calls := []core.ToolCall{rootCall("call_001"), rootCall("call_002")}
	var ids taskCallIDs
	if err := ids.acceptBatch(calls); err != nil {
		t.Fatal(err)
	}

	var table taskEvidence
	for _, call := range calls {
		result, err := tool.Execute(t.Context(), scope, call.Function.Arguments)
		if err != nil || result.Code != "OK" || len(result.Evidence) != 1 || result.Evidence[0].ID != "" {
			t.Fatal("list_tree 应返回一条未编号的目录证据")
		}
		msg, err := table.recordEvidenceAndBuildMessage(call.ID, result)
		if err != nil {
			t.Fatal(err)
		}
		var body toolMessageContent
		if msg.Role != core.RoleTool || msg.ToolCallID != call.ID || json.Unmarshal([]byte(msg.Content), &body) != nil {
			t.Fatal("每次调用都应按原 ID 回填一条可解码的 tool 消息")
		}
		want := treeMessageEvidence{
			ID: "E1", Kind: "tree", Repo: repo.Name, SHA: repo.SHA, Path: ".", Text: "compose/\nschema/",
		}
		if body.Code != "OK" || body.Truncated || len(body.Evidence) != 1 || body.Evidence[0] != want {
			t.Fatal("两条消息应引用相同的 E1 并仅包含可见子项")
		}
		if result.Evidence[0].ID != "" {
			t.Fatal("任务编号写回了工具原始结果")
		}
	}
	entry, ok := table.lookup("E1")
	want := core.Evidence{ID: "E1", Kind: "tree", Repo: repo.Name, SHA: repo.SHA, Path: ".", Text: "compose/\nschema/"}
	if reads != 2 || !ok || entry.truncated || entry.evidence != want {
		t.Fatal("应执行两次并能从 E1 查回完整、可见的根目录证据")
	}
	for _, id := range []string{"", "E2", "E3", "e1", "E01", " E1 ", "call_001"} {
		if _, ok := table.lookup(id); ok {
			t.Errorf("意外接受未登记编号 %q", id)
		}
	}
}

// TestTaskEvidenceIdentity
// 输入：固定一份根目录结果，逐次只改变一个来源字段、可见清单或截断状态。
// 输出：不同证据各用新号。重复出现的目录即使摘要或排名变化也沿用旧号。
// 逻辑简述：核对同一结果内和后续结果中的编号顺序，再从任务表查回每条证据和截断标记。
func TestTaskEvidenceIdentity(t *testing.T) {
	root := core.Evidence{Kind: "tree", Repo: "cloudwego/eino", SHA: "sha-a", Path: ".", Text: "compose/"}
	otherRepo, otherSHA, otherPath, otherText, ranked := root, root, root, root, root
	otherRepo.Repo = "other/repo"
	otherSHA.SHA = "sha-b"
	otherPath.Path = "subdir"
	otherText.Text = "compose/\nschema/"
	ranked.RankBM25 = 1

	var table taskEvidence
	checkEvidenceIDs(t, &table, "a", core.ToolResult{
		Code: "OK", Evidence: []core.Evidence{root, otherRepo, root, otherSHA, otherPath, otherText},
	}, "E1", "E2", "E1", "E3", "E4", "E5")
	checkEvidenceIDs(t, &table, "b", core.ToolResult{
		Code: "OK", Truncated: true, Evidence: []core.Evidence{root},
	}, "E6")
	checkEvidenceIDs(t, &table, "c", core.ToolResult{
		Code: "OK", Summary: "再次列出目录", Evidence: []core.Evidence{ranked, otherSHA},
	}, "E1", "E3")

	for id, want := range map[string]core.Evidence{
		"E1": root, "E2": otherRepo, "E3": otherSHA, "E4": otherPath, "E5": otherText, "E6": root,
	} {
		entry, ok := table.lookup(id)
		want.ID = id
		if !ok || entry.evidence != want || entry.truncated != (id == "E6") {
			t.Errorf("%s 反查结果或完整性标记错误", id)
		}
	}
}

// TestTaskEvidenceIsolation
// 输入：两个独立任务各有一次成功查询，第二个任务先收到空集和可回填失败。
// 输出：两份表各自从 E1 开始，彼此查不到对方的清单，无证据的结果不占号。
// 逻辑简述：复用相同调用 ID，分别反查两个任务的 E1，检查编号作用域与工具实例无关。
func TestTaskEvidenceIsolation(t *testing.T) {
	var first, second taskEvidence
	root := core.Evidence{Kind: "tree", Repo: "cloudwego/eino", SHA: "sha-a", Path: ".", Text: "compose/"}
	checkEvidenceIDs(t, &first, "call_001", core.ToolResult{Code: "OK", Evidence: []core.Evidence{root}}, "E1")
	checkEvidenceIDs(t, &second, "a", core.ToolResult{Code: "EMPTY"})
	checkEvidenceIDs(t, &second, "b", core.ToolResult{Code: "BAD_ARGS", Summary: "缺少 path"})
	checkEvidenceIDs(t, &second, "c", core.ToolResult{Code: "TIMEOUT"})
	checkEvidenceIDs(t, &second, "d", core.ToolResult{Code: "UNAVAILABLE", Truncated: true})
	if _, ok := second.lookup("E1"); ok {
		t.Fatal("新任务在首次成功前不应有可引用证据")
	}
	root.Text = "schema/"
	checkEvidenceIDs(t, &second, "call_001", core.ToolResult{Code: "OK", Evidence: []core.Evidence{root}}, "E1")
	a, okA := first.lookup("E1")
	b, okB := second.lookup("E1")
	if !okA || !okB || a.evidence.Text != "compose/" || b.evidence.Text != "schema/" {
		t.Fatal("同号证据应按任务隔离")
	}
}

// TestTaskEvidenceFailure
// 输入：已有 E1 时尝试登记无效结果，含前项正常、后项错误和最终编码失败的情况。
// 输出：返回可分类的错误、消息零值，输入和已有表不变，下次成功仍使用 E2。
// 逻辑简述：在错误前后分别检查旧证据、未交付编号与下一次分配，防止部分登记或跳号。
func TestTaskEvidenceFailure(t *testing.T) {
	root := core.Evidence{Kind: "tree", Repo: "cloudwego/eino", SHA: "sha-a", Path: ".", Text: "compose/"}
	next := root
	next.Text = "schema/"
	preset, invalid, incomplete := next, next, next
	preset.ID = "private-id"
	invalid.Kind = "private-kind"
	incomplete.SHA = ""
	for _, tc := range []struct {
		name   string          // 本例触发的失败条件。
		id     string          // 工具结果要关联的原始调用 ID，纯空白表示缺号。
		result core.ToolResult // 工具返回的待登记内容，可能在最后一项或编码时才发现问题。
		want   error           // errMissingToolCallID 表示缺号，errInvalidToolResult 表示结果不可回填。
	}{
		{"缺调用编号", " ", core.ToolResult{Code: "OK", Evidence: []core.Evidence{next}}, errMissingToolCallID},
		{"成功无证据", "b", core.ToolResult{Code: "OK"}, errInvalidToolResult},
		{"失败夹带证据", "b", core.ToolResult{Code: "EMPTY", Evidence: []core.Evidence{next}}, errInvalidToolResult},
		{"工具预填编号", "b", core.ToolResult{Code: "OK", Evidence: []core.Evidence{next, preset}}, errInvalidToolResult},
		{"错误类型", "b", core.ToolResult{Code: "OK", Evidence: []core.Evidence{next, invalid}}, errInvalidToolResult},
		{"缺少提交", "b", core.ToolResult{Code: "OK", Evidence: []core.Evidence{next, incomplete}}, errInvalidToolResult},
		{"编码失败", "b", core.ToolResult{Code: "OK", Summary: "private-\xff", Evidence: []core.Evidence{next}}, errInvalidToolResult},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var table taskEvidence
			checkEvidenceIDs(t, &table, "a", core.ToolResult{Code: "OK", Evidence: []core.Evidence{root}}, "E1")
			before := slices.Clone(tc.result.Evidence)
			msg, err := table.recordEvidenceAndBuildMessage(tc.id, tc.result)
			if !errors.Is(err, tc.want) || strings.Contains(err.Error(), "private") || !reflect.DeepEqual(msg, core.Message{}) {
				t.Fatal("应返回脱敏的分类错误和消息零值")
			}
			if !reflect.DeepEqual(tc.result.Evidence, before) {
				t.Fatal("失败时改写了工具输入")
			}
			old, ok := table.lookup("E1")
			if _, leaked := table.lookup("E2"); leaked || !ok || old.evidence.Text != root.Text {
				t.Fatal("失败后不应改写 E1 或登记 E2")
			}
			checkEvidenceIDs(t, &table, "c", core.ToolResult{Code: "OK", Evidence: []core.Evidence{next}}, "E2")
		})
	}
}

// checkEvidenceIDs
// 输入：任务表、调用 ID、工具结果与按原顺序预期的全部证据编号。
// 输出：消息配对、正文中的编号或输入保护不符合约定时令测试失败。
// 逻辑简述：从生成的消息解码，逐项比较，避免只检查任务表而漏掉回填错号。
func checkEvidenceIDs(t *testing.T, table *taskEvidence, id string, result core.ToolResult, want ...string) {
	t.Helper()
	before := slices.Clone(result.Evidence)
	msg, err := table.recordEvidenceAndBuildMessage(id, result)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(result.Evidence, before) || msg.Role != core.RoleTool || msg.ToolCallID != id {
		t.Fatal("回填改写了输入或未按原始编号配对")
	}
	var body toolMessageContent
	if err := json.Unmarshal([]byte(msg.Content), &body); err != nil || body.Code != result.Code ||
		body.Truncated != result.Truncated || len(body.Evidence) != len(want) {
		t.Fatal("消息正文应保留结果状态、截断标记与证据数量")
	}
	for i, id := range want {
		if body.Evidence[i].ID != id {
			t.Errorf("证据下标 %d 得到 %q，期望 %q", i, body.Evidence[i].ID, id)
		}
	}
}
