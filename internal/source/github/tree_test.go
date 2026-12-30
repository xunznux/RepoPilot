package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"xunznux.top/repopilot/internal/core"
	"xunznux.top/repopilot/internal/tools"
)

const (
	testRootSHA = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	testItemSHA = "cccccccccccccccccccccccccccccccccccccccc"
)

func testTreeReader(t *testing.T, repos []Repository, handler http.HandlerFunc) *TreeReader {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	reader := NewTreeReader(repos)
	reader.baseURL = server.URL
	return reader
}

func commitJSON(sha string) string {
	return fmt.Sprintf(`{"sha":%q,"commit":{"tree":{"sha":%q,"url":"https://example.invalid/tree"}},"files":[]}`, sha, testRootSHA)
}

func TestTreeReaderListRoot(t *testing.T) {
	repos, err := LoadLock("../../..")
	if err != nil {
		t.Fatal(err)
	}
	var repo core.Repo
	var locked []core.Repo
	for _, r := range repos {
		item := core.Repo{Name: r.Repo, SHA: r.SHA, Allow: r.Allow, IndexInclude: r.IndexInclude}
		locked = append(locked, item)
		if item.Name == "cloudwego/eino" {
			repo = item
		}
	}
	var calls atomic.Int32
	reader := testTreeReader(t, repos, func(w http.ResponseWriter, r *http.Request) {
		// 比较完整的 URI。Git Trees 只要出现 recursive 参数就会递归，即使值为 false。
		if r.Method != http.MethodGet || r.Header.Get("Authorization") != "" {
			t.Error("公开仓库应匿名 GET")
		}
		switch calls.Add(1) {
		case 1:
			if r.RequestURI != "/repos/cloudwego/eino/commits/"+repo.SHA {
				t.Error("第一步应按锁定提交获取根树 SHA")
			}
			// 响应中带有其他主机的 URL，下一跳仍须从固定的 API 地址构造。
			io.WriteString(w, commitJSON(repo.SHA))
		case 2:
			if r.RequestURI != "/repos/cloudwego/eino/git/trees/"+testRootSHA {
				t.Error("第二步应只按根树 SHA 读取一层")
			}
			// 模拟目录同时含越权项、重复项和链接。
			io.WriteString(w, `{"sha":"`+testRootSHA+`","truncated":false,"tree":[
				{"path":"compose","mode":"040000","type":"tree","sha":"`+testItemSHA+`"},
				{"path":"private","mode":"040000","type":"tree","sha":"`+testItemSHA+`"},
				{"path":"compose","mode":"040000","type":"tree","sha":"`+testItemSHA+`"},
				{"path":"schema","mode":"120000","type":"blob","sha":"`+testItemSHA+`"},
				{"path":"README.md","mode":"100644","type":"blob","sha":"`+testItemSHA+`"}
			]}`)
		default:
			t.Error("非递归列根目录无需逐个请求子项")
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	tool := tools.NewListTree(locked, reader.ReadDir)
	scope := core.Scope{Repos: []core.Repo{repo}}
	for _, tc := range []struct {
		raw  string // 传给 list_tree 的原始 JSON 实参。
		code string // 联网前预期返回的状态，BAD_ARGS 表示参数无效，FORBIDDEN 表示拒绝访问。
	}{
		{`{}`, "BAD_ARGS"},
		{`{"path":".","sha":"main"}`, "BAD_ARGS"},
		{`{"path":"compose/../private"}`, "FORBIDDEN"},
		{`{"path":"private"}`, "FORBIDDEN"},
	} {
		got, err := tool.Execute(t.Context(), scope, json.RawMessage(tc.raw))
		if err != nil || got.Code != tc.code || calls.Load() != 0 {
			t.Fatalf("应在 HTTP 前返回 %s，得到 %s，%v，请求 %d 次", tc.code, got.Code, err, calls.Load())
		}
	}
	got, err := tool.Execute(t.Context(), scope, json.RawMessage(`{"path":"."}`))
	want := core.Evidence{Kind: "tree", Repo: repo.Name, SHA: repo.SHA, Path: ".", Text: "README.md\ncompose/"}
	if err != nil || got.Code != "OK" || got.Truncated || !slices.Equal(got.Evidence, []core.Evidence{want}) || calls.Load() != 2 {
		t.Fatalf("根目录证据或请求次数错误，得到 %+v，%v，请求 %d 次", got, err, calls.Load())
	}
}

// TestTreeReaderBindsRevision
// 输入：未锁定的仓库或提交，以及越界或不规范的目录。
// 输出：每次都返回 fs.ErrPermission，HTTP 请求数为零。
// 逻辑简述：绕过工具直接调用读取器，并在构造后修改传入清单，验证授权上限不会被改写。
func TestTreeReaderBindsRevision(t *testing.T) {
	repos, err := loadTestLock(t, strings.Replace(testLock, `"schema/"`, `"schema/","flow/agent/react/"`, 1))
	if err != nil {
		t.Fatal(err)
	}
	reader := testTreeReader(t, repos, func(w http.ResponseWriter, r *http.Request) {
		t.Error("未绑定的仓库、提交或越界路径不能触发请求")
		w.WriteHeader(http.StatusBadRequest)
	})
	repos[0].Allow[0] = "private/"
	for _, tc := range []struct {
		name string // 直接传给读取器的仓库全名。
		sha  string // 待核对的提交标识，包含错误提交或分支名。
		dir  string // 请求的目录原文，用于检验路径和授权边界。
	}{
		{repos[1].Repo, repos[0].SHA, "."},
		{repos[0].Repo, repos[1].SHA, "."},
		{repos[0].Repo, "main", "."},
		{repos[0].Repo, repos[0].SHA, "private"},
		{repos[0].Repo, repos[0].SHA, "README.md"},
		{repos[0].Repo, repos[0].SHA, "flow/agent/multiagent"},
		{repos[0].Repo, repos[0].SHA, "flow/age"},
		{repos[0].Repo, repos[0].SHA, "schema_extra"},
		{repos[0].Repo, repos[0].SHA, "schema/../other"},
		{repos[0].Repo, repos[0].SHA, "schema//a"},
		{repos[0].Repo, repos[0].SHA, "schema/..\\other"},
	} {
		if _, err := reader.ReadDir(t.Context(), tc.name, tc.sha, tc.dir); !errors.Is(err, fs.ErrPermission) {
			t.Errorf("不允许从其他仓库、提交或路径 %q 回退到根目录，得到 %v", tc.dir, err)
		}
	}
}

func TestTreeReaderInvalidResponse(t *testing.T) {
	repos, err := loadTestLock(t, testLock)
	if err != nil {
		t.Fatal(err)
	}
	repo := repos[0]
	commit := commitJSON(repo.SHA)
	emptyTree := `{"sha":"` + testRootSHA + `","tree":[],"truncated":false}`
	// 首条合法，第二条异常时也不能交出半份目录。
	withEntry := func(name, mode, kind, sha string) string {
		items := fmt.Sprintf(`[{"path":"schema","type":"tree","mode":"040000","sha":%q},
			{"path":%q,"mode":%q,"type":%q,"sha":%q}]`, testItemSHA, name, mode, kind, sha)
		return strings.Replace(emptyTree, "[]", items, 1)
	}
	for _, tc := range []struct {
		name      string // 提交或目录树的响应异常场景。
		first     string // 模拟提交查询的响应体。
		second    string // 模拟根树查询的响应体，提交无效时不应读到。
		wantCalls int32  // 预期请求次数，1 表示提交阶段停止，2 表示根树阶段停止。
	}{
		{"提交不匹配", commitJSON(testItemSHA), "", 1},
		{"非法根树标识", strings.Replace(commit, testRootSHA, "../private", 1), "", 1},
		{"缺少根树", `{"sha":"` + repo.SHA + `","commit":{}}`, "", 1},
		{"重复字段", strings.Replace(commit, "{", `{"sha":"private",`, 1), "", 1},
		{"树版本不匹配", commit, strings.Replace(emptyTree, testRootSHA, testItemSHA, 1), 2},
		{"目录项为 null", commit, strings.Replace(emptyTree, "[]", "null", 1), 2},
		{"缺少完整性标记", commit, `{"sha":"` + testRootSHA + `","tree":[]}`, 2},
		{"跨层条目", commit, withEntry("schema/child", "100644", "blob", testItemSHA), 2},
		{"子项标识无效", commit, withEntry("private", "100644", "blob", "invalid"), 2},
		{"类型和模式冲突", commit, withEntry("private", "040000", "blob", testItemSHA), 2},
		{"同名文件和目录", commit, withEntry("schema", "100644", "blob", testItemSHA), 2},
		{"同名目录指向不同树", commit, withEntry("schema", "040000", "tree", testRootSHA), 2},
		{"畸形响应", commit, `{"private":`, 2},
		{"附加响应", commit, emptyTree + "{}", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			reader := testTreeReader(t, repos, func(w http.ResponseWriter, r *http.Request) {
				if calls.Add(1) == 1 {
					io.WriteString(w, tc.first)
				} else {
					io.WriteString(w, tc.second)
				}
			})
			got, err := reader.ReadDir(t.Context(), repo.Repo, repo.SHA, ".")
			if !errors.Is(err, errInvalidTreeResponse) || len(got.Entries) != 0 || calls.Load() != tc.wantCalls ||
				strings.Contains(err.Error(), "private") {
				t.Fatalf("无效响应不应继续读取或交出条目，得到 %+v，%v，请求 %d 次", got, err, calls.Load())
			}
		})
	}
}

func TestTreeReaderEmptyAndTruncated(t *testing.T) {
	repos, err := loadTestLock(t, testLock)
	if err != nil {
		t.Fatal(err)
	}
	for _, truncated := range []bool{false, true} {
		reader := testTreeReader(t, repos, func(w http.ResponseWriter, r *http.Request) {
			if strings.Contains(r.URL.Path, "/commits/") {
				io.WriteString(w, commitJSON(repos[0].SHA))
				return
			}
			fmt.Fprintf(w, `{"sha":%q,"tree":[],"truncated":%t}`, testRootSHA, truncated)
		})
		got, err := reader.ReadDir(t.Context(), repos[0].Repo, repos[0].SHA, ".")
		if err != nil || len(got.Entries) != 0 || got.Truncated != truncated {
			t.Fatalf("空列表须保留上游 truncated=%t，得到 %+v，%v", truncated, got, err)
		}
	}
}

func TestTreeReaderHTTPFailure(t *testing.T) {
	repos, err := loadTestLock(t, testLock)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		status int   // 模拟 HTTP 状态，401 未认证、403 拒绝访问、429 限流、504 网关超时、307 临时重定向、503 服务不可用。
		limit  bool  // 是否设置剩余额度为零的响应头，用于区分 403 限流与权限不足。
		want   error // 读取器应保留的错误类别。
	}{
		{401, false, fs.ErrPermission},
		{403, false, fs.ErrPermission},
		{403, true, errRateLimited},
		{429, false, errRateLimited},
		{504, false, context.DeadlineExceeded},
		{307, false, errTreeRequest},
		{503, false, errTreeRequest},
	} {
		t.Run(fmt.Sprintf("%d/limited=%t", tc.status, tc.limit), func(t *testing.T) {
			var calls atomic.Int32
			reader := testTreeReader(t, repos, func(w http.ResponseWriter, r *http.Request) {
				if calls.Add(1) > 1 {
					// 即使错误地跟随了重定向，测试服务也只跳转一次。
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				if tc.limit {
					w.Header().Set("X-RateLimit-Remaining", "0")
				}
				if tc.status == 307 {
					w.Header().Set("Location", "/private")
				}
				w.WriteHeader(tc.status)
				io.WriteString(w, "private")
			})
			_, err := reader.ReadDir(t.Context(), repos[0].Repo, repos[0].SHA, ".")
			if !errors.Is(err, tc.want) || strings.Contains(err.Error(), "private") || calls.Load() != 1 {
				t.Fatalf("错误应分类且不回显原文、不重试或跳转，得到 %v，请求 %d 次", err, calls.Load())
			}
		})
	}
}

func TestTreeReaderModes(t *testing.T) {
	for _, tc := range []struct {
		kind string      // Git 对象类型，tree 为目录，blob 为文件或链接，commit 为子模块。
		mode string      // Git 模式，040000 目录、100644 普通文件、100755 可执行文件、120000 符号链接、160000 子模块。
		want fs.FileMode // Go 映射值，ModeDir 目录、0644 普通文件、0755 可执行文件、ModeSymlink 链接、ModeIrregular 子模块。
	}{
		{"tree", "040000", fs.ModeDir},
		{"blob", "100644", 0644},
		{"blob", "100755", 0755},
		{"blob", "120000", fs.ModeSymlink},
		{"commit", "160000", fs.ModeIrregular},
	} {
		got, err := (gitTreeEntry{Type: tc.kind, Mode: tc.mode}).fileMode()
		if err != nil || got != tc.want {
			t.Errorf("%s %s 期望 %v，得到 %v，%v", tc.kind, tc.mode, tc.want, got, err)
		}
	}
}

func TestTreeReaderCanceled(t *testing.T) {
	repos, err := loadTestLock(t, testLock)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var calls atomic.Int32
	reader := testTreeReader(t, repos, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		cancel()
		io.WriteString(w, commitJSON(repos[0].SHA))
	})
	_, err = reader.ReadDir(ctx, repos[0].Repo, repos[0].SHA, ".")
	if !errors.Is(err, context.Canceled) || calls.Load() != 1 {
		t.Fatalf("取消后不应再请求树，得到 %v，请求 %d 次", err, calls.Load())
	}
}

func TestTreeReaderBodyLimit(t *testing.T) {
	repos, err := loadTestLock(t, testLock)
	if err != nil {
		t.Fatal(err)
	}
	// 响应恰好达到上限时仍是合法 JSON。再多一个空格，即使前缀能解析也必须拒绝。
	body := commitJSON(repos[0].SHA)
	body += strings.Repeat(" ", maxTreeResponse-len(body))
	for _, extra := range []string{"", " "} {
		reader := testTreeReader(t, repos, func(w http.ResponseWriter, r *http.Request) {
			io.WriteString(w, body+extra)
		})
		got, err := reader.rootTreeSHA(t.Context(), repos[0].Repo, repos[0].SHA)
		if extra == "" && (got != testRootSHA || err != nil) {
			t.Fatalf("恰好到达上限的合法响应应通过，得到 %v", err)
		}
		if extra != "" && (got != "" || !errors.Is(err, errInvalidTreeResponse)) {
			t.Fatalf("超限响应应拒绝，得到 %v", err)
		}
	}
}

func TestTreeReaderTransportError(t *testing.T) {
	timeout := &net.DNSError{Name: "private", IsTimeout: true}
	for _, tc := range []struct {
		cause error // 模拟底层传输错误，可能包含不应回显的信息。
		want  error // 预期归类为截止超时、调用取消或一般请求失败。
	}{
		{timeout, context.DeadlineExceeded},
		{fmt.Errorf("private: %w", context.Canceled), context.Canceled},
		{io.ErrUnexpectedEOF, errTreeRequest},
	} {
		got := treeTransportError(t.Context(), tc.cause)
		if !errors.Is(got, tc.want) || strings.Contains(got.Error(), "private") {
			t.Fatalf("传输错误分类或脱敏失败，得到 %v", got)
		}
	}
}
