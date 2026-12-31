package native

import (
	"context"
	"crypto/rand"
	"errors"
	"io/fs"
	"net/url"
	"slices"
	"strings"

	"xunznux.top/repopilot/internal/core"
)

var (
	errTreeTimeout     = errors.New("目录读取超时")
	errTreeUnavailable = errors.New("目录读取不可用")
)

// run
// 输入：本次任务上下文、可信调用方分配的运行编号（可空）、模型和工具声明。每次使用新任务状态。
// 输出：一次任务的 Answer 和可分类的错误。失败时仍返回运行编号、停止原因和允许保留的证据定位。
// 逻辑简述：先确定编号，再驱动唯一的循环。先处理任务失败，正常结束时才按已核验的结论和缺口分类。
// 第一阶段    初始化任务标识和返回对象
//
//	↓
//
// 第二阶段    调用 runLoop 执行业务
//
//	↓
//
// 第三阶段    判断任务是否真正正常结束
//
//	↓
//
// 第四阶段    根据核验结果确定回答状态
//
//	↓
//
// 第五阶段    筛选证据，组装最终 Answer
// case：前两轮查到 E1、E2，第三次生成遇到网络错误，返回 failed/dependency_error、两份定位和空结论。
func (s *taskState) run(ctx context.Context, runID string, model core.Model, specs []core.ToolSpec) (core.Answer, error) {
	if strings.TrimSpace(runID) == "" {
		// 即使首次生成前就已取消，也能用同一个编号追溯本次任务。
		runID = rand.Text()
	}
	answer := core.Answer{RunID: runID, Claims: []core.Claim{}, Evidence: []core.Evidence{}, Unknowns: []string{}}
	// 入口可能在检查旧表之前就因取消退出，不能把旧任务的证据当成本次已完成的结果。
	startedEmpty := len(s.evidence.trees) == 0
	// ReAct 循环
	candidate, err := s.runLoop(ctx, model, specs)
	if err == nil {
		// 工具故障可以回填给模型。若所有读取都失败，模型正常停止也不能证明查证完成。
		switch s.readCode {
		case "TIMEOUT":
			err = errTreeTimeout
		case "UNAVAILABLE", "RATE_LIMITED":
			err = errTreeUnavailable
		}
	}
	if err != nil {
		answer.Status, answer.StopReason = "failed", failureReason(err)
		// 只保留完整轮次的定位，不把失败时的材料提升为结论。权限拒绝时收起全部定位。
		if startedEmpty && answer.StopReason != "forbidden" && len(s.scope.Repos) == 1 {
			answer.Evidence = s.evidence.locations(s.scope.Repos[0], nil)
		}
		return answer, &deliveryError{reason: answer.StopReason, cause: err}
	}

	// 最后一次生成可能恰好用尽余额。只在循环确实被预算阻止时报告预算不足。
	answer.Unknowns = slices.Clone(candidate.Unknowns)
	if len(candidate.Claims) == 0 {
		// 解析和核验保证此时有缺口。未支持结论的清单仍留在任务表中。
		answer.Status, answer.StopReason = "abstained", "insufficient_evidence"
		return answer, nil
	}
	answer.Status, answer.StopReason = "answered", "complete"
	if len(answer.Unknowns) != 0 {
		answer.Status, answer.StopReason = "partial", "insufficient_evidence"
	}
	referenced := make(map[string]bool)
	for _, claim := range candidate.Claims {
		answer.Claims = append(answer.Claims, core.Claim{Text: claim.Text, EvidenceIDs: slices.Clone(claim.EvidenceIDs)})
		for _, id := range claim.EvidenceIDs {
			referenced[id] = true
		}
	}
	answer.Evidence = s.evidence.locations(s.scope.Repos[0], referenced)
	return answer, nil
}

// locations
// 输入：当前任务绑定的仓库与版本、保留结论用到的编号集合。nil 专供失败时提取全部已完成的材料。
// 输出：按登记顺序排列的目录证据定位，保留原编号和应用构造的链接。
// 逻辑简述：逐份从正式表选取字段。授权过滤由 list_tree 完成，这里再核对来源和路径，不复制清单、排名或外部链接。
// case：只引用 E2 时仍叫 E2，Path 为 compose，链接指向本次提交下的 compose 目录。
func (t *taskEvidence) locations(repo core.Repo, referenced map[string]bool) []core.Evidence {
	locations := []core.Evidence{}
	for _, tree := range t.trees {
		e := tree.evidence
		if referenced != nil && !referenced[e.ID] {
			continue
		}
		if e.Kind != "tree" || e.Repo != repo.Name || e.SHA != repo.SHA || !fs.ValidPath(e.Path) || strings.ContainsAny(e.Path, "\\:\x00\r\n") {
			// 失败路径可能尚未经过结论核验，不能借机交付其他版本或非法路径。
			continue
		}
		link := url.URL{Scheme: "https", Host: "github.com", Path: "/" + repo.Name + "/tree/" + repo.SHA}
		if e.Path != "." {
			// URL.Path 保留 Git 原名，String 统一转义空格、# 和百分号等字符。
			link.Path += "/" + e.Path
		}
		locations = append(locations, core.Evidence{
			ID: e.ID, Kind: e.Kind, Repo: repo.Name, SHA: repo.SHA, Path: e.Path, URL: link.String(),
		})
	}
	return locations
}

// failureReason
// 输入：循环返回的非空错误，或所有目录读取均失败时的最终原因。
// 输出：应用定义的稳定停止原因，不包含底层错误原文。
// 逻辑简述：沿错误链识别终止原因。正文和引用错误同属无效输出，调用方仍可单独识别 core.ErrInvalidCitation。
func failureReason(err error) string {
	switch {
	case errors.Is(err, errToolForbidden):
		return "forbidden"
	case errors.Is(err, context.Canceled):
		return "cancelled"
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, errTreeTimeout):
		return "timeout"
	case errors.Is(err, errModelBudgetExhausted), errors.Is(err, errToolBudgetExhausted):
		return "budget_exhausted"
	case errors.Is(err, core.ErrInvalidModelResponse), errors.Is(err, errInvalidReply),
		errors.Is(err, errReplyTruncated), errors.Is(err, errReplyFiltered),
		errors.Is(err, errMissingToolCallID), errors.Is(err, errDuplicateToolCallID),
		errors.Is(err, errReusedToolCallID), errors.Is(err, errToolNotOffered),
		errors.Is(err, errInvalidAnswerFormat), errors.Is(err, errInvalidCitation):
		return "invalid_output"
	default:
		// 包括模型请求失败、工具实现缺失或返回结果不可用。不能按正常缺证交付。
		return "dependency_error"
	}
}

// deliveryError 让调用方可以检查本地错误链，普通打印只显示固定的停止原因。
type deliveryError struct {
	reason string // 对应 Answer.StopReason 中的 forbidden、cancelled、timeout、budget_exhausted、invalid_output 或 dependency_error。
	cause  error  // 仅供 errors.Is 和 errors.As 辨别的原始错误，不写入 Answer。
}

// Error
// 输入：无显式参数。
// 输出：仅含应用分类的安全摘要。
// 逻辑简述：避免拼接可能包含原始请求或服务端正文的错误。
func (e *deliveryError) Error() string { return "任务失败（" + e.reason + "）" }

// Unwrap
// 输入：无显式参数。
// 输出：交付失败的原始原因。
// 逻辑简述：只向本地错误检查暴露底层原因，不改变可打印摘要。
func (e *deliveryError) Unwrap() error { return e.cause }
