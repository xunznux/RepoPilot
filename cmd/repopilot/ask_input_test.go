package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"xunznux.top/repopilot/internal/core"
	"xunznux.top/repopilot/internal/source/github"
)

// 特意让 Eino 排在第二项，且提交与项目清单不同，防止直接取首项或写死示例提交。
const askTestLock = `{"schema_version":1,"repos":[
	{"repo":"https://github.com/Tencent/WeKnora","sha":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
	 "allow":["internal/agent/","README.md"],"index_include":["README.md"]},
	{"repo":"cloudwego/eino","sha":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
	 "allow":["compose/","schema/"],"index_include":[]}
]}`

// writeAskLock
// 输入：测试清单原文。
// 输出：独立的临时仓库根目录。
// 逻辑简述：只写测试目录，不修改进程工作目录或项目清单。
func writeAskLock(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "repos.lock"), []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	return dir
}

// TestPrepareAsk
// 输入：两种仓库写法、不同选项顺序、带空白或以短横线开头的问题。
// 输出：保留问题原文，工具上限和任务范围都来自同一条锁记录，路径切片互相独立。
// 逻辑简述：分别验证显式不入库和部分入库，两种情况均按完整 allow 读取。
func TestPrepareAsk(t *testing.T) {
	dir := writeAskLock(t, askTestLock)
	eino, weknora := strings.Repeat("b", 40), strings.Repeat("a", 40)
	for _, tc := range []struct {
		name string    // 输入形式及读取范围的边界。
		args []string  // 不含子命令名称，最后一个位置参数为问题。
		want core.Repo // 本次任务唯一的规范仓库、提交、读取和入库规则。
	}{
		{"Eino 只禁用入库", []string{"--repo", "cloudwego/eino", "--ref", eino, "  查询根目录并列出 compose 所在路径  "},
			core.Repo{Name: "cloudwego/eino", SHA: eino, Allow: []string{"compose/", "schema/"}, IndexInclude: []string{}}},
		{"命令行 HTTPS 地址", []string{"--ref=" + eino, "--repo=https://github.com/cloudwego/eino", "--", "--ref 代表什么？"},
			core.Repo{Name: "cloudwego/eino", SHA: eino, Allow: []string{"compose/", "schema/"}, IndexInclude: []string{}}},
		{"清单内 HTTPS 地址", []string{"--ref", weknora, "--repo", "Tencent/WeKnora", "查询根目录"},
			core.Repo{Name: "Tencent/WeKnora", SHA: weknora, Allow: []string{"internal/agent/", "README.md"}, IndexInclude: []string{"README.md"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := prepareAsk(dir, tc.args)
			wantLock := github.Repository{Revision: github.Revision{Repo: tc.want.Name, SHA: tc.want.SHA},
				Allow: tc.want.Allow, IndexInclude: tc.want.IndexInclude}
			if err != nil || got.question != tc.args[len(tc.args)-1] || !reflect.DeepEqual(got.locked, wantLock) ||
				!reflect.DeepEqual(got.scope.Repos, []core.Repo{tc.want}) {
				t.Fatalf("应按同一条锁记录绑定单仓并保留原问题，错误 %v", err)
			}
			// 任务范围按值传递时仍可能共享底层数组。改写任务副本，检查原授权上限没有改变。
			got.scope.Repos[0].Allow[0] = "other/"
			if len(got.scope.Repos[0].IndexInclude) > 0 {
				got.scope.Repos[0].IndexInclude[0] = "other.go"
			}
			if !reflect.DeepEqual(got.locked, wantLock) {
				t.Fatal("修改任务切片不能改变装配工具使用的锁记录")
			}
		})
	}
}

// TestPrepareAskInvalidArgs
// 输入：缺项、重复选项、位置歧义和包含私有标记的非法输入。
// 输出：只返回固定用法错误和零值，不传出 flag 包含原值的错误。
// 逻辑简述：在没有清单的目录执行，确保格式有误时先于加载清单返回。
func TestPrepareAskInvalidArgs(t *testing.T) {
	dir := t.TempDir()
	sha := strings.Repeat("b", 40)
	const repo = "cloudwego/eino"
	for _, tc := range []struct {
		name string   // 需要拒绝的参数形式。
		args []string // 模拟子命令之后的原始实参。
	}{
		{"缺少参数", nil},
		{"缺少仓库", []string{"--ref", sha, "问题"}},
		{"缺少版本", []string{"--repo", repo, "问题"}},
		{"缺少选项值", []string{"--repo", repo, "--ref"}},
		{"选项被当成值", []string{"--repo", "--ref", sha, "问题"}},
		{"空白仓库", []string{"--repo", "  ", "--ref", sha, "问题"}},
		{"空白版本", []string{"--repo", repo, "--ref", "\t", "问题"}},
		{"缺少问题", []string{"--repo", repo, "--ref", sha}},
		{"空白问题", []string{"--repo", repo, "--ref", sha, "  \n\t "}},
		{"多个问题", []string{"--repo", repo, "--ref", sha, "private-question", "第二问"}},
		{"问题后有选项", []string{"--repo", repo, "问题", "--ref", sha}},
		{"问题后追加版本", []string{"--repo", repo, "--ref", sha, "问题", "--ref=private-value"}},
		{"重复仓库", []string{"--repo", repo, "--repo=" + repo, "--ref", sha, "问题"}},
		{"首项为空再覆盖", []string{"--repo=", "--repo", repo, "--ref", sha, "问题"}},
		{"版本被覆盖", []string{"--repo", repo, "--ref=private-value", "-ref", sha, "问题"}},
		{"未知选项", []string{"--private-flag", "--repo", repo, "--ref", sha, "问题"}},
		{"非法语法", []string{"---private-flag", "问题"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := prepareAsk(dir, tc.args)
			if !errors.Is(err, errAskUsage) || strings.Contains(err.Error(), "private") || !reflect.DeepEqual(got, askInput{}) {
				t.Fatal("参数错误时只应返回固定用法和空输入")
			}
		})
	}
}

// TestPrepareAskRevisionMismatch
// 输入：两个分别存在的仓库与提交错配，或使用未锁定的版本、带凭据和额外路径的仓库地址。
// 输出：拒绝整次选择，不保留问题、仓库或任务范围，不回显非法参数。
// 逻辑简述：检查仓库与版本必须命中同一项，不能回退到第一条、最新分支或地址中的部分路径。
func TestPrepareAskRevisionMismatch(t *testing.T) {
	dir := writeAskLock(t, askTestLock)
	sha := strings.Repeat("b", 40)
	const repo = "cloudwego/eino"
	for _, tc := range []struct {
		name string // 错配类型。
		repo string // 调用方提供的仓库名或地址。
		ref  string // 调用方指定的版本。
	}{
		{"跨仓拼接", repo, strings.Repeat("a", 40)},
		{"未登记提交", repo, strings.Repeat("c", 40)},
		{"短提交", repo, sha[:8]},
		{"分支", repo, "main"},
		{"大写提交", repo, strings.ToUpper(sha)},
		{"提交尾部空白", repo, sha + " "},
		{"未登记仓库", "private/eino", sha},
		{"其他主机", "https://private.invalid/" + repo, sha},
		{"错误协议", "http://github.com/" + repo, sha},
		{"携带凭据", "https://private@github.com/" + repo, sha},
		{"附带查询", "https://github.com/" + repo + "?private", sha},
		{"额外路径", repo + "/tree/private", sha},
		{"路径跳转", "https://github.com/private/../" + repo, sha},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := prepareAsk(dir, []string{"--repo", tc.repo, "--ref", tc.ref, "private-question"})
			if !errors.Is(err, errAskRevision) || strings.Contains(err.Error(), "private") || !reflect.DeepEqual(got, askInput{}) {
				t.Fatal("未同时命中仓库与提交时必须拒绝，不能回显输入")
			}
		})
	}
}

