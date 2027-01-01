package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"xunznux.top/repopilot/internal/core"
	"xunznux.top/repopilot/internal/tools"
)

// TestTreeCacheScopes
// 输入：同一读取器、同一提交，先后用整目录和单文件授权列举 schema。
// 输出：首次查询三次 GET，其后只读缓存，每次只展示当次授权的文件。
// 逻辑简述：复用祖先和目标树，改写返回切片后再次读取，同时检查已取消、越权请求仍会失败。
func TestTreeCacheScopes(t *testing.T) {
	repos, err := loadTestLock(t, testLock)
	if err != nil {
		t.Fatal(err)
	}
	r := repos[0]
	var calls atomic.Int32
	reader := testTreeReader(t, repos, func(w http.ResponseWriter, req *http.Request) {
		calls.Add(1)
		switch req.RequestURI {
		case "/repos/" + r.Repo + "/commits/" + r.SHA:
			io.WriteString(w, commitJSON(r.SHA))
		case "/repos/" + r.Repo + "/git/trees/" + testRootSHA:
			fmt.Fprintf(w, `{"sha":%q,"truncated":false,"tree":[{"path":"schema","type":"tree","mode":"040000","sha":%q}]}`, testRootSHA, testItemSHA)
		case "/repos/" + r.Repo + "/git/trees/" + testItemSHA:
			fmt.Fprintf(w, `{"sha":%q,"truncated":false,"tree":[
				{"path":"a.go","type":"blob","mode":"100644","sha":%q},
				{"path":"b.go","type":"blob","mode":"100644","sha":%q}]}`, testItemSHA, r.SHA, r.SHA)
		default:
			t.Error("请求超出预期的提交和两层树")
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	repo := core.Repo{Name: r.Repo, SHA: r.SHA, Allow: r.Allow}
	tool := tools.NewListTree([]core.Repo{repo}, reader.ReadDir)
	for _, tc := range []struct {
		allow string // 本次任务允许读取的目录或文件。
		path  string // 传给 list_tree 的目录，. 表示根目录。
		code  string // 预期状态，OK 表示列举成功，FORBIDDEN 表示超出任务授权。
		text  string // 预期可见的子项，按换行分隔，空串表示没有证据。
	}{
		{"schema/", "schema", "OK", "a.go\nb.go"},
		{"schema/a.go", "schema", "OK", "a.go"},
		{"README.md", "schema", "FORBIDDEN", ""},
		{"schema/", ".", "OK", "schema/"},
		{"schema/", "schema", "OK", "a.go\nb.go"},
	} {
		task := repo
		task.Allow = []string{tc.allow}
		got, err := tool.Execute(t.Context(), core.Scope{Repos: []core.Repo{task}}, json.RawMessage(fmt.Sprintf(`{"path":%q}`, tc.path)))
		var want []core.Evidence
		if tc.text != "" {
			want = []core.Evidence{{Kind: "tree", Repo: r.Repo, SHA: r.SHA, Path: tc.path, Text: tc.text}}
		}
		if err != nil || got.Code != tc.code || !slices.Equal(got.Evidence, want) || calls.Load() != 3 {
			t.Fatalf("授权 %s，查询 %s，得到 %+v，%v，累计 GET %d 次", tc.allow, tc.path, got, err, calls.Load())
		}
	}
	first, err := reader.ReadDir(t.Context(), r.Repo, r.SHA, "schema")
	if err != nil || len(first.Entries) != 2 {
		t.Fatal("未读到完整子树", err)
	}
	first.Entries[0].Name = "changed"
	next, err := reader.ReadDir(t.Context(), r.Repo, r.SHA, "schema")
	if err != nil || len(next.Entries) != 2 || slices.ContainsFunc(next.Entries, func(e core.TreeEntry) bool {
		return e.Name == "changed"
	}) {
		t.Fatal("调用方改写返回值污染了缓存", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := reader.ReadDir(ctx, r.Repo, r.SHA, "schema"); !errors.Is(err, context.Canceled) {
		t.Fatal("缓存命中也要响应调用方取消", err)
	}
	if _, err := reader.ReadDir(t.Context(), r.Repo, r.SHA, "private"); !errors.Is(err, fs.ErrPermission) || calls.Load() != 3 {
		t.Fatalf("已缓存根树时仍须先检查权限，得到 %v，累计 GET %d 次", err, calls.Load())
	}
}

// TestTreeCacheRecovery
// 输入：同一仓库依次出现提交请求失败、树标识错误、树截断、完整空树。
// 输出：后续调用能重新获取失败或截断的对象，已成功的根树标识与完整空树可以复用。
// 逻辑简述：每次调用单独断言累计 HTTP 次数，避免把调用方重试和读取器内部重试混淆。
func TestTreeCacheRecovery(t *testing.T) {
	repos, err := loadTestLock(t, testLock)
	if err != nil {
		t.Fatal(err)
	}
	r := repos[0]
	var calls atomic.Int32
	reader := testTreeReader(t, repos, func(w http.ResponseWriter, req *http.Request) {
		switch calls.Add(1) {
		case 1:
			w.WriteHeader(http.StatusServiceUnavailable)
		case 2:
			io.WriteString(w, commitJSON(r.SHA))
		case 3:
			fmt.Fprintf(w, `{"sha":%q,"tree":[],"truncated":false}`, testItemSHA)
		case 4:
			fmt.Fprintf(w, `{"sha":%q,"tree":[],"truncated":true}`, testRootSHA)
		case 5:
			fmt.Fprintf(w, `{"sha":%q,"tree":[],"truncated":false}`, testRootSHA)
		default:
			t.Error("已确认完整的空树应命中缓存")
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	for _, tc := range []struct {
		want      error // 预期的请求或响应校验错误，nil 表示成功返回目录。
		truncated bool  // 预期本次返回的目录是否被上游截断。
		requests  int32 // 到本次查询结束时预期的累计 GET 次数。
	}{
		{errTreeRequest, false, 1}, {errInvalidTreeResponse, false, 3},
		{nil, true, 4}, {nil, false, 5}, {nil, false, 5},
	} {
		got, err := reader.ReadDir(t.Context(), r.Repo, r.SHA, ".")
		if !errors.Is(err, tc.want) || got.Truncated != tc.truncated || len(got.Entries) != 0 || calls.Load() != tc.requests {
			t.Fatalf("期望 %+v，得到 %+v，%v，累计 GET %d 次", tc, got, err, calls.Load())
		}
	}
}

// TestTreeCacheConcurrent
// 输入：多个 goroutine 通过同一读取器同时查询一个尚未缓存的根目录。
// 输出：每个调用方都读到 README.md，整个批次只请求一次提交和一次根树。
// 逻辑简述：同时放行所有调用，检查业务结果、请求计数，并在竞态检测下验证共享状态。
func TestTreeCacheConcurrent(t *testing.T) {
	repos, err := loadTestLock(t, testLock)
	if err != nil {
		t.Fatal(err)
	}
	r := repos[0]
	var calls atomic.Int32
	reader := testTreeReader(t, repos, func(w http.ResponseWriter, req *http.Request) {
		calls.Add(1)
		if req.RequestURI == "/repos/"+r.Repo+"/commits/"+r.SHA {
			io.WriteString(w, commitJSON(r.SHA))
			return
		}
		fmt.Fprintf(w, `{"sha":%q,"tree":[{"path":"README.md","type":"blob","mode":"100644","sha":%q}],"truncated":false}`, testRootSHA, testItemSHA)
	})
	start := make(chan struct{})
	var wg sync.WaitGroup
	for range 12 {
		wg.Go(func() {
			<-start
			got, err := reader.ReadDir(t.Context(), r.Repo, r.SHA, ".")
			if err != nil || got.Truncated || !slices.Equal(got.Entries, []core.TreeEntry{{Name: "README.md", Mode: 0644}}) {
				t.Errorf("并发查询结果不一致，得到 %+v，%v", got, err)
			}
		})
	}
	close(start)
	wg.Wait()
	if calls.Load() != 2 {
		t.Fatalf("同一批请求应复用两个对象，实际 GET %d 次", calls.Load())
	}
}

// TestTreeCacheVersions
// 输入：同仓三个提交分别指向两棵根树，另一仓复用第一组提交号和树标识。
// 输出：每个仓库和提交读到对应条目，切换回来仍能命中，跨仓必须分别发起请求。
// 逻辑简述：构造模拟记录，分别核对同仓换版、同仓复用目录树和跨仓同 SHA 时的请求次数。
func TestTreeCacheVersions(t *testing.T) {
	repos, err := loadTestLock(t, testLock)
	if err != nil {
		t.Fatal(err)
	}
	a, b, other := repos[0], repos[0], repos[1]
	b.SHA, other.SHA = other.SHA, a.SHA
	sameTree := a
	sameTree.SHA = "dddddddddddddddddddddddddddddddddddddddd"
	var calls atomic.Int32
	reader := testTreeReader(t, []Repository{a, b, sameTree, other}, func(w http.ResponseWriter, req *http.Request) {
		calls.Add(1)
		switch req.RequestURI {
		case "/repos/" + a.Repo + "/commits/" + a.SHA, "/repos/" + other.Repo + "/commits/" + other.SHA:
			io.WriteString(w, commitJSON(a.SHA))
		case "/repos/" + b.Repo + "/commits/" + b.SHA:
			fmt.Fprintf(w, `{"sha":%q,"commit":{"tree":{"sha":%q}}}`, b.SHA, testItemSHA)
		case "/repos/" + sameTree.Repo + "/commits/" + sameTree.SHA:
			io.WriteString(w, commitJSON(sameTree.SHA))
		case "/repos/" + a.Repo + "/git/trees/" + testRootSHA, "/repos/" + other.Repo + "/git/trees/" + testRootSHA:
			fmt.Fprintf(w, `{"sha":%q,"tree":[{"path":"README.md","type":"blob","mode":"100644","sha":%q}],"truncated":false}`, testRootSHA, a.SHA)
		case "/repos/" + b.Repo + "/git/trees/" + testItemSHA:
			fmt.Fprintf(w, `{"sha":%q,"tree":[],"truncated":false}`, testItemSHA)
		default:
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	for _, tc := range []struct {
		repo     Repository // 本次查询的仓库及提交，用于切换版本或仓库。
		entries  int        // 预期根目录的直接子项数。
		requests int32      // 到本次查询结束时预期的累计 GET 次数。
	}{
		{a, 1, 2},
		{b, 0, 4},
		{sameTree, 1, 5}, // 新提交仍要核对，已验证的同仓同树可复用。
		{other, 1, 7},    // 即使两个标识都相同，换仓后也要独立读取。
		{a, 1, 7},
		{b, 0, 7},
	} {
		got, err := reader.ReadDir(t.Context(), tc.repo.Repo, tc.repo.SHA, ".")
		if err != nil || len(got.Entries) != tc.entries || got.Truncated || calls.Load() != tc.requests {
			t.Fatalf("期望 %d 项、累计 %d 次 GET，得到 %+v、%v、%d 次", tc.entries, tc.requests, got, err, calls.Load())
		}
	}
}

// TestTreeCacheWaiters
// 输入：先让一个加载者阻塞，再加入同键等待者，分别模拟等待者取消、加载者取消和上游错误。
// 输出：取消只影响自己的请求，普通失败由同批调用共享，其他键可在等待期间完成。
// 逻辑简述：用 synctest.Wait 确认协程已经阻塞，不依赖网络速度或定时休眠。
func TestTreeCacheWaiters(t *testing.T) {
	for _, tc := range []struct {
		name       string // 同键加载期间的取消或失败场景。
		loadErr    error  // 首次加载模拟返回的错误，也是加载者预期收到的错误。
		waitErr    error  // 等待者预期收到的错误，nil 表示接手加载成功。
		wantFirst  string // 首个加载者预期取得的值，失败时为空串。
		wantSecond string // 等待者预期取得的值，取消或共享失败时为空串。
	}{
		{"等待者取消", nil, context.Canceled, "first", ""},
		{"加载者取消", context.Canceled, nil, "", "second"},
		{"上游失败", errRateLimited, errRateLimited, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var cache objectCache[string, string]
				leader, cancelLeader := context.WithCancel(t.Context())
				defer cancelLeader()
				waiter, cancelWaiter := context.WithCancel(t.Context())
				defer cancelWaiter()
				release := make(chan struct{})
				var first, second string
				var firstErr, secondErr error
				go func() {
					first, firstErr = cache.get(leader, "a", func() (string, bool, error) {
						<-release
						return "first", true, tc.loadErr
					})
				}()
				synctest.Wait()
				go func() {
					second, secondErr = cache.get(waiter, "a", func() (string, bool, error) {
						return "second", true, nil
					})
				}()
				synctest.Wait()
				if second != "" || secondErr != nil {
					t.Fatal("同键请求未等待首次加载")
				}
				other, err := cache.get(t.Context(), "b", func() (string, bool, error) { return "different", true, nil })
				if err != nil || other != "different" {
					t.Fatal("不相关的键应能独立完成")
				}
				if tc.waitErr == context.Canceled {
					cancelWaiter()
					synctest.Wait()
					if !errors.Is(secondErr, context.Canceled) {
						t.Error("等待者应在加载完成前退出")
					}
				}
				if tc.loadErr == context.Canceled {
					cancelLeader()
				}
				close(release)
				synctest.Wait()
				if !errors.Is(firstErr, tc.loadErr) || !errors.Is(secondErr, tc.waitErr) ||
					first != tc.wantFirst || second != tc.wantSecond {
					t.Fatalf("加载者 %q %v，等待者 %q %v", first, firstErr, second, secondErr)
				}
			})
		})
	}
}

// TestTreeCacheCapacity
// 输入：先填满缓存，再两次请求同一个新键，最后回读第一项。
// 输出：超出上限的对象仍可读取但不会长期保留，已有对象继续命中。
// 逻辑简述：用读取次数区分命中和重新加载，核对表中保留的对象数量。
func TestTreeCacheCapacity(t *testing.T) {
	var cache objectCache[int, int]
	calls := 0
	read := func(i int) {
		got, err := cache.get(t.Context(), i, func() (int, bool, error) {
			calls++
			return i, true, nil
		})
		if err != nil || got != i {
			t.Fatalf("缓存键 %d 读到 %d，%v", i, got, err)
		}
	}
	for i := range maxCachedObjects {
		read(i)
	}
	read(maxCachedObjects)
	read(maxCachedObjects)
	read(0)
	if calls != maxCachedObjects+2 || len(cache.items) != maxCachedObjects {
		t.Fatalf("加载 %d 次，缓存 %d 项", calls, len(cache.items))
	}
}
