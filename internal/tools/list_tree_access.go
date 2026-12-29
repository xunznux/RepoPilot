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
	Mode     accessMode
	Children []string // 仅部分可见时使用。候选按名称排序去重，目录保留末尾的 /。
}

// checkListTreePermission 判断能否列出目标目录 target，以及本层哪些直接子项可见。
// 用完整的请求路径和已校验的单仓授权规则判断权限，仅在生成本层候选时提取相对路径的首段。
// 例如只授权 flow/agent/react/ 时，列出 flow 得到 accessPartial，候选只有 agent/。
// 直接请求 flow/agent/react 则得到 accessFull。每次查询都使用原始 allow，不能用候选替代。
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

// allowsChild 判断数据源返回的单个直接子项能否在本次列举中展示。
// a.Mode 是当前目录的访问范围，name 是不含 / 的子项名称，mode 是该子项的 Go 文件类型标志。
// 例如列出 flow 时，若候选只有 agent/，则展示目录 agent，隐藏同名普通文件。
// 展示目录名不代表授权读取其内容。进入该目录时须用原始授权重新调用 checkListTreePermission。
// 数据源须显式转换 Git 条目类型，不能把 Git 的原始 mode 直接强转为 fs.FileMode。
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

// Git 路径以 / 分段。根目录的特殊写法 . 仅在请求入口处理。
func validTreePath(name string) bool {
	return name != "." && fs.ValidPath(name) && !strings.ContainsAny(name, "\\:\x00\r\n")
}
