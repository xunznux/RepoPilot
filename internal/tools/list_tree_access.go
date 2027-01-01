package tools

import (
	"io/fs"
	"slices"
	"strings"
)

type accessMode uint8

const (
	accessDenied  accessMode = iota // 零值不授予任何权限。
	accessPartial                   // 只展示通向授权目标的直接子项。
	accessFull                      // 目标目录本身已获授权。
)

type listTreeAccess struct {
	Mode     accessMode // accessDenied 拒绝列举，accessPartial 仅展示授权路径上的子项，accessFull 允许列举本层所有合法文件和目录。
	Children []string   // 仅部分可见时使用。候选按名称排序去重，目录保留末尾的 /。
}

// checkListTreePermission
// 输入：allow 是已校验的单仓任务授权，target 是解码后的完整请求路径，根目录用 "." 表示。
// 输出：listTreeAccess.Mode 为拒绝、部分可见或完整可见。仅部分可见时返回本层候选 Children。
// 逻辑简述：用完整路径匹配原始授权。授权目录及后代完整可见，祖先目录仅展示相对路径首段，非法或无关路径拒绝。
// case：只授权 flow/agent/react/ 时，列出 flow 得到 accessPartial 和 ["agent/"]，列出 flow/agent/react 得到 accessFull。
func checkListTreePermission(allow []string, target string) listTreeAccess {
	// 根目录用空前缀匹配规则。其他路径先检查原文，Clean 会抹掉 .. 等跳转。
	prefix := ""
	if target != "." {
		if !validTreePath(target) {
			return listTreeAccess{}
		}
		prefix = target + "/"
	}

	var children []string
	for _, rule := range allow {
		// 只有目录授权能覆盖请求目录及其后代。文件 a 不授予列举 a/ 的权限。
		if strings.HasSuffix(rule, "/") && strings.HasPrefix(prefix, rule) {
			return listTreeAccess{Mode: accessFull}
		}

		rest, ok := strings.CutPrefix(rule, prefix)
		if !ok || rest == "" {
			continue
		}
		// 非递归列举只取第一段，保留末尾的 / 以区分目录和文件。
		if i := strings.IndexByte(rest, '/'); i >= 0 {
			rest = rest[:i+1]
		}
		children = append(children, rest)
	}
	if len(children) == 0 {
		// 没有授权与该目录相关，不能向数据源发起列举请求。
		return listTreeAccess{}
	}
	slices.Sort(children)
	return listTreeAccess{Mode: accessPartial, Children: slices.Compact(children)}
}

// allowsChild
// 输入：a.Mode 是本层访问范围，name 是不含 / 的子项名，mode 是数据源从 Git 类型显式转换得到的 fs.FileMode。
// 输出：允许在当前层展示该项时返回 true，否则返回 false。展示目录名不会授予读取目录内容的权限。
// 逻辑简述：先排除非法名称、链接和特殊类型。完整可见时放行，部分可见时按名称和类型二分查找 a.Children，未知状态拒绝。
// case：列出 flow 时若候选只有 agent/，则放行目录 agent，隐藏同名普通文件。进入该目录时要用原始授权重新判断。
func (a listTreeAccess) allowsChild(name string, mode fs.FileMode) bool {
	// 即使完整授权，也只展示安全的单段文件名或目录名，排除链接及其他特殊类型。
	if !validTreePath(name) || strings.Contains(name, "/") {
		return false
	}
	if !mode.IsRegular() && mode.Type() != fs.ModeDir {
		return false
	}
	switch a.Mode {
	case accessFull:
		return true
	case accessPartial:
		// 文件 a 和导航目录 a/ 可以来自不同的规则，匹配时要保留类型。
		if mode.IsDir() {
			name += "/"
		}
		_, ok := slices.BinarySearch(a.Children, name)
		return ok
	default:
		return false
	}
}

// validTreePath
// 输入：name 是待检查的相对 Git 路径。
// 输出：路径符合工具的格式要求时返回 true，否则返回 false。
// 逻辑简述：按 / 检查原始路径段，拒绝空段、点段、上级跳转和禁用字符。根目录 "." 由请求入口单独处理。
// case：xx/yy 通过，xx/../yy 被拒绝。检查直接子项时还须排除含 / 的名称。
func validTreePath(name string) bool {
	return name != "." && fs.ValidPath(name) && !strings.ContainsAny(name, "\\:\x00\r\n")
}
