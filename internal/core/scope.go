package core

// Scope 由应用为本次任务绑定。未指定仓库时没有读取权限，不能回退到默认仓库。
// 按值传递仍会共享切片的底层数组，工具应只读使用。
type Scope struct {
	Repos []Repo // 本次任务获准访问的仓库与版本。list_tree 要求恰好绑定一个仓库。
}

// Repo 表示锁定的仓库版本及其路径规则。模型实参不能覆盖这些字段。
type Repo struct {
	Name         string   // 规范化的 owner/repo。
	SHA          string   // 完整的提交 SHA。
	Allow        []string // 目录以 / 结尾，文件按完整相对路径匹配。
	IndexInclude []string // nil 继承 Allow，显式空切片不入库。索引规则不能扩大读取权限。
}
