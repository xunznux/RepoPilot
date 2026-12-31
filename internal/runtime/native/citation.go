package native

import (
	"fmt"
	"slices"

	"xunznux.top/repopilot/internal/core"
)

// errInvalidCitation 表示模型给出了结论，但没有一条结论的引用能全部查回。
// 沿用公共错误身份，命令层可用 errors.Is 区分引用失败与正文格式错误。
var errInvalidCitation = core.ErrInvalidCitation

// checkCitations 按原序逐条核实候选结论。每条都引用了未知编号时，返回 errInvalidCitation。
//
//	lookup → 核对本条全部编号，缺一个就移除整条
//	       → treeFactText → matchTreeEntry，检查每份目录清单是否直接支持同一路径
//	       → 保留标准句和去重编号，或将无法证实的结论记为缺口
func (t *taskEvidence) checkCitations(repo core.Repo, candidate answerCandidate) (answerCandidate, error) {
	if len(candidate.Claims) == 0 {
		// 模型明确说明缺少材料，没有提出需要查证的结论。保留原有空数组和缺口。
		return candidate, nil
	}

	checked := answerCandidate{
		Claims:   make([]candidateClaim, 0, len(candidate.Claims)),
		Unknowns: slices.Clone(candidate.Unknowns),
	}
	// 只要有一条结论的编号全部可查，后续路径核验失败就记为缺口，避免误报全部引用无效。
	var hasClaimWithKnownIDs bool
claims:
	for i, claim := range candidate.Claims {
		var ids []string
		var sources []core.Evidence
		for _, id := range claim.EvidenceIDs {
			entry, ok := t.lookup(id)
			if !ok {
				// 跳到下一条结论，避免只删掉未知编号后沿用原结论。缺口只记录原序号，不回显模型原文。
				checked.Unknowns = append(checked.Unknowns, fmt.Sprintf("第 %d 条候选结论引用了本次未返回的证据，已移除。", i+1))
				continue claims
			}
			// 单条的不同编号最多与任务证据一样多。每条从空切片开始，允许其他结论再引用 E1。
			if !slices.Contains(ids, id) {
				ids = append(ids, id)
				sources = append(sources, entry.evidence)
			}
		}
		// 同一轮遍历保留原始序号。即使第 2 条缺号，第 3 条材料不足也仍应报告第 3 条。
		hasClaimWithKnownIDs = true
		text, ok := treeFactText(repo, sources, claim.Text)
		if !ok {
			// 有编号但没有直接依据，保留缺口。不能让未核实的原文进入结论或错误提示。
			checked.Unknowns = append(checked.Unknowns, fmt.Sprintf("第 %d 条候选结论无法从所引目录清单直接确认，已移除。", i+1))
			continue
		}
		checked.Claims = append(checked.Claims, candidateClaim{Text: text, EvidenceIDs: ids})
	}
	if !hasClaimWithKnownIDs {
		// 不能把全部引用失败伪装成模型主动说明证据不足，也不能触发 JSON 格式修正。
		return answerCandidate{}, errInvalidCitation
	}
	return checked, nil
}
