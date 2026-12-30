package core

// Evidence 记录一条可回查的依据。目录和代码按锁定提交定位，历史记录按来源和时间定位。
type Evidence struct {
	ID string // 供最终回答引用的任务内证据编号。工具刚返回时可为空，由调用方编号。
	// Kind 标识证据来源。当前 tree 表示目录清单。方案还约定 code 表示源码，test 表示测试，
	// issue 表示议题，pr 表示拉取请求。
	Kind   string
	Repo   string // 来源仓库的 owner/repo，如 cloudwego/eino。
	SHA    string // 目录或代码所属快照的完整提交 SHA。
	Path   string // 仓库内的相对目录或文件路径，根目录用 "." 表示。
	Blob   string // 文件内容对应的 Git blob SHA，用于核对原文版本。
	Symbol string // 证据涉及的代码符号，如方法名，无法定位时留空。
	Text   string // 可核对的目录清单、代码片段或历史资料摘要。
	URL    string // 便于回查原始资料的链接，如 Issue 或 PR 的页面地址。

	Number         int    // Issue 或 PR 在来源仓库中的编号。
	RetrievedAt    string // 获取该条历史资料的时间，使用 UTC 的 RFC 3339 格式。
	MergedAt       string // PR 的合并时间，使用 UTC 的 RFC 3339 格式，空值表示尚无合并证据。
	MergeCommitSHA string // PR 对应的合并提交 SHA，用于追溯历史变更。

	Start     int     // 代码片段的起始行号，从 1 开始，包含该行。
	End       int     // 代码片段的结束行号，包含该行。
	RankBM25  int     // BM25 词法检索排名，从 1 开始，0 表示该路未命中。
	RankDense int     // 向量检索排名，从 1 开始，0 表示该路未命中。
	RRFScore  float64 // 各路排名经倒数排名融合（RRF）得到的分数。
}