// TestPrepareAskInvalidLock
// 输入：选择第一条合法记录，但清单缺失、损坏或第二条记录有重叠授权。
// 输出：保留加载失败原因，不返回已匹配的部分结果。
// 逻辑简述：先验证整份清单，防止提前命中跳过后面的非法记录。
func TestPrepareAskInvalidLock(t *testing.T) {
	args := []string{"--repo", "Tencent/WeKnora", "--ref", strings.Repeat("a", 40), "问题"}
	if got, err := prepareAsk(t.TempDir(), args); !errors.Is(err, fs.ErrNotExist) || !reflect.DeepEqual(got, askInput{}) {
		t.Fatal("清单缺失时不得使用默认仓库，应能沿错误链识别文件缺失")
	}
	for _, tc := range []struct {
		name string // 整份清单无法作为授权依据的原因。
		data string // 临时清单内容，带有不应出现在错误中的标记。
		hint string // 预期保留的脱敏诊断信息。
	}{
		{"损坏", `{"private-detail":`, "JSON"},
		{"未选中仓库有授权重叠", strings.Replace(askTestLock, `"schema/"`, `"compose/private/"`, 1), "repos[1].allow[0]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := prepareAsk(writeAskLock(t, tc.data), args)
			if err == nil || !reflect.DeepEqual(got, askInput{}) || strings.Contains(err.Error(), "private") ||
				!strings.Contains(err.Error(), tc.hint) {
				t.Fatal("清单无效时应保留脱敏原因并拒绝整次装配")
			}
		})
	}
}

// TestPrepareAskProjectLock
// 输入：从项目清单取得 Eino 的完整提交，使用 D03 验收问题。
// 输出：只绑定该提交下的 Eino，读取路径与清单一致，省略的入库规则继承读取范围。
// 逻辑简述：沿用真实清单验证命令准备阶段，单独修改入库规则检查读取范围不受影响。全程不联网。
func TestPrepareAskProjectLock(t *testing.T) {
	dir := filepath.Join("..", "..")
	records, err := github.LoadLock(dir)
	if err != nil {
		t.Fatal(err)
	}
	const question = "查询根目录并列出 compose 所在路径"
	for _, repo := range records {
		if repo.Repo != "cloudwego/eino" {
			continue
		}
		got, err := prepareAsk(dir, []string{"--repo", repo.Repo, "--ref", repo.SHA, question})
		if err != nil || got.question != question || !reflect.DeepEqual(got.locked, repo) || len(got.scope.Repos) != 1 {
			t.Fatalf("未能从项目清单绑定 Eino，错误 %v", err)
		}
		task := got.scope.Repos[0]
		if task.Name != repo.Repo || task.SHA != repo.SHA || !reflect.DeepEqual(task.Allow, repo.Allow) ||
			!reflect.DeepEqual(task.IndexInclude, repo.IndexInclude) {
			t.Fatal("单仓范围应保留选中记录的版本和两类规则")
		}
		if len(task.IndexInclude) > 0 {
			task.IndexInclude[0] = "other.go"
			if !reflect.DeepEqual(task.Allow, repo.Allow) {
				t.Fatal("修改入库规则不能改写读取授权")
			}
		}
		return
	}
	t.Fatal("项目清单缺少 Eino")
}
