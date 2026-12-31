package tools_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"xunznux.top/repopilot/internal/core"
	"xunznux.top/repopilot/internal/tools"
)

func treeRepo() core.Repo {
	return core.Repo{
		Name: "cloudwego/eino", SHA: strings.Repeat("a", 40),
		Allow: []string{"README.md", "compose/", "flow/agent/react/"},
	}
}

func singleRepo(repo core.Repo) core.Scope {
	return core.Scope{Repos: []core.Repo{repo}}
}

type treeStub struct {
	calls   int              // 读目录的次数，用于检查非法请求是否提前返回。
	listing core.TreeListing // 模拟数据源返回的直接子项和截断标记。
	err     error            // 随目录数据一同返回的模拟错误，nil 表示读取成功。
}

func (s *treeStub) readDir(context.Context, string, string, string) (core.TreeListing, error) {
	s.calls++
	return s.listing, s.err
}

func TestListTreeRejectsBeforeRead(t *testing.T) {
	repo := treeRepo()
	source := &treeStub{}
	tool := tools.NewListTree([]core.Repo{repo}, source.readDir)
	r := tools.NewRegistry()
	if err := r.Register(tool); err != nil {
		t.Fatal(err)
	}
	registered, err := r.Lookup("list_tree")
	if err != nil {
		t.Fatal(err)
	}
	// 注册表只负责查找。直接调用也必须经过同样的参数校验和授权判断。
	for _, tc := range []struct {
		raw  string // 应在读取目录前被拒绝的原始参数。
		code string // 预期状态，BAD_ARGS 表示参数格式有误，FORBIDDEN 表示无权列举目标路径。
	}{
		{`{}`, "BAD_ARGS"},
		{`{"path":""}`, "BAD_ARGS"},
		{`{"path":".","sha":"private"}`, "BAD_ARGS"},
		{`{"path":".","path":"private"}`, "BAD_ARGS"},
		{`{"path":"private"}`, "FORBIDDEN"},
		{`{"path":"compose_extra"}`, "FORBIDDEN"},
		{`{"path":"private/../compose"}`, "FORBIDDEN"},
		{`{"path":"compose/\u002e\u002e/private"}`, "FORBIDDEN"},
		{`{"path":"README.md"}`, "FORBIDDEN"},
	} {
		for _, entry := range []core.Tool{tool, registered} {
			got, err := entry.Execute(t.Context(), singleRepo(repo), json.RawMessage(tc.raw))
			if err != nil || got.Code != tc.code || got.Retryable != (tc.code == "BAD_ARGS") ||
				got.Summary == "" || strings.Contains(got.Summary, "private") ||
				len(got.Evidence) != 0 || got.Truncated || source.calls != 0 {
				t.Fatalf("%s 应在读取前返回 %s，得到 %+v，错误 %v，读取 %d 次", tc.raw, tc.code, got, err, source.calls)
			}
		}
	}
}

func TestListTreeEnforcesLockedScope(t *testing.T) {
	repo := treeRepo()
	source := &treeStub{}
	tool := tools.NewListTree([]core.Repo{repo}, source.readDir)
	// 构造后修改原切片，不能扩大已装配工具的权限上限。
	repo.Allow[0] = "private/"
	other, changed, empty := treeRepo(), treeRepo(), treeRepo()
	broader, invalid, mixed := treeRepo(), treeRepo(), treeRepo()
	other.Name = "other/eino"
	changed.SHA = strings.Repeat("b", 40)
	empty.Allow = nil
	broader.Allow = []string{"flow/"}
	invalid.Allow = []string{"compose/../private/"}
	mixed.Allow = []string{"compose/", "private/"}
	for name, scope := range map[string]core.Scope{
		"空范围":     {},
		"多仓":      {Repos: []core.Repo{treeRepo(), other}},
		"未锁定仓库":   singleRepo(other),
		"提交不匹配":   singleRepo(changed),
		"缺少授权":    singleRepo(empty),
		"上移到父目录":  singleRepo(broader),
		"授权含跳转":   singleRepo(invalid),
		"改写原授权":   singleRepo(repo),
		"仅部分规则合法": singleRepo(mixed),
	} {
		t.Run(name, func(t *testing.T) {
			got, err := tool.Execute(t.Context(), scope, json.RawMessage(`{"path":"."}`))
			if err != nil || got.Code != "FORBIDDEN" || got.Retryable || len(got.Evidence) > 0 || source.calls != 0 {
				t.Fatalf("应拒绝且不读取，得到 %+v，%v，读取 %d 次", got, err, source.calls)
			}
		})
	}
}

