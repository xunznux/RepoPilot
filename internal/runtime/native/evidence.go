package native

import (
	"fmt"
	"slices"

	"xunznux.top/repopilot/internal/core"
)

// taskEvidence 只覆盖一次 ask 的所有模型轮次，零值可用，由驱动循环的 goroutine 独占。
// D03 每次 list_tree 至多返回一条证据，ask 预置 12 次工具调用，按顺序查找即可。
type taskEvidence struct {
	trees []recordedTree // 按首次成功回填的顺序保存不同的目录证据，首条编号为 E1。
}

// recordedTree 保留一份目录清单及其覆盖范围，供后续核对模型引用。
type recordedTree struct {
	evidence  core.Evidence // 已分配任务编号的证据，Kind 仅接受 tree，表示授权后的目录清单。
	truncated bool          // 来自 ToolResult。为 true 时清单不完整，不能据此断定缺项不存在。
}

// recordEvidenceAndBuildMessage 为可见材料编号，构造与原调用配对的 tool 消息。
// 两个调用查到相同的根目录清单时，各自保留调用 ID，但都可以引用 E1。
//
//	有证据 → registerTree 在副本上分配或复用编号 → buildToolMessage 成功后更新接收者
//	无证据 → buildToolMessage 校验结果并编码，不占用证据编号
func (t *taskEvidence) recordEvidenceAndBuildMessage(callID string, result core.ToolResult) (core.Message, error) {
	if len(result.Evidence) == 0 {
		// 空集和可回填失败不占号。成功却缺少证据等异常仍由转换函数统一拒绝。
		return buildToolMessage(callID, result)
	}

	// ToolResult 按值传递仍共享证据切片。分别复制输入和登记表，避免失败时污染任何一方。
	result.Evidence = slices.Clone(result.Evidence)
	pendingEvidence := taskEvidence{trees: slices.Clone(t.trees)}
	for i, e := range result.Evidence {
		if e.ID != "" {
			// 工具无权指定或复用任务编号。拒绝预填值，错误中不回显外部内容。
			return core.Message{}, fmt.Errorf("%w：evidence[%d] 已带编号", errInvalidToolResult, i)
		}
		result.Evidence[i].ID = pendingEvidence.registerTree(e, result.Truncated)
	}

	msg, err := buildToolMessage(callID, result)
	if err != nil {
		// 即使只在最后一项或编码时失败，也不能留下模型没有收到的证据编号。
		return core.Message{}, err
	}
	*t = pendingEvidence
	return msg, nil
}

// registerTree
// 输入：工具尚未编号的一项目录证据和本次清单的截断标记。
// 输出：重复证据返回原编号，新证据按首次出现顺序追加并返回新编号。
// 逻辑简述：只在待确认的副本上调用。按来源、可见子项和完整性比较，同一结果内也能复用编号。
// case：同一提交的根目录都只显示 compose/，完整与截断两种结果应分别编号。
func (t *taskEvidence) registerTree(e core.Evidence, truncated bool) string {
	for _, entry := range t.trees {
		prev := entry.evidence
		// 命中同一棵 Git 树仍可能看到不同的子项。调用 ID、结果摘要和内部排名都不参与比较。
		if prev.Kind == e.Kind && prev.Repo == e.Repo && prev.SHA == e.SHA &&
			prev.Path == e.Path && prev.Text == e.Text && entry.truncated == truncated {
			return prev.ID
		}
	}
	e.ID = fmt.Sprintf("E%d", len(t.trees)+1)
	t.trees = append(t.trees, recordedTree{evidence: e, truncated: truncated})
	return e.ID
}

// lookup
// 输入：模型在最终回答中引用的原始证据编号。
// 输出：命中时返回本任务登记的目录证据副本和 true，未知编号返回零值和 false。
// 逻辑简述：精确匹配已登记的编号。存在性检查通过后，仍要判断清单能否支持具体结论。
// case：只登记了 E1 时，E01、E2 和 call_001 都查不到。
func (t *taskEvidence) lookup(id string) (recordedTree, bool) {
	for _, entry := range t.trees {
		if entry.evidence.ID == id {
			return entry, true
		}
	}
	return recordedTree{}, false
}
