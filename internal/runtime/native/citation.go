package native

import (
	"errors"
	"fmt"
	"slices"
)

// errInvalidCitation 表示模型给出了结论，但没有一条结论的引用能全部查回。
var errInvalidCitation = errors.New("候选答案引用核验失败")

// checkCitations
// 输入：已通过结构解析的候选答案，以及与本次生成所见完整历史对应的任务证据表。
// 输出：所有引用都能查回的候选结论及缺口。原有结论全部失效时返回零值和 errInvalidCitation。
// 逻辑简述：每条结论单独核对原始编号，任一编号缺失就移除整条。同一条内按首次出现去重。
// case：本次只返回 E1、E2。第一条引用 [E1,E1]，第二条引用 [E2,E9]，只保留第一条和一个 E1。
func (t *taskEvidence) checkCitations(candidate answerCandidate) (answerCandidate, error) {
	if len(candidate.Claims) == 0 {
		// 模型明确说明缺少材料，没有提出需要查证的结论。保留原有空数组和缺口。
		return candidate, nil
	}

	checked := answerCandidate{
		Claims:   make([]candidateClaim, 0, len(candidate.Claims)),
		Unknowns: slices.Clone(candidate.Unknowns),
	}
claims:
	for i, claim := range candidate.Claims {
		var ids []string
		for _, id := range claim.EvidenceIDs {
			if _, ok := t.lookup(id); !ok {
				// 跳到下一条结论，避免只删掉未知编号后沿用原结论。缺口只记录原序号，不回显模型原文。
				checked.Unknowns = append(checked.Unknowns, fmt.Sprintf("第 %d 条候选结论引用了本次未返回的证据，已移除。", i+1))
				continue claims
			}
			// 单条的不同编号最多与任务证据一样多。每条从空切片开始，允许其他结论再引用 E1。
			if !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
		// 能查回全部编号只说明来源存在，仍需另行判断清单是否支持结论。
		checked.Claims = append(checked.Claims, candidateClaim{Text: claim.Text, EvidenceIDs: ids})
	}
	if len(checked.Claims) == 0 {
		// 不能把全部引用失败伪装成模型主动说明证据不足，也不能触发 JSON 格式修正。
		return answerCandidate{}, errInvalidCitation
	}
	return checked, nil
}