func TestListTreeNavigation(t *testing.T) {
	repo := treeRepo()
	repo.IndexInclude = []string{} // 不入库不影响读取权限。
	scope := singleRepo(repo)
	source := &treeStub{}
	tool := tools.NewListTree([]core.Repo{repo}, source.readDir)
	dir := func(name string) core.TreeEntry { return core.TreeEntry{Name: name, Mode: fs.ModeDir} }
	for i, tc := range []struct {
		path    string           // 本次导航请求的目录。
		entries []core.TreeEntry // 模拟数据源返回的未过滤子项。
		want    string           // 权限过滤和排序后预期写入证据的文本。
	}{
		{".", []core.TreeEntry{dir("flow"), dir("hidden"), dir("compose"), {Name: "README.md"}}, "README.md\ncompose/\nflow/"},
		{"flow", []core.TreeEntry{dir("retriever"), dir("agent")}, "agent/"},
		{"flow/agent", []core.TreeEntry{dir("multiagent"), dir("react"), {Name: "utils.go"}}, "react/"},
		{"flow/agent/react", []core.TreeEntry{{Name: "ok.go"}, {Name: "../private"}, {Name: "link", Mode: fs.ModeSymlink}}, "ok.go"},
	} {
		source.listing = core.TreeListing{Entries: tc.entries}
		raw, err := json.Marshal(map[string]string{"path": tc.path})
		if err != nil {
			t.Fatal(err)
		}
		got, err := tool.Execute(t.Context(), scope, raw)
		want := core.Evidence{Kind: "tree", Repo: repo.Name, SHA: repo.SHA, Path: tc.path, Text: tc.want}
		if err != nil || got.Code != "OK" || got.Truncated || !slices.Equal(got.Evidence, []core.Evidence{want}) || source.calls != i+1 {
			t.Fatalf("列出 %s 期望 %+v，得到 %+v，%v，读取 %d 次", tc.path, want, got, err, source.calls)
		}
	}
	got, err := tool.Execute(t.Context(), scope, json.RawMessage(`{"path":"flow/agent/multiagent"}`))
	if err != nil || got.Code != "FORBIDDEN" || source.calls != 4 || !slices.Equal(repo.Allow, treeRepo().Allow) {
		t.Fatalf("连续导航不能扩大权限，得到 %+v，%v，读取 %d 次", got, err, source.calls)
	}
}

func TestListTreeBindsEachCall(t *testing.T) {
	first := treeRepo()
	second := core.Repo{Name: "Tencent/WeKnora", SHA: strings.Repeat("b", 40), Allow: []string{"docs/"}}
	var reads [][3]string
	tool := tools.NewListTree([]core.Repo{first, second}, func(ctx context.Context, repo, sha, dir string) (core.TreeListing, error) {
		reads = append(reads, [3]string{repo, sha, dir})
		return core.TreeListing{Entries: []core.TreeEntry{
			{Name: "visible.go"}, {Name: "hidden.go"}, {Name: "secret", Mode: fs.ModeDir},
		}}, nil
	})
	r := tools.NewRegistry()
	if err := r.Register(tool); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r.Specs(), []core.ToolSpec{tools.ListTreeSpec()}) {
		t.Fatal("注册表和 doctor 应当共用同一份声明")
	}
	call := core.FunctionCall{Name: "list_tree", Arguments: json.RawMessage(`{"path":"compose"}`)}
	entry, err := r.Lookup(call.Name)
	if err != nil {
		t.Fatal(err)
	}
	// 清单允许整个目录，本次任务进一步限制到单文件。只按锁清单过滤会泄露同级文件。
	first.Allow = []string{"compose/visible.go"}
	got, err := entry.Execute(t.Context(), singleRepo(first), call.Arguments)
	if err != nil || got.Code != "OK" || len(got.Evidence) != 1 || got.Evidence[0].Text != "visible.go" {
		t.Fatalf("任务范围未生效：%+v，%v", got, err)
	}
	got, err = entry.Execute(t.Context(), singleRepo(second), json.RawMessage(`{"path":"docs"}`))
	if err != nil || got.Code != "OK" || len(got.Evidence) != 1 || got.Evidence[0].Repo != second.Name || got.Evidence[0].SHA != second.SHA || got.Evidence[0].Path != "docs" {
		t.Fatalf("第二次调用未切换仓库和提交：%+v，%v", got, err)
	}
	want := [][3]string{{first.Name, first.SHA, "compose"}, {second.Name, second.SHA, "docs"}}
	if !slices.Equal(reads, want) {
		t.Fatalf("读目录实参 %v，希望 %v", reads, want)
	}
}

