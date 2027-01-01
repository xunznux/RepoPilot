package github

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// sortedAllow 仅在加载当前仓库时使用。原始顺序仍用于返回清单和继承 index_include。
type sortedAllow []string

// validateAllow
// 输入：allow 是单个仓库的原始读取授权列表。
// 输出：成功返回可供入库规则查询的 sortedAllow，列表为空、格式非法或规则重叠时返回 nil 和错误。
// 逻辑简述：为 sortAllow 提供独立缓冲区，在副本上排序，保留清单原顺序。
func validateAllow(allow []string) (sortedAllow, error) {
	// 现有两份授权各有 5～6 条。预留 8 个位置供小清单排序，更多规则由 append 扩容。
	return sortAllow(allow, make([]string, 0, 8))
}

// sortAllow
// 输入：allow 是原始授权，buf 是与 allow 不共享底层数组的临时切片。
// 输出：成功返回可能复用 buf 的有序切片，失败返回 nil 和按原始顺序定位的首个错误。
// 逻辑简述：找到首个格式错误，对此前的合法规则复制排序，再检查相邻项。发现重叠时按清单原顺序还原冲突下标。
// case：输入 ["z/", "z/a.go", "../bad"] 时，先报告前两条规则重叠。
func sortAllow(allow, buf []string) (sortedAllow, error) {
	if len(allow) == 0 {
		return nil, errors.New("allow 不能为空")
	}
	var formatErr error
	for i, rule := range allow {
		if !validRule(rule) || strings.Contains(rule, "*") {
			// 先检查这条规则之前的有效部分，避免后面的格式错误掩盖更早的重叠。
			formatErr = fmt.Errorf("allow[%d] 应为相对文件或目录路径", i)
			allow = allow[:i]
			break
		}
	}

	ordered := append(buf[:0], allow...)
	slices.Sort(ordered)
	// 目录保留末尾的 /，所有后代在字典序中紧跟目录，形成连续区间。
	// 只要有重叠，排序后就有一对相邻项发生覆盖。原清单的首个冲突需另行定位。
	for i := 1; i < len(ordered); i++ {
		if ruleCovers(ordered[i-1], ordered[i]) {
			return nil, allowOverlapError(allow)
		}
	}
	if formatErr != nil {
		return nil, formatErr
	}
	return ordered, nil
}

// covers
// 输入：a 是有序且互不重叠的读取授权，rule 是已通过格式检查的入库规则。
// 输出：读取授权覆盖 rule 时返回 true，否则返回 false。
// 逻辑简述：二分查找精确匹配。若未命中，因授权互不重叠，只有插入点前一项可能是覆盖目标的目录。
// case：授权 compose/ 可覆盖 compose/tool*.go。
func (a sortedAllow) covers(rule string) bool {
	i, exact := slices.BinarySearch(a, rule)
	return exact || i > 0 && ruleCovers(a[i-1], rule)
}

// ruleCovers
// 输入：allowed 是一条读取授权，rule 是待匹配规则，两者均已校验格式。
// 输出：allowed 覆盖 rule 时返回 true，否则返回 false。
// 逻辑简述：文件按完整名称匹配，目录按保留末尾 / 的前缀匹配。
// case：flow/ 覆盖 flow/agent/，不覆盖 flow_extra/。
func ruleCovers(allowed, rule string) bool {
	return allowed == rule || strings.HasSuffix(allowed, "/") && strings.HasPrefix(rule, allowed)
}

// allowTrie 按路径段建树。first 是最早创建该节点的规则下标，仅在新建节点时写入、
// 不会被后续规则覆盖；叶节点代表一条完整规则。
type allowTrie struct {
	first    int                   // 首次创建该节点的规则在原始 allow 中的下标，根节点不用。
	children map[string]*allowTrie // 按下一段路径查找子节点，目录段保留末尾的 /。
}

// insert
// 输入：node 是前缀树根节点，rule 是按清单顺序插入的授权规则，index 是它的原始下标。
// 输出：冲突时返回与当前规则重叠的最早下标和 true。成功返回 (0, false)，此时下标无含义。
// 逻辑简述：按路径段查找或创建节点，保留首次经过的下标。遇到重复规则或父子覆盖时立即停止。
// case：依次插入 a/z.go、a/b.go 和 a/，第三次返回 (0, true)。
func (node *allowTrie) insert(rule string, index int) (int, bool) {
	for len(rule) > 0 {
		// 把 / 留在目录段内，单文件 a 和目录 a/ 走不同的边。
		n := len(rule)
		if slash := strings.IndexByte(rule, '/'); slash >= 0 {
			n = slash + 1
		}
		part := rule[:n]
		rule = rule[n:]
		child := node.children[part]
		if child == nil {
			if node.children == nil {
				node.children = make(map[string]*allowTrie)
			}
			child = &allowTrie{first: index}
			node.children[part] = child
		} else if child.children == nil || rule == "" {
			// 同名段相遇，满足任一条件即判定授权重叠，返回被撞规则的最早下标：
			// 1. child.children == nil：旧规则在此节点结束（旧叶子，即同名文件或
			//    父目录），当前规则是它的重复项或后代；
			// 2. rule == ""：当前规则先结束，而已有规则继续向下，当前规则成了
			//    已有后代的父目录或重复项。
			// 两种情况都立即返回：调用方只需要第一对冲突的原始下标来生成错误信息。
			return child.first, true
		}
		// 段相同但两条规则都还有剩余路径，说明只是公共前缀，下移后继续比较。
		node = child
	}
	return 0, false
}

// allowOverlapError
// 输入：allow 是已确认存在重叠的原始授权列表。
// 输出：返回包含首对冲突下标的错误，不回显具体路径。
// 逻辑简述：按清单顺序向前缀树插入规则，遇到首对冲突即返回。无法还原下标时仍返回重叠错误。
func allowOverlapError(allow []string) error {
	var root allowTrie
	for i, rule := range allow {
		if j, found := root.insert(rule, i); found {
			return fmt.Errorf("allow[%d] 与 allow[%d] 重叠，请只保留需要的授权范围", j, i)
		}
	}
	// 排序已判定重叠，即使无法还原下标也不能放行。
	return errors.New("allow 规则重叠")
}
