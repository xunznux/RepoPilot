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
	"sync/atomic"
	"testing"

	"xunznux.top/repopilot/internal/core"
	"xunznux.top/repopilot/internal/tools"
)

// TestTreeReaderSubdirectory
// 输入：正式清单中 Eino 的锁定提交、只允许 flow/agent/react/ 的任务和模拟的各层 Git 树。
// 输出：只展示目标目录可见的直接子项，证据保留提交号，越权请求不访问 GitHub。
// 逻辑简述：逐次比对完整 GET 路径，让每层目录和干扰项使用不同的 SHA，检查没有递归、尝试兄弟目录或跟随响应 URL。
func TestTreeReaderSubdirectory(t *testing.T) {
	repos, err := LoadLock("../../..")
	if err != nil {
		t.Fatal(err)
	}
	var repo core.Repo
	for _, r := range repos {
		if r.Repo == "cloudwego/eino" {
			repo = core.Repo{Name: r.Repo, SHA: r.SHA, Allow: r.Allow}
		}
	}
	task := repo
	task.Allow = []string{"flow/agent/react/"}
	scope := core.Scope{Repos: []core.Repo{task}}
	const (
		flow  = "dddddddddddddddddddddddddddddddddddddddd"
		agent = "eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee"
		react = "ffffffffffffffffffffffffffffffffffffffff"
	)
	steps := []struct {
		uri  string // 该步预期的 API 路径，相对于 /repos/{owner}/{repo}/。
		body string // 模拟提交或当前层目录的 JSON 响应。
	}{
		{"commits/" + repo.SHA, commitJSON(repo.SHA)},
		{"git/trees/" + testRootSHA, `{"sha":"` + testRootSHA + `","truncated":false,"tree":[
			{"path":"flow_extra","type":"tree","mode":"040000","sha":"` + testItemSHA + `"},
			{"path":"flow","type":"tree","mode":"040000","sha":"` + flow + `","url":"https://example.invalid/other"}]}`},
		{"git/trees/" + flow, `{"sha":"` + flow + `","truncated":false,"tree":[
			{"path":"retriever","type":"tree","mode":"040000","sha":"` + testItemSHA + `"},
			{"path":"agent","type":"tree","mode":"040000","sha":"` + agent + `"}]}`},
		{"git/trees/" + agent, `{"sha":"` + agent + `","truncated":false,"tree":[
			{"path":"multiagent","type":"tree","mode":"040000","sha":"` + testItemSHA + `"},
			{"path":"react","type":"tree","mode":"040000","sha":"` + react + `"}]}`},
		{"git/trees/" + react, `{"sha":"` + react + `","truncated":true,"tree":[
			{"path":"callback.go","type":"blob","mode":"100644","sha":"` + testItemSHA + `"}]}`},
	}
	for _, tc := range []struct {
		dir       string // 工具收到的原始目录参数。
		code      string // 预期状态，OK 表示列举成功，FORBIDDEN 表示拒绝访问。
		text      string // 预期可见的直接子项，空串表示没有证据。
		requests  int    // 应沿目标路径发出的 GET 次数，越权时为零。
		truncated bool   // 预期工具结果是否保留了目标目录的截断标记。
	}{
		{"flow/agent/react", "OK", "callback.go", 5, true},
		{"flow/agent", "OK", "react/", 4, false},
		{"flow", "OK", "agent/", 3, false},
		{"flow/agent/multiagent", "FORBIDDEN", "", 0, false},
		{"flow/../compose", "FORBIDDEN", "", 0, false},
		{"compose", "FORBIDDEN", "", 0, false},
	} {
		t.Run(tc.dir, func(t *testing.T) {
			var calls atomic.Int32
			reader := testTreeReader(t, repos, func(w http.ResponseWriter, r *http.Request) {
				i := int(calls.Add(1)) - 1
				if i >= tc.requests || r.Method != http.MethodGet || r.RequestURI != "/repos/"+repo.Name+"/"+steps[i].uri {
					t.Errorf("第 %d 次请求偏离目标路径，收到 %s %s", i+1, r.Method, r.RequestURI)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				io.WriteString(w, steps[i].body)
			})
			tool := tools.NewListTree([]core.Repo{repo}, reader.ReadDir)
			got, err := tool.Execute(t.Context(), scope, json.RawMessage(fmt.Sprintf(`{"path":%q}`, tc.dir)))
			var want []core.Evidence
			if tc.text != "" {
				want = []core.Evidence{{Kind: "tree", Repo: repo.Name, SHA: repo.SHA, Path: tc.dir, Text: tc.text}}
			}
			if err != nil || got.Code != tc.code || !slices.Equal(got.Evidence, want) ||
				got.Truncated != tc.truncated || int(calls.Load()) != tc.requests {
				t.Fatalf("目录证据、截断标记或请求次数错误，得到 %+v，%v，请求 %d 次", got, err, calls.Load())
			}
		})
	}
}

// TestTreeReaderStopsAtAncestor
// 输入：查询 schema/sub 时，第三次 GET 返回缺失、类型冲突、截断或请求失败等异常。
// 输出：精确区分读取器原因与工具错误码，不返回祖先目录证据，不发第四次请求。
// 逻辑简述：记录真实读取器传给工具的结果，检查两层分别保留了哪些失败信息。
func TestTreeReaderStopsAtAncestor(t *testing.T) {
	repos, err := loadTestLock(t, testLock)
	if err != nil {
		t.Fatal(err)
	}
	r := repos[0]
	scope := core.Scope{Repos: []core.Repo{{Name: r.Repo, SHA: r.SHA, Allow: r.Allow}}}
	const (
		dir  = `{"path":"sub","type":"tree","mode":"040000","sha":"` + testRootSHA + `"}`
		link = `{"path":"sub","type":"blob","mode":"120000","sha":"` + testRootSHA + `"}`
	)
	for _, tc := range []struct {
		name      string // 查询在祖先目录停止的场景。
		entries   string // 模拟 schema 目录的 tree 数组内容，不含外层方括号。
		truncated bool   // 上游是否截断祖先目录，读取器和工具都应保留此标记。
		status    int    // 第三次 GET 的 HTTP 状态，200 成功，403 拒绝访问，504 网关超时。
		cause     error  // 预期的读取器错误，祖先截断时通过标记说明原因，错误为 nil。
		code      string // 工具预期返回 UNAVAILABLE 不可用、FORBIDDEN 拒绝访问或 TIMEOUT 超时，调用方取消时为空串。
	}{
		{"只有相似前缀", `{"path":"sub_extra","type":"tree","mode":"040000","sha":"` + testRootSHA + `"}`, false, 200, fs.ErrNotExist, "UNAVAILABLE"},
		{"普通文件", `{"path":"sub","type":"blob","mode":"100644","sha":"` + testRootSHA + `"}`, false, 200, fs.ErrInvalid, "UNAVAILABLE"},
		{"链接", link, false, 200, fs.ErrPermission, "FORBIDDEN"},
		{"子模块", `{"path":"sub","type":"commit","mode":"160000","sha":"` + testRootSHA + `"}`, false, 200, fs.ErrPermission, "FORBIDDEN"},
		{"同名目录后出现链接", dir + "," + link, false, 200, errInvalidTreeResponse, "UNAVAILABLE"},
		{"祖先截断未见目标", "", true, 200, nil, "UNAVAILABLE"},
		{"祖先截断已见同名目录", dir, true, 200, nil, "UNAVAILABLE"},
		{"上游拒绝", "", false, 403, fs.ErrPermission, "FORBIDDEN"},
		{"上游超时", "", false, 504, context.DeadlineExceeded, "TIMEOUT"},
		{"调用方取消", dir, false, 200, context.Canceled, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var calls atomic.Int32
			reader := testTreeReader(t, repos, func(w http.ResponseWriter, req *http.Request) {
				switch calls.Add(1) {
				case 1:
					io.WriteString(w, commitJSON(r.SHA))
				case 2:
					fmt.Fprintf(w, `{"sha":%q,"truncated":false,"tree":[{"path":"schema","type":"tree","mode":"040000","sha":%q}]}`, testRootSHA, testItemSHA)
				case 3:
					if tc.cause == context.Canceled {
						cancel()
					}
					w.WriteHeader(tc.status)
					fmt.Fprintf(w, `{"sha":%q,"truncated":%t,"tree":[%s]}`, testItemSHA, tc.truncated, tc.entries)
				default:
					t.Error("不能继续请求未确认的子树")
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			tool := tools.NewListTree(scope.Repos, func(ctx context.Context, repo, sha, path string) (core.TreeListing, error) {
				listing, err := reader.ReadDir(ctx, repo, sha, path)
				if !errors.Is(err, tc.cause) || len(listing.Entries) != 0 || listing.Truncated != tc.truncated {
					t.Errorf("读取器应返回 %v 且无条目，得到 %+v，%v", tc.cause, listing, err)
				}
				return listing, err
			})
			got, err := tool.Execute(ctx, scope, json.RawMessage(`{"path":"schema/sub"}`))
			if !errors.Is(err, ctx.Err()) || got.Code != tc.code || got.Truncated != tc.truncated ||
				len(got.Evidence) != 0 || calls.Load() != 3 {
				t.Fatalf("未在祖先处正确结束，得到 %+v，%v，请求 %d 次", got, err, calls.Load())
			}
		})
	}
}