func TestListTreeConcurrentScopes(t *testing.T) {
	// 两个任务共享同一工具和同一份目录数据，只有各自获准展示的文件不同。
	listing := core.TreeListing{Entries: []core.TreeEntry{{Name: "a.go"}, {Name: "b.go"}}}
	tool := tools.NewListTree([]core.Repo{treeRepo()}, func(context.Context, string, string, string) (core.TreeListing, error) {
		return listing, nil
	})
	for _, name := range []string{"a.go", "b.go"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			repo := treeRepo()
			repo.Allow = []string{"compose/" + name}
			got, err := tool.Execute(t.Context(), singleRepo(repo), json.RawMessage(`{"path":"compose"}`))
			if err != nil || got.Code != "OK" || len(got.Evidence) != 1 || got.Evidence[0].Text != name {
				t.Fatalf("本次只允许展示 %s，得到 %+v，%v", name, got, err)
			}
		})
	}
}

func TestListTreeFiltersBeforeLimit(t *testing.T) {
	repo := treeRepo()
	source := &treeStub{}
	tool := tools.NewListTree([]core.Repo{repo}, source.readDir)
	// 不可见项和重复项都不能挤占名额。逆序输入的最后一项必须排在首位。
	for _, n := range []int{100, 101} {
		entries := []core.TreeEntry{{Name: "hidden", Mode: fs.ModeSymlink}, {Name: "file001.go"}}
		for i := n - 1; i >= 0; i-- {
			entries = append(entries, core.TreeEntry{Name: fmt.Sprintf("file%03d.go", i)})
		}
		source.listing = core.TreeListing{Entries: entries}
		got, err := tool.Execute(t.Context(), singleRepo(repo), json.RawMessage(`{"path":"compose"}`))
		if err != nil || got.Code != "OK" || got.Truncated != (n > 100) || len(got.Evidence) != 1 {
			t.Fatalf("%d 个可见项的截断错误：%+v，%v", n, got, err)
		}
		names := strings.Split(got.Evidence[0].Text, "\n")
		if len(names) != 100 || names[0] != "file000.go" || names[99] != "file099.go" || !slices.IsSorted(names) ||
			strings.Contains(got.Evidence[0].Text, "hidden") {
			t.Fatalf("可见项或顺序错误：%v", names)
		}
	}
}

func TestListTreeIncompleteAndEmpty(t *testing.T) {
	repo := treeRepo()
	source := &treeStub{}
	tool := tools.NewListTree([]core.Repo{repo}, source.readDir)
	for _, tc := range []struct {
		dir       string // 模拟根目录中唯一返回的子目录名。
		truncated bool   // 上游是否截断，工具应保留同一标记。
		code      string // 预期状态，OK 有可见项，EMPTY 确认无可见项，UNAVAILABLE 因截断无法确认。
	}{
		{"other", false, "EMPTY"},
		{"other", true, "UNAVAILABLE"},
		{"compose", true, "OK"},
	} {
		source.listing = core.TreeListing{Entries: []core.TreeEntry{{Name: tc.dir, Mode: fs.ModeDir}}, Truncated: tc.truncated}
		got, err := tool.Execute(t.Context(), singleRepo(repo), json.RawMessage(`{"path":"."}`))
		if err != nil || got.Code != tc.code || got.Truncated != tc.truncated || (got.Code != "OK" && len(got.Evidence) > 0) ||
			strings.Contains(got.Summary, "other") {
			t.Fatalf("输入 %+v，得到 %+v，%v", tc, got, err)
		}
	}
}

