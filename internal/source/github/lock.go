// Package github 负责 GitHub 仓库的锁定版本和授权范围。
package github

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
)

// Revision 只包含可在 doctor 报告中展示的仓库标识。
type Revision struct {
	Repo string `json:"repo"` // 仓库标识，清单加载后只允许 cloudwego/eino 和 Tencent/WeKnora。
	SHA  string `json:"sha"`  // 清单锁定的提交号，要求 40 位小写十六进制。
}

// Repository 保存校验后的相对路径规则。目录规则保留末尾的斜杠。
type Repository struct {
	Revision              // 规范化的仓库名及已校验的提交号。
	Allow        []string // 清单允许读取的文件和目录，构成任务授权的上限。
	IndexInclude []string // 实际允许入库的路径规则，空列表表示不入库。
}

type lockEntry struct {
	Revision                    // 原始仓库标识和提交号，待规范化和校验。
	Allow        []string       `json:"allow"`         // 原始读取规则，保留顺序以便定位冲突。
	IndexInclude jsontext.Value `json:"index_include"` // 原始入库规则，省略时继承 allow，[] 禁用入库，null 无效。
}

var fullSHA = regexp.MustCompile(`^[0-9a-f]{40}$`)

// LoadLock
// 输入：dir 是包含 repos.lock 的本地目录。
// 输出：成功按清单顺序返回 []Repository，任一项失败则返回 nil 和错误。
// 逻辑简述：严格解码 JSON，校验版本和仓库集合，规范化仓库名，再检查提交格式、读取授权和入库范围。全程不联网。
// case：https://github.com/cloudwego/eino 会被规范化为 cloudwego/eino。
func LoadLock(dir string) ([]Repository, error) {
	f, err := os.OpenInRoot(dir, "repos.lock")
	if err != nil {
		return nil, fmt.Errorf("打开 repos.lock 失败：%w", err)
	}
	defer f.Close()

	var lock struct {
		Version int         `json:"schema_version"` // 清单格式版本，目前只接受 1。
		Repos   []lockEntry `json:"repos"`          // 按原始顺序排列的仓库配置，两个授权仓库各一项。
	}
	// 拼错 index_include 会使范围意外继承 allow。拒绝未知字段、重复键和多份 JSON。
	// 解码错误可能包含原文，不把用户提供的字段名或内容写入诊断。
	if err := json.UnmarshalRead(f, &lock, json.RejectUnknownMembers(true)); err != nil {
		return nil, errors.New("repos.lock 的 JSON 或字段格式无效")
	}
	if lock.Version != 1 {
		return nil, errors.New("repos.lock 的 schema_version 应为 1")
	}
	// 首版仅接受这两个仓库，提交版本始终从清单读取，避免另存一份 SHA。
	remaining := map[string]bool{"cloudwego/eino": true, "Tencent/WeKnora": true}
	if len(lock.Repos) != len(remaining) {
		return nil, errors.New("repos.lock 应包含 Eino 和 WeKnora 两个仓库")
	}
	repos := make([]Repository, 0, len(lock.Repos))
	for i, entry := range lock.Repos {
		// 去掉唯一允许的 URL 前缀后做全名匹配，带凭据、额外路径或查询参数都会失败。
		entry.Repo = strings.TrimPrefix(entry.Repo, "https://github.com/")
		if !remaining[entry.Repo] {
			return nil, fmt.Errorf("repos.lock 的 repos[%d].repo 未授权或重复", i)
		}
		delete(remaining, entry.Repo)
		if !fullSHA.MatchString(entry.SHA) {
			return nil, fmt.Errorf("repos.lock 的 repos[%d].sha 应为 40 位小写十六进制提交号", i)
		}
		// 先校验读取范围，省略 index_include 或显式关闭索引时也不能跳过。
		allowed, err := validateAllow(entry.Allow)
		if err != nil {
			return nil, fmt.Errorf("repos.lock 的 repos[%d].%w", i, err)
		}
		include, err := entry.indexRules(allowed)
		if err != nil {
			return nil, fmt.Errorf("repos.lock 的 repos[%d].%w", i, err)
		}
		repos = append(repos, Repository{Revision: entry.Revision, Allow: entry.Allow, IndexInclude: include})
	}
	return repos, nil
}

// indexRules
// 输入：e 是清单中的仓库配置，allowed 是已排序的读取授权。
// 输出：成功返回按原顺序排列的入库规则，遇到 null、非法格式或越权规则时返回 nil 和错误。
// 逻辑简述：区分 index_include 字段省略与显式配置。对指定规则逐项检查路径、通配符位置及授权覆盖。
// case：省略 index_include 时复制原始 Allow，显式传入 [] 时不入库。
func (e lockEntry) indexRules(allowed sortedAllow) ([]string, error) {
	// 省略表示继承，[] 明确关闭索引。拒绝 null，避免把无效配置解释成扩大授权。
	if e.IndexInclude == nil {
		return slices.Clone(e.Allow), nil
	}
	var include []string
	if err := json.Unmarshal(e.IndexInclude, &include); err != nil || include == nil {
		return nil, errors.New("index_include 应为路径数组")
	}
	for i, rule := range include {
		dir, _ := path.Split(rule)
		if !validRule(rule) || strings.Contains(dir, "*") {
			return nil, fmt.Errorf("index_include[%d] 路径无效，仅文件名允许 *", i)
		}
		// 入库范围可以比读取范围更窄，只检查 allow 能否覆盖本条入库规则。
		if !allowed.covers(rule) {
			return nil, fmt.Errorf("index_include[%d] 超出 allow 范围", i)
		}
	}
	return include, nil
}

// validRule
// 输入：rule 是清单中的文件或目录规则。
// 输出：相对路径符合基本格式时返回 true，否则返回 false。
// 逻辑简述：仅移除一个目录尾斜杠，拒绝根目录、上级跳转、空段、全空白名称或禁用字符。星号用法和权限范围由调用方检查。
func validRule(rule string) bool {
	// 直接检查清单原文，不能先 Clean 抹掉 .. 等越界线索。根目录也不能作为授权规则。
	name := strings.TrimSuffix(rule, "/")
	return name != "." && fs.ValidPath(name) && strings.TrimSpace(name) != "" &&
		!strings.ContainsAny(name, "\\:\x00\r\n?[]")
}
