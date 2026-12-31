package main

import (
	"encoding/json"
	"errors"
	"io"

	"xunznux.top/repopilot/internal/core"
)

// askAnswerJSON 定义 ask 的公开答复。内部对象增加字段时，命令输出仍以这里的约定为准。
type askAnswerJSON struct {
	RunID string `json:"run_id"` // 本次运行的编号，失败时也用于关联诊断信息。
	// Status 表示 answered 完整回答、partial 部分有据、abstained 正常缺证、failed 异常终止。
	Status string `json:"status"`
	// StopReason 表示 complete 完整、insufficient_evidence 依据不足、forbidden 越权、cancelled 取消、
	// timeout 超时、dependency_error 依赖故障、budget_exhausted 预算不足、invalid_output 输出无效。
	StopReason string                `json:"stop_reason"`
	Claims     []askClaimJSON        `json:"claims"`   // 已核验的结论，缺证或异常终止时为空数组。
	Evidence   []askTreeEvidenceJSON `json:"evidence"` // 运行时允许交付的目录定位，失败时也可能有值。
	Unknowns   []string              `json:"unknowns"` // 未解决的问题及原因，保留运行时给出的顺序。
}

// askClaimJSON 保留一条结论与本次证据的对应关系。
type askClaimJSON struct {
	Text        string   `json:"text"`         // 已核验的路径事实，如“存在路径「compose/」”。
	EvidenceIDs []string `json:"evidence_ids"` // 支持该结论的原始证据编号，按引用顺序排列。
}

// askTreeEvidenceJSON 只提供回查目录所需的字段。目录清单、检索排名等留在内部。
type askTreeEvidenceJSON struct {
	ID   string `json:"id"`   // 本次运行的证据编号，如 E2，与结论中的 evidence_ids 对应。
	Kind string `json:"kind"` // D03 只支持 tree，表示目录清单。
	Repo string `json:"repo"` // 命中锁清单的仓库名，如 cloudwego/eino。
	SHA  string `json:"sha"`  // 锁定的完整提交 SHA。
	Path string `json:"path"` // 实际查阅的目录，根目录用 "."，子目录如 "compose"。
	URL  string `json:"url"`  // 运行时按仓库、提交和目录构造的回查链接。
}

// writeAskAnswer
// 输入：JSON 的写入目标和运行时交付的答复。运行前的参数或配置错误由命令入口处理。
// 输出：一份以换行结尾的 JSON，或不支持的证据类型、编码及写入错误。
// 逻辑简述：逐层选取公开字段，保留原编号和顺序。运行状态已经确定，这里不再筛选结论或证据。
// case：查询根目录后确认 compose/，结论引用 E1，证据路径仍是 "."。第三次生成失败时可有 E1、E2 和空结论。
func writeAskAnswer(w io.Writer, answer core.Answer) error {
	// 空集合也要输出 []，让下游可以直接遍历缺证或失败答复。
	out := askAnswerJSON{
		RunID: answer.RunID, Status: answer.Status, StopReason: answer.StopReason,
		Claims:   make([]askClaimJSON, len(answer.Claims)),
		Evidence: make([]askTreeEvidenceJSON, len(answer.Evidence)),
		Unknowns: append([]string{}, answer.Unknowns...),
	}
	for i, claim := range answer.Claims {
		out.Claims[i] = askClaimJSON{Text: claim.Text, EvidenceIDs: append([]string{}, claim.EvidenceIDs...)}
	}
	// 失败答复可能没有结论，却仍有允许回查的定位。单独遍历证据，避免按结论重建时丢失或重复。
	for i, e := range answer.Evidence {
		if e.Kind != "tree" {
			// 未定义其他类型的定位字段。写入前整体拒绝，避免跳过证据后留下无法回查的引用。
			return errors.New("ask 暂不支持该证据类型")
		}
		out.Evidence[i] = askTreeEvidenceJSON{
			ID: e.ID, Kind: e.Kind, Repo: e.Repo, SHA: e.SHA, Path: e.Path, URL: e.URL,
		}
	}
	return json.NewEncoder(w).Encode(out)
}
