package github

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// 保留 ab91a36 的逐对检查作为对照，避免新算法改变首个错误或诊断下标。
func validateAllowPairs(allow []string) error {
	if len(allow) == 0 {
		return errors.New("allow 不能为空")
	}
	for i, rule := range allow {
		if !validRule(rule) || strings.Contains(rule, "*") {
			return fmt.Errorf("allow[%d] 应为相对文件或目录路径", i)
		}
		for j, prev := range allow[:i] {
			if ruleCovers(prev, rule) || ruleCovers(rule, prev) {
				return fmt.Errorf("allow[%d] 与 allow[%d] 重叠，请只保留需要的授权范围", j, i)
			}
		}
	}
	return nil
}

func TestAllowMatchesPairwise(t *testing.T) {
	check := func(allow []string) {
		t.Helper()
		original := slices.Clone(allow)
		want := validateAllowPairs(allow)
		ordered, got := validateAllow(allow)
		if fmt.Sprint(got) != fmt.Sprint(want) || (got != nil && ordered != nil) {
			t.Fatalf("%q 应得到 %v，实际得到 %v，索引 %v", original, want, got, ordered)
		}
		if !slices.Equal(allow, original) {
			t.Fatal("排序改写了原始清单")
		}
		if got == nil {
			slices.Sort(original)
			if !slices.Equal(ordered, original) {
				t.Fatalf("授权索引应完整且有序，期望 %q，实际 %q", original, ordered)
			}
		}
	}
	check(nil)
	check([]string{"a/"})
	// 穷举三条规则，覆盖父目录先后出现、多个后代、重复项、相似前缀和格式错误。
	rules := []string{"a", "a/", "a/x", "a/x/", "a/x/y.go", "a/z", "a-old/", "a_extra/", "文档/", "文档/例子", "../bad", "*.go"}
	// 额外放入一组互不重叠的目录，复查排序副本扩容后仍按原下标报错。
	prefix := shuffledDirs(8)
	for _, a := range rules {
		for _, b := range rules {
			for _, c := range rules {
				check([]string{a, b, c})
				check(append(prefix, a, b, c))
			}
		}
	}
}

func TestSortedAllowCovers(t *testing.T) {
	allow := []string{"z/", "docs-old/", "docs/", "main.go", "a.go", "文档/例子"}
	ordered, err := validateAllow(allow)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		rule string // 待检查的入库规则。
		want bool   // 预期读取授权是否覆盖该规则。
	}{
		{"0.go", false}, {"a.go", true}, {"a.go/more", false},
		{"docs", false}, {"docs/", true}, {"docs/sub/*.go", true},
		{"docs-old/notes", true}, {"docs_extra/", false},
		{"main.go.bak", false}, {"z/child", true},
		{"文档/", false}, {"文档/例子", true}, {"资料/", false},
	} {
		if got := ordered.covers(tc.rule); got != tc.want {
			t.Errorf("入库规则 %q 应为 %t，得到 %t", tc.rule, tc.want, got)
		}
	}
}

func TestAllowLookupMatchesScan(t *testing.T) {
	allow := shuffledDirs(1024)
	ordered, err := validateAllow(allow)
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range allow {
		for _, rule := range []string{dir, dir + "sub/search*.go", strings.TrimSuffix(dir, "/") + "_other/"} {
			want := slices.ContainsFunc(allow, func(a string) bool { return ruleCovers(a, rule) })
			if got := ordered.covers(rule); got != want {
				t.Fatalf("%q 顺序查找得到 %t，二分查找得到 %t", rule, want, got)
			}
		}
	}
}

// 仅计量内存中的规则校验。正式仓库用原始顺序，合成目录用固定种子打乱。
func BenchmarkValidateAllow(b *testing.B) {
	repos, err := LoadLock("../../..")
	if err != nil {
		b.Fatal(err)
	}
	for _, repo := range repos {
		benchmarkAllow(b, repo.Repo, repo.Allow)
	}
	for _, n := range []int{32, 128, 1024} {
		benchmarkAllow(b, fmt.Sprintf("n=%d", n), shuffledDirs(n))
	}
}

func shuffledDirs(n int) []string {
	dirs := make([]string, n)
	for i := range dirs {
		dirs[i] = fmt.Sprintf("internal/group%02d/pkg%04d/", i%8, i)
	}
	rand.New(rand.NewPCG(1, 2)).Shuffle(n, func(i, j int) { dirs[i], dirs[j] = dirs[j], dirs[i] })
	return dirs
}

func benchmarkAllow(b *testing.B, name string, allow []string) {
	for _, tc := range []struct {
		name  string               // pairs 逐对检查，sort 排序后检查相邻项，trie 按路径段建树。
		check func([]string) error // 受测的授权校验方法，合法清单应返回 nil。
	}{
		{"pairs", validateAllowPairs},
		{"sort", func(rules []string) error {
			_, err := validateAllow(rules)
			return err
		}},
		{"trie", func(rules []string) error {
			var root allowTrie
			for i, rule := range rules {
				if !validRule(rule) || strings.Contains(rule, "*") {
					return errors.New("基准数据格式错误")
				}
				if _, conflict := root.insert(rule, i); conflict {
					return errors.New("基准数据存在重叠")
				}
			}
			return nil
		}},
	} {
		b.Run(name+"/"+tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if err := tc.check(allow); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkAllowConflict(b *testing.B) {
	// 总条数相同，分别在第二条和最后一条触发冲突，计入报错和建树的成本。
	for _, pos := range []int{1, 1023} {
		allow := shuffledDirs(1024)
		allow[pos] = allow[0] + "child/"
		for _, tc := range []struct {
			name  string               // pairs 逐对检查，sort-trie 排序查重后用前缀树定位冲突。
			check func([]string) error // 受测的授权校验方法，必须检出构造的重叠。
		}{
			{"pairs", validateAllowPairs},
			{"sort-trie", func(rules []string) error {
				_, err := validateAllow(rules)
				return err
			}},
		} {
			b.Run(fmt.Sprintf("at=%d/%s", pos, tc.name), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					if err := tc.check(allow); err == nil {
						b.Fatal("未检出目录重叠")
					}
				}
			})
		}
	}
}

func BenchmarkAllowLookup(b *testing.B) {
	allow := shuffledDirs(1024)
	ordered, err := validateAllow(allow)
	if err != nil {
		b.Fatal(err)
	}
	// 测量已有索引时逐条检查入库规则的开销，轮换目标以避免只测最早或最晚命中。
	queries := make([]string, len(allow))
	for i, dir := range allow {
		queries[i] = dir + "search*.go"
	}
	for _, tc := range []struct {
		name   string            // scan 顺序扫描，binary 在有序规则中二分查找。
		covers func(string) bool // 判断一条入库规则是否在读取范围内。
	}{
		{"scan", func(rule string) bool {
			return slices.ContainsFunc(allow, func(a string) bool { return ruleCovers(a, rule) })
		}},
		{"binary", ordered.covers},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				if !tc.covers(queries[i]) {
					b.Fatal("丢失已授权的入库规则")
				}
				i = (i + 1) % len(queries)
			}
		})
	}
}
