package native

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"strings"
)

// errInvalidAnswerFormat 仅表示候选正文不符合约定。是否允许修正、如何结束任务由循环判断。
var errInvalidAnswerFormat = errors.New("候选答案格式无效")

// answerCandidate 只包含模型可提交的字段。解析时保留原值，核验后另建候选，最终状态由应用提供。
type answerCandidate struct {
	Claims   []candidateClaim `json:"claims"`   // 解析时为原始结论，核验后仅保留有目录依据的路径事实，缺证时为空数组。
	Unknowns []string         `json:"unknowns"` // 模型说明的缺口及应用移除结论的原因。没有缺口时也须传空数组。
}

// candidateClaim 表示一条结论及它所引用的证据编号。
type candidateClaim struct {
	Text        string   `json:"text"`         // 解析时为模型原句，核验后为应用根据清单生成的标准句。
	EvidenceIDs []string `json:"evidence_ids"` // 解析时按原值保留非空白编号，核验后按首次出现顺序去重。
}

// parseAnswerCandidate
// 输入：已由 classifyReply 确认正常停止且没有工具调用的助手正文。
// 输出：结构完整的候选答案，或零值和可由 errors.Is 识别的 errInvalidAnswerFormat。
// 逻辑简述：严格解码单个 JSON 对象，再检查必填数组和每一项。此处不查证据，也不判定结论真假。
// case：{"claims":[{"text":"根目录有 compose/","evidence_ids":["E9"]}],"unknowns":[]} 可以解析，E9 是否存在另查。
func parseAnswerCandidate(content string) (answerCandidate, error) {
	var candidate answerCandidate
	// v2 默认区分大小写、拒绝重复键。显式禁止未知字段，避免接受模型自行填写的 status、evidence 等。
	if err := json.Unmarshal([]byte(content), &candidate, json.RejectUnknownMembers(true)); err != nil {
		// 解码器可能已写入部分字段，错误也可能包含模型原文。丢弃整个候选，只返回固定提示。
		return answerCandidate{}, fmt.Errorf("%w：需要符合约定的单个 JSON 对象", errInvalidAnswerFormat)
	}
	if candidate.Claims == nil || candidate.Unknowns == nil {
		// 在新建的零值结构上，缺失和 null 均为 nil，显式的 [] 则是非 nil 空切片。
		return answerCandidate{}, fmt.Errorf("%w：claims 和 unknowns 必须都是数组", errInvalidAnswerFormat)
	}
	if len(candidate.Claims) == 0 && len(candidate.Unknowns) == 0 {
		// 允许没有结论，但至少要说明缺少什么材料，不能把空答复当作已说明的证据不足。
		return answerCandidate{}, fmt.Errorf("%w：没有结论时需要说明未知项", errInvalidAnswerFormat)
	}
	// 一个候选要整体交给后续核验。不能静默略过非法结论，留下看似完整的其余部分。
	for i, claim := range candidate.Claims {
		if strings.TrimSpace(claim.Text) == "" {
			return answerCandidate{}, fmt.Errorf("%w：claims[%d].text 不能为空", errInvalidAnswerFormat, i)
		}
		if len(claim.EvidenceIDs) == 0 {
			return answerCandidate{}, fmt.Errorf("%w：claims[%d].evidence_ids 至少需要一个编号", errInvalidAnswerFormat, i)
		}
		for j, id := range claim.EvidenceIDs {
			// 只判空，不把 " E1 " 改成 "E1"，否则会让原本无法命中的编号通过后续精确反查。
			if strings.TrimSpace(id) == "" {
				return answerCandidate{}, fmt.Errorf("%w：claims[%d].evidence_ids[%d] 不能为空", errInvalidAnswerFormat, i, j)
			}
		}
	}
	// null 元素能解码成字符串零值，逐项检查可以防止用无内容的占位项冒充缺口说明。
	for i, unknown := range candidate.Unknowns {
		if strings.TrimSpace(unknown) == "" {
			return answerCandidate{}, fmt.Errorf("%w：unknowns[%d] 不能为空", errInvalidAnswerFormat, i)
		}
	}
	return candidate, nil
}