func TestListTreeReadFailure(t *testing.T) {
	repo := treeRepo()
	scope := singleRepo(repo)
	raw := json.RawMessage(`{"path":"."}`)
	source := &treeStub{listing: core.TreeListing{Entries: []core.TreeEntry{{Name: "compose", Mode: fs.ModeDir}}}}
	tool := tools.NewListTree([]core.Repo{repo}, source.readDir)
	for _, tc := range []struct {
		err   error  // 模拟目录读取失败的原因，可能同时包含多个错误。
		code  string // 预期状态，TIMEOUT 读取超时，FORBIDDEN 权限拒绝，RATE_LIMITED 限流，UNAVAILABLE 其他读取失败。
		retry bool   // 预期工具是否将这次失败标为可重试。
	}{
		{context.DeadlineExceeded, "TIMEOUT", true},
		{fs.ErrPermission, "FORBIDDEN", false},
		{errors.Join(fs.ErrPermission, context.DeadlineExceeded), "FORBIDDEN", false},
		{errors.Join(fs.ErrPermission, &core.RateLimitError{RetryAfter: time.Second}), "FORBIDDEN", false},
		{&core.RateLimitError{RetryAfter: time.Second}, "RATE_LIMITED", true},
		{errors.New("private"), "UNAVAILABLE", false},
	} {
		source.err = fmt.Errorf("private: %w", tc.err)
		got, err := tool.Execute(t.Context(), scope, raw)
		if err != nil || got.Code != tc.code || got.Retryable != tc.retry || len(got.Evidence) != 0 || strings.Contains(got.Summary, "private") {
			t.Fatalf("不能回显后端错误或交出部分证据：%+v，%v", got, err)
		}
		if tc.code == "RATE_LIMITED" && got.RetryAfter != time.Second || tc.code != "RATE_LIMITED" && got.RetryAfter != 0 {
			t.Fatal("只有确认限流时才能保留上游等待时长")
		}
	}
	got, err := tools.NewListTree([]core.Repo{repo}, nil).Execute(t.Context(), scope, raw)
	if err != nil || got.Code != "UNAVAILABLE" {
		t.Fatalf("数据源缺失：%+v，%v", got, err)
	}
}

func TestListTreeCancellation(t *testing.T) {
	repo := treeRepo()
	scope := singleRepo(repo)
	raw := json.RawMessage(`{"path":"."}`)
	for _, stage := range []string{"before", "during", "source"} {
		t.Run(stage, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			calls := 0
			tool := tools.NewListTree([]core.Repo{repo}, func(readCtx context.Context, _, _, _ string) (core.TreeListing, error) {
				calls++
				if stage == "source" {
					return core.TreeListing{}, fmt.Errorf("private: %w", errors.Join(context.Canceled, &core.RateLimitError{RetryAfter: time.Second}))
				}
				cancel()
				if readCtx.Err() == nil {
					t.Fatal("数据源未收到取消信号")
				}
				return core.TreeListing{Entries: []core.TreeEntry{{Name: "compose", Mode: fs.ModeDir}}}, nil
			})
			wantCalls := 1
			if stage == "before" {
				cancel()
				wantCalls = 0
			}
			got, err := tool.Execute(ctx, scope, raw)
			if !errors.Is(err, context.Canceled) || !reflect.DeepEqual(got, core.ToolResult{}) || calls != wantCalls {
				t.Fatalf("取消应返回原错误和零值，得到 %+v，%v，读取 %d 次", got, err, calls)
			}
		})
	}
}
