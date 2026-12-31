package core

import "errors"

// ErrInvalidCitation 表示所有候选结论都含本次未提供的引用。调用方可与正文格式错误分开处理。
var ErrInvalidCitation = errors.New("候选答案引用核验失败")

// Claim 是一条已核验的结论。模型提交的原始候选不直接作为交付值。
type Claim struct {
	Text        string   // 根据证据确认的事实，D03 是单条路径存在的标准句。
	EvidenceIDs []string // 支持该结论的任务内编号，按首次引用顺序去重。
}

// Answer 是一次任务的交付结果。失败时仍可读取运行编号、停止原因和允许保留的证据定位。
// 与模型输入隔离。对外 JSON 由命令适配层按字段白名单映射。
type Answer struct {
	RunID string // 应用在任务开始时确定的运行编号，生成、工具调用和错误交付共用。
	// Status 表示 answered 完整回答、partial 部分有据、abstained 正常缺证、failed 异常终止。
	Status string
	// StopReason 表示 complete 完整、insufficient_evidence 依据不足、forbidden 越权、
	// cancelled 取消、timeout 超时、dependency_error 依赖故障、budget_exhausted 预算不足、invalid_output 输出无效。
	StopReason string
	Claims     []Claim    // 按候选顺序保留的已核验结论，缺证或失败时为空。
	Evidence   []Evidence // 正常时只列结论引用的证据，失败时可保留完整轮次的定位信息，不含目录原文。
	Unknowns   []string   // 模型说明的材料缺口及应用移除问题结论的原因，不承载底层错误原文。
}
