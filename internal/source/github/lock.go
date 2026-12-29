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
	Repo string `json:"repo"`
	SHA  string `json:"sha"`
}

// Repository 保存校验后的相对路径规则。目录规则保留末尾的斜杠。
type Repository struct {
	Revision
	Allow        []string
	IndexInclude []string
}

type lockEntry struct {
	Revision
	Allow        []string       `json:"allow"`
	IndexInclude jsontext.Value `json:"index_include"`
}

var fullSHA = regexp.MustCompile(`^[0-9a-f]{40}$`)

// LoadLock 读取指定目录下的 repos.lock，不联网验证提交。任何一项错误都拒绝整份清单。
func LoadLock(dir string) ([]Repository, error) {
	f, err := os.OpenInRoot(dir, "repos.lock")
	if err != nil {
		return nil, fmt.Errorf("打开 repos.lock 失败：%w", err)
	}
	defer f.Close()

	var lock struct {
		Version int         `json:"schema_version"`
		Repos   []lockEntry `json:"repos"`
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
		if err := validateAllow(entry.Allow); err != nil {
			return nil, fmt.Errorf("repos.lock 的 repos[%d].%w", i, err)
		}
		include, err := entry.indexRules()
		if err != nil {
			return nil, fmt.Errorf("repos.lock 的 repos[%d].%w", i, err)
		}
		repos = append(repos, Repository{Revision: entry.Revision, Allow: entry.Allow, IndexInclude: include})
	}
	return repos, nil
}

func validateAllow(allow []string) error {
	if len(allow) == 0 {
		return errors.New("allow 不能为空")
	}
	for i, rule := range allow {
		if !validRule(rule) || strings.Contains(rule, "*") {
			return fmt.Errorf("allow[%d] 应为相对文件或目录路径", i)
		}
		// 父目录可能后出现。双向检查同仓规则，保留原下标，不替配置者猜测授权范围。
		for j, prev := range allow[:i] {
			if ruleCovers(prev, rule) || ruleCovers(rule, prev) {
				return fmt.Errorf("allow[%d] 与 allow[%d] 重叠，请只保留需要的授权范围", j, i)
			}
		}
	}
	return nil
}

// ruleCovers 判断读取规则能否覆盖另一条清单规则。文件只认全名，目录保留末尾的 /，
// 因而 flow/ 覆盖 flow/xx/ 和 flow/a.go，但不会覆盖 flow_extra/。
func ruleCovers(allowed, rule string) bool {
	return allowed == rule || strings.HasSuffix(allowed, "/") && strings.HasPrefix(rule, allowed)
}

func (e lockEntry) indexRules() ([]string, error) {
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
		if !slices.ContainsFunc(e.Allow, func(allowed string) bool {
			return ruleCovers(allowed, rule)
		}) {
			return nil, fmt.Errorf("index_include[%d] 超出 allow 范围", i)
		}
	}
	return include, nil
}

func validRule(rule string) bool {
	// 直接检查清单原文，不能先 Clean 抹掉 .. 等越界线索。根目录也不能作为授权规则。
	name := strings.TrimSuffix(rule, "/")
	return name != "." && fs.ValidPath(name) && strings.TrimSpace(name) != "" &&
		!strings.ContainsAny(name, "\\:\x00\r\n?[]")
}
