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

func TestLoadLockRejectsOverlappingAllow(t *testing.T) {
	for _, tc := range []struct {
		name  string // 授权重复或父子覆盖的场景。
		first string // 放在 allow[0] 的读取规则。
		last  string // 放在 allow[2]、与首项重叠的读取规则。
	}{
		{"重复文件", "private.go", "private.go"},
		{"重复目录", "private/", "private/"},
		{"父目录在前", "private/", "private/xx/"},
		{"子目录在前", "private/xx/", "private/"},
		{"目录覆盖文件", "private/", "private/xx/a.go"},
		{"文件在前", "private/xx/a.go", "private/"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// 用无关文件隔开两条规则，避免只检查相邻项。省略 index_include 也要拒绝。
			rules := `["` + tc.first + `","README.md","` + tc.last + `"]`
			contents := strings.Replace(testLock, `["README.md","schema/"]`, rules, 1)
			repos, err := loadTestLock(t, contents)
			if err == nil || repos != nil || !strings.Contains(err.Error(), "repos[0].allow[0]") ||
				!strings.Contains(err.Error(), "allow[2]") || strings.Contains(err.Error(), "private") {
				t.Fatal("同仓授权重叠应拒绝整份清单，只提示仓库与两条规则的下标")
			}
		})
	}
}

func TestLoadLockAllowsDistinctRules(t *testing.T) {
	// 同名规则可用于不同仓库。相似目录、同级子目录和仅文件名前缀相同的规则各自独立。
	const rules = `["README.md","flow_extra/","flow/","a/b/","a/c/","main.go","main.go.bak"]`
	contents := strings.Replace(testLock, `["README.md","schema/"]`, rules, 1)
	repos, err := loadTestLock(t, contents)
	if err != nil || len(repos) != 2 {
		t.Fatalf("互不覆盖的授权应通过，得到 %v", err)
	}
	want := []string{"README.md", "flow_extra/", "flow/", "a/b/", "a/c/", "main.go", "main.go.bak"}
	if !slices.Equal(repos[0].Allow, want) || !slices.Equal(repos[0].IndexInclude, want) {
		t.Fatal("检查重叠不应改变授权顺序或省略索引规则时的继承结果")
	}
}

func TestLoadLockFirstAllowError(t *testing.T) {
	for _, tc := range []struct {
		name  string // 多种错误并存时的报告顺序场景。
		rules string // 替换首个仓库 allow 的 JSON 数组。
		want  string // 预期最先报告的错误片段，含原始规则下标。
	}{
		{"父目录覆盖多个子项", `["a/z.go","a/b.go","a/"]`, "allow[0] 与 allow[2] 重叠"},
		{"两组独立冲突", `["z/","z/file","a/","a/file"]`, "allow[0] 与 allow[1] 重叠"},
		{"相似目录隔开父子项", `["docs/","docs-old/","docs/sub/"]`, "allow[0] 与 allow[2] 重叠"},
		{"冲突先于格式错误", `["z/","z/file","../bad"]`, "allow[0] 与 allow[1] 重叠"},
		{"格式错误先于冲突", `["z/","../bad","z/file"]`, "allow[1] 应为相对文件或目录路径"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			contents := strings.Replace(testLock, `["README.md","schema/"]`, tc.rules, 1)
			repos, err := loadTestLock(t, contents)
			if err == nil || repos != nil || !strings.Contains(err.Error(), "repos[0]."+tc.want) {
				t.Fatalf("应按清单原顺序报告 %s，得到 %v", tc.want, err)
			}
		})
	}
}

func TestLoadLockRejectsInvalidEntry(t *testing.T) {
	const secondSHA = "abcdef0123456789abcdef0123456789abcdef01"
	const secondRepo = "Tencent/WeKnora"
	const index = `["README.md","agent/sub/","agent/search*.go"]`
	for _, tc := range []struct {
		name string // 清单格式或授权异常的场景。
		from string // 在合法清单中查找的原始片段。
		to   string // 用于构造无效清单的替换内容。
		hint string // 预期错误中可用于定位问题的提示。
	}{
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
