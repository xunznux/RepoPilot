package core

import "io/fs"

// TreeEntry 表示当前目录的一个直接子项。Name 不含目录分隔符，Mode 使用 Go 文件类型。
// 数据源负责映射外部类型，未知类型不能用零值代替，否则会被当成普通文件。
type TreeEntry struct {
	Name string
	Mode fs.FileMode
}

// TreeListing 只包含一层目录。即使条目很少，数据源也可能只返回了部分结果。
type TreeListing struct {
	Entries   []TreeEntry
	Truncated bool
}
