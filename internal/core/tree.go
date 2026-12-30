package core

import "io/fs"

// TreeEntry 表示当前目录的一个直接子项。Name 不含目录分隔符，Mode 使用 Go 文件类型。
// 数据源负责映射外部类型，未知类型不能用零值代替，否则会被当成普通文件。
type TreeEntry struct {
	Name string // 单个子项的名称，不带父路径或目录末尾的斜杠。
	// Mode 在 GitHub 读取器中取 0644（普通文件）、0755（可执行文件）、fs.ModeDir（目录）、
	// fs.ModeSymlink（符号链接）或 fs.ModeIrregular（子模块）。
	Mode fs.FileMode
}

// TreeListing 只包含一层目录。即使条目很少，数据源也可能只返回了部分结果。
type TreeListing struct {
	Entries   []TreeEntry // 数据源返回的直接子项，交给 list_tree 按本次任务权限筛选。
	Truncated bool        // 为 true 时数据源未提供完整列表，空切片也不能证明目录为空。
}
