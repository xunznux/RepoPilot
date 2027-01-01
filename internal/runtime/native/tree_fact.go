package native

import (
	"io/fs"
	"strings"
	"unicode"

	"xunznux.top/repopilot/internal/core"
)

// treeFactText
// 输入：任务仓库和锁定提交、该条结论引用的已按 Scope 过滤的目录证据、模型原句。
// 输出：应用根据清单构造的路径存在结论。任一来源不支持该事实时返回空串和 false。
// 逻辑简述：每份证据必须在同一版本直接列出同一路径。只核实存在性，不从缺项、目录名推断其他事实。
// case：根目录 E1 列出 compose/，子目录 E2 列出 tool_node.go。只有 E2 直接证明 compose/tool_node.go。
func treeFactText(repo core.Repo, sources []core.Evidence, text string) (string, bool) {
	var fact string
	for _, source := range sources {
		if source.Kind != "tree" || source.Repo != repo.Name || source.SHA != repo.SHA {
			// 其他仓库或版本可能恰好有同名路径。可反查的编号不能替代任务绑定的版本。
			return "", false
		}
		current := matchTreeEntry(source, text)
		if current == "" || (fact != "" && fact != current) {
			// 不允许靠一份有效材料掩盖另一份无关引用，也不去未引用的清单中寻找替代证据。
			return "", false
		}
		fact = current
	}
	return fact, fact != ""
}

// matchTreeEntry
// 输入：单份目录证据和待核对的完整句子。清单每行一个直接子项，目录保留末尾的 /。
// 输出：与证据完全相符的标准句，无法核实时返回空串。
// 逻辑简述：从实际条目生成可接受的整句，避免子串匹配误收同名后缀、否定句或额外推断。
// case：Path 为 compose、Text 为 tool_node.go 时，可确认“存在路径「compose/tool_node.go」”。
func matchTreeEntry(source core.Evidence, text string) string {
	prefix := ""
	if source.Path != "." {
		// Git 路径按原值匹配，不能用 Clean 或 Join 抹掉跳转、空段等异常输入。
		if !fs.ValidPath(source.Path) {
			return ""
		}
		prefix = source.Path + "/"
	}
	// 截断不会改变已列出的完整条目。无论清单是否截断，都不根据未命中断言路径不存在。
	for entry := range strings.SplitSeq(source.Text, "\n") {
		name := strings.TrimSuffix(entry, "/")
		if name == "." || !fs.ValidPath(name) || strings.Contains(name, "/") {
			// 一行只能表示一个直接子项，不能让根清单中伪造的多层路径代替子目录查询。
			continue
		}
		path := prefix + entry
		if strings.ContainsAny(path, "\\:「」") || strings.IndexFunc(path, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0 {
			// 文件名是外部数据。拒绝路径禁用字符、句式边界和不可打印字符，避免改变展示含义。
			continue
		}
		fact := "存在路径「" + path + "」"
		if text == fact || text == fact+"。" {
			return fact
		}
		// 兼容第一版示例中的两种根目录表述，仍须按实际名称构造整句，不能只查找路径片段。
		if source.Path == "." && (text == "根目录有 "+entry || text == name+" 位于根目录下的 "+entry) {
			return fact
		}
	}
	return ""
}
