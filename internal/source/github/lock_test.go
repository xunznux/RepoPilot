package github

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const testLock = `{
	"schema_version": 1,
	"repos": [
		{"repo":"https://github.com/cloudwego/eino","sha":"0123456789abcdef0123456789abcdef01234567",
		 "allow":["README.md","schema/"]},
		{"repo":"Tencent/WeKnora","sha":"abcdef0123456789abcdef0123456789abcdef01",
		 "allow":["README.md","agent/","other.go"],"index_include":["README.md","agent/sub/","agent/search*.go"]}
	]
}`

func loadTestLock(t *testing.T, contents string) ([]Repository, error) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "repos.lock"), []byte(contents), 0600); err != nil {
		t.Fatal(err)
	}
	return LoadLock(dir)
}

func TestProjectLock(t *testing.T) {
	// 用正式加载器检查仓库中的清单，避免只有测试样例能通过。
	repos, err := LoadLock("../../..")
	if err != nil || len(repos) != 2 {
		t.Fatalf("项目 repos.lock 应能加载两个仓库，得到 %d 个，错误 %v", len(repos), err)
	}
}

func TestLoadLock(t *testing.T) {
	repos, err := loadTestLock(t, testLock)
	if err != nil || len(repos) != 2 {
		t.Fatalf("加载清单失败：%v", err)
	}
	if repos[0].Repo != "cloudwego/eino" || repos[0].SHA != "0123456789abcdef0123456789abcdef01234567" ||
		repos[1].Repo != "Tencent/WeKnora" || repos[1].SHA != "abcdef0123456789abcdef0123456789abcdef01" {
		t.Fatal("应规范化仓库名，保留清单顺序及对应版本")
	}
	if !slices.Equal(repos[0].Allow, []string{"README.md", "schema/"}) ||
		!slices.Equal(repos[0].IndexInclude, repos[0].Allow) ||
		!slices.Equal(repos[1].IndexInclude, []string{"README.md", "agent/sub/", "agent/search*.go"}) {
		t.Fatal("省略索引规则时继承 allow，指定时只保留选中的规则")
	}
	repos[0].IndexInclude[0] = "changed"
	if repos[0].Allow[0] != "README.md" {
		t.Fatal("改变继承到的索引规则不应改变读取权限")
	}
	empty := strings.Replace(testLock, `"allow":["README.md","schema/"]`, `"allow":["README.md"],"index_include":[]`, 1)
	repos, err = loadTestLock(t, empty)
	if err != nil || repos[0].IndexInclude == nil || len(repos[0].IndexInclude) != 0 {
		t.Fatal("显式空数组表示不索引")
	}
}

func TestLoadLockRejectsInvalidEntry(t *testing.T) {
	const secondSHA = "abcdef0123456789abcdef0123456789abcdef01"
	const secondRepo = "Tencent/WeKnora"
	const index = `["README.md","agent/sub/","agent/search*.go"]`
	for _, tc := range []struct{ name, from, to, hint string }{
		{"多份 JSON", `"schema_version": 1`, `"schema_version": 1} {"schema_version": 1`, "JSON"},
		{"重复字段", `"schema_version": 1`, `"schema_version": 2, "schema_version": 1`, "JSON"},
		{"拼错字段", "index_include", "private_index_include", "JSON"},
		{"版本不支持", `"schema_version": 1`, `"schema_version": 2`, "schema_version"},
		{"仓库数量不符", `"repos": [`, `"repos": [{},`, "两个仓库"},
		{"规范化后重复", secondRepo, "cloudwego/eino", "repos[1].repo"},
		{"未授权仓库", secondRepo, "cloudwego/eino-ext", "repos[1].repo"},
		{"外部主机", secondRepo, "https://github.com.private/Tencent/WeKnora", "repos[1].repo"},
		{"带凭据", secondRepo, "https://private@github.com/Tencent/WeKnora", "repos[1].repo"},
		{"额外路径", secondRepo, "https://github.com/Tencent/WeKnora/tree/main", "repos[1].repo"},
		{"分支名", secondSHA, "main", "repos[1].sha"},
		{"短版本", secondSHA, secondSHA[:39], "repos[1].sha"},
		{"非法字符", secondSHA, "g" + secondSHA[1:], "repos[1].sha"},
		{"空授权", `["README.md","schema/"]`, "[]", "allow"},
		{"绝对路径", "schema/", "/schema/", "allow[1]"},
		{"授权通配", "schema/", "schema/*.go", "allow[1]"},
		{"根目录", "schema/", "./", "allow[1]"},
		{"空路径段", "schema/", "schema//types.go", "allow[1]"},
		{"反斜杠", "schema/", `..\\schema`, "allow[1]"},
		{"显式 null", index, "null", "index_include"},
		{"错误类型", index, `"agent/"`, "index_include"},
		{"上级目录", "agent/sub/", "agent/../agent/sub/", "index_include[1]"},
		{"相似目录前缀", "agent/sub/", "agent_extra/", "index_include[1]"},
		{"目录含通配", "agent/sub/", "agent/*/test.go", "index_include[1]"},
		{"文件不是目录", "agent/sub/", "other.go/nested", "index_include[1]"},
		{"通配覆盖未授权文件", "agent/search*.go", "*.go", "index_include[2]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			invalid := strings.Replace(testLock, tc.from, tc.to, 1)
			repos, err := loadTestLock(t, invalid)
			if err == nil || repos != nil || !strings.Contains(err.Error(), tc.hint) ||
				strings.Contains(err.Error(), "private") {
				t.Fatalf("应拒绝整份清单并提示 %s，不回显无效值", tc.hint)
			}
		})
	}
}

func TestLoadLockMissingOrOutsideRoot(t *testing.T) {
	dir := t.TempDir()
	if _, err := LoadLock(dir); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("缺失时应保留文件不存在的错误分类")
	}
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(outside, []byte(testLock), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "repos.lock")); err != nil {
		t.Fatal(err)
	}
	if repos, err := LoadLock(dir); err == nil || repos != nil {
		t.Fatal("不应跟随指向项目外的清单符号链接")
	}
}
