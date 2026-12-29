package github

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// sortedAllow 仅在加载当前仓库时使用。原始顺序仍用于返回清单和继承 index_include。
type sortedAllow []string

func validateAllow(allow []string) (sortedAllow, error) {
	// 现有两份授权各有 5～6 条。预留 8 个位置供小清单排序，更多规则由 append 扩容。
	return sortAllow(allow, make([]string, 0, 8))
}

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

// covers 只接收已验证格式的入库规则。授权互不重叠，匹配的目录与目标之间
// 不可能夹着另一条授权，所以精确查找未命中时只需检查插入点的前一项。
func (a sortedAllow) covers(rule string) bool {
	i, exact := slices.BinarySearch(a, rule)
	return exact || i > 0 && ruleCovers(a[i-1], rule)
}

// 文件只认全名。目录规则保留末尾的 /，所以 flow/ 不会覆盖 flow_extra/。
func ruleCovers(allowed, rule string) bool {
	return allowed == rule || strings.HasSuffix(allowed, "/") && strings.HasPrefix(rule, allowed)
}

// allowTrie 按路径段建树。first 是最早创建该节点的规则下标，仅在新建节点时写入、
// 不会被后续规则覆盖；叶节点代表一条完整规则。
type allowTrie struct {
	first    int
	children map[string]*allowTrie
}

// insert 按清单原顺序插入规则。发生重叠时返回被撞规则的最早下标和 true，
// 遇到首个冲突即停止；无冲突返回 (0, false)，此时下标 0 无含义。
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

// 正常加载时无需建树。仅在确认重叠后，按原顺序找出首次冲突的两个下标。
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
