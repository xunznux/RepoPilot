package core

// Evidence 记录一条可回查的依据。目录和代码按锁定提交定位，历史记录按来源和时间定位。
type Evidence struct {
	ID     string
	Kind   string
	Repo   string
	SHA    string
	Path   string
	Blob   string
	Symbol string
	Text   string
	URL    string

	// Issue 和 PR 的时间使用 UTC 的 RFC 3339 格式。MergedAt 为空表示没有合并证据。
	Number         int
	RetrievedAt    string
	MergedAt       string
	MergeCommitSHA string

	Start, End int // 代码行号从 1 起，两端均包含。
	// 排名从 1 起，0 表示该路未命中。
	RankBM25, RankDense int
	RRFScore            float64
}
