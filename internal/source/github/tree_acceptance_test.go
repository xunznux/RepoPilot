package github

import (
	"encoding/json"
	"net/http"
	"os"
	"sync/atomic"
	"testing"

	"xunznux.top/repopilot/internal/core"
	"xunznux.top/repopilot/internal/tools"
)

// TestListTreeLive
// 输入：显式设置 RP_LIVE=1，使用正式清单中的 Eino 提交。
// 输出：匿名读取 GitHub 并核对根目录证据。未开启时跳过，开启后请求失败则验收失败。
// 逻辑简述：新建读取器，避免已有缓存绕过真实请求。整个查询使用 ReadDir 的超时，不调用模型。
func TestListTreeLive(t *testing.T) {
	if os.Getenv("RP_LIVE") != "1" {
		t.Skip("设置 RP_LIVE=1 才会匿名请求 GitHub")
	}
	repo := lockedEino(t)
	reader := NewTreeReader([]Repository{repo})
	checkEinoRoot(t, repo, reader)
}

// TestListTreeReplay
// 输入：Eino 锁定提交和一次真实查询中脱敏后的提交、根树响应。
// 输出：只向本地服务发两次匿名 GET，返回与真实验收一致的目录证据。
// 逻辑简述：依次核对请求方法和完整路径，再原样交给生产读取器解码。回放失败时不访问 GitHub。
func TestListTreeReplay(t *testing.T) {
	repo := lockedEino(t)
	const dir = "../../../testdata/github/"
	commit, err := os.ReadFile(dir + "eino_commit.json")
	if err != nil {
		t.Fatal(err)
	}
	tree, err := os.ReadFile(dir + "eino_root_tree.json")
	if err != nil {
		t.Fatal(err)
	}
	// 从第二份样本独立取得预期树号，检验读取器能否从第一份响应中取出相同的标识。
	var root struct {
		SHA string `json:"sha"` // 从根树样本独立读取的 SHA，用于核对第二次 GET 的路径。
	}
	if json.Unmarshal(tree, &root) != nil || !fullSHA.MatchString(root.SHA) {
		t.Fatal("回放样本缺少有效的根树 SHA")
	}
	prefix := "/repos/" + repo.Repo + "/"
	steps := []struct {
		uri  string // 本步预期的完整请求路径，不含 recursive 参数。
		body []byte // 本地服务原样返回的脱敏提交或根树响应。
	}{
		{prefix + "commits/" + repo.SHA, commit},
		{prefix + "git/trees/" + root.SHA, tree},
	}
	var calls atomic.Int32
	reader := testTreeReader(t, []Repository{repo}, func(w http.ResponseWriter, r *http.Request) {
		i := int(calls.Add(1)) - 1
		// 精确匹配 RequestURI，连 recursive=false 也不能出现。
		if i >= len(steps) || r.Method != http.MethodGet || r.RequestURI != steps[i].uri || r.Header.Get("Authorization") != "" {
			t.Errorf("第 %d 次请求不符合匿名、非递归的回放顺序", i+1)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(steps[i].body)
	})
	checkEinoRoot(t, repo, reader)
	if int(calls.Load()) != len(steps) {
		t.Fatalf("应分别请求提交和根树，实际请求 %d 次", calls.Load())
	}
}

// lockedEino
// 输入：项目根目录的 repos.lock。
// 输出：通过清单校验的 Eino 仓库、提交和授权范围。
// 逻辑简述：按仓库名选取，避免清单顺序变化导致查询其他仓库。
func lockedEino(t *testing.T) Repository {
	t.Helper()
	repos, err := LoadLock("../../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, repo := range repos {
		if repo.Repo == "cloudwego/eino" {
			return repo
		}
	}
	t.Fatal("锁清单缺少 Eino")
	return Repository{}
}

// checkEinoRoot
// 输入：清单中的 Eino 仓库和本次验收专用的读取器。
// 输出：一条未截断、绑定锁定提交的根目录证据，目录名带斜杠。
// 逻辑简述：按名称取出已注册的工具，直接执行根目录查询。真实调用和回放使用同一组业务断言。
func checkEinoRoot(t *testing.T, repo Repository, reader *TreeReader) {
	t.Helper()
	scope := core.Scope{Repos: []core.Repo{{Name: repo.Repo, SHA: repo.SHA, Allow: repo.Allow}}}
	registry := tools.NewRegistry()
	if err := registry.Register(tools.NewListTree(scope.Repos, reader.ReadDir)); err != nil {
		t.Fatal(err)
	}
	tool, err := registry.Lookup("list_tree")
	if err != nil {
		t.Fatal(err)
	}
	got, err := tool.Execute(t.Context(), scope, json.RawMessage(`{"path":"."}`))
	if err != nil || got.Code != "OK" || got.Truncated || len(got.Evidence) != 1 {
		t.Fatalf("根目录验收失败，错误 %v，状态 %s，截断 %t，证据数 %d", err, got.Code, got.Truncated, len(got.Evidence))
	}
	// 独立列出期望值。只检查包含 compose/ 会放过越权、重复和多层路径。
	const visible = "README.md\nadk/\ncomponents/\ncompose/\nflow/\nschema/"
	e := got.Evidence[0]
	if e.Kind != "tree" || e.Repo != repo.Repo || e.SHA != repo.SHA || e.Path != "." || e.Text != visible {
		// 失败时不把上游返回的未授权目录名写入日志。
		t.Fatal("根目录的仓库、提交、路径或可见子项不符合预期")
	}
	t.Logf("list_tree %s@%s 根目录未截断，6 个可见项包含 compose/", e.Repo, e.SHA)
}
