package native

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"strings"

	"xunznux.top/repopilot/internal/core"
)

var errInvalidToolResult = errors.New("工具结果不符合回填约定")

// toolMessageContent 是模型可见的结果正文。即使值为 false 或没有证据，也要保留相应字段。
type toolMessageContent struct {
	// Code 表示可回填的状态。OK 表示有可见子项，EMPTY 表示确认无可见子项，BAD_ARGS 表示参数有误。
	// TIMEOUT 表示读取超时，UNAVAILABLE 包含限流等不可用原因。FORBIDDEN 表示拒绝访问，应由外层终止，不可回填。
	Code string `json:"code"`
	// Summary 简述执行结果。参数错误时提供修正提示，目录查询成功时具体子项见 Evidence。
	Summary string `json:"summary"`
	// Retryable 表示失败后是否有机会通过修正参数或重试恢复，实际操作由外层按剩余预算决定。
	Retryable bool `json:"retryable"`
	// Truncated 为 true 表示目录清单不完整。可以确认已返回的条目，不能据此断言其他条目不存在。
	Truncated bool `json:"truncated"`
	// Evidence 按工具返回顺序保存本次查询的目录证据。空集或可回填的失败结果编码为 []。
	Evidence []treeMessageEvidence `json:"evidence"`
}

// treeMessageEvidence 只暴露定位目录和核对可见子项所需的字段，避免 core.Evidence 新增字段时自动外发。
type treeMessageEvidence struct {
	// ID 是调用方分配的证据编号，如 E7，供最终回答引用。外层消息的 ToolCallID 用于关联原始请求。
	ID string `json:"id"`
	// Kind 标识证据类型。D03 只接受 tree，表示一次目录列举的结果。
	Kind string `json:"kind"`
	// Repo 是任务授权的仓库名，如 cloudwego/eino，与 SHA 一起定位本次查询的仓库版本。
	Repo string `json:"repo"`
	// SHA 是任务锁定的 Git 提交 SHA。目录缓存使用的树对象 SHA 留在数据源内部。
	SHA string `json:"sha"`
	// Path 表示查询目录相对于仓库根目录的路径，查询根目录时为 "."。
	Path string `json:"path"`
	// Text 列出 Path 下经授权过滤的直接子项，每行一项，目录名以 "/" 结尾，如 "compose/"。
	Text string `json:"text"`
}

// buildToolMessage
// 输入：callID 是助手请求的原始编号，result 是可回填的执行结果，目录证据已由调用方编号。
// 输出：成功返回一条引用原编号的 tool 消息，失败返回消息零值和可分类的错误。
// 逻辑简述：核对结果与证据，按白名单编码正文。调用方负责处理终止、重试和整轮历史，本函数不登记 ID。
// case：call_001 查询根目录，证据编号为 E7。消息的 ToolCallID 为 call_001，正文 evidence[0].id 为 E7。
func buildToolMessage(callID string, result core.ToolResult) (core.Message, error) {
	if strings.TrimSpace(callID) == "" {
		// 只用 TrimSpace 判空。回填时必须保留与助手请求完全相同的编号。
		return core.Message{}, errMissingToolCallID
	}
	if result.Code == "RATE_LIMITED" {
		// 限流等待由应用处理。模型只需知道本次查证不可用，不能看到内部等待时间或再次重发同一调用。
		// 只改动按值传入的副本，继续沿用 UNAVAILABLE 的证据校验与五字段白名单。
		if result.RetryAfter < 0 {
			return core.Message{}, fmt.Errorf("%w：限流等待时长不能为负数", errInvalidToolResult)
		}
		result.Code = "UNAVAILABLE"
		result.Retryable = false
	}
	switch result.Code {
	case "OK":
		if len(result.Evidence) == 0 {
			// list_tree 的成功摘要不包含目录名，缺少证据就无法核实路径。
			return core.Message{}, fmt.Errorf("%w：成功结果缺少目录证据", errInvalidToolResult)
		}
	case "EMPTY", "BAD_ARGS", "TIMEOUT", "UNAVAILABLE":
		if len(result.Evidence) != 0 {
			// 空集或失败不能夹带上一次成功查询的证据。
			return core.Message{}, fmt.Errorf("%w：空集或失败结果携带证据", errInvalidToolResult)
		}
		if result.Code == "BAD_ARGS" && strings.TrimSpace(result.Summary) == "" {
			// 模型需要字段提示才能修正参数，不能只发一个失败码。
			return core.Message{}, fmt.Errorf("%w：缺少参数修正提示", errInvalidToolResult)
		}
	default:
		// FORBIDDEN 应在外层终止。零值和未知状态也不能作为下一轮的输入。
		return core.Message{}, fmt.Errorf("%w：状态不可回填", errInvalidToolResult)
	}

	content := toolMessageContent{
		Code: result.Code, Summary: result.Summary, Retryable: result.Retryable, Truncated: result.Truncated,
		Evidence: make([]treeMessageEvidence, len(result.Evidence)),
	}
	for i, e := range result.Evidence {
		if e.Kind != "tree" || strings.TrimSpace(e.ID) == "" {
			// 调用编号指向请求，证据编号指向依据。缺号时不能用 callID 代替或跳过该项。
			return core.Message{}, fmt.Errorf("%w：evidence[%d] 需要已编号的目录证据", errInvalidToolResult, i)
		}
		if e.Repo == "" || e.SHA == "" || e.Path == "" || e.Text == "" {
			// 这里只检查定位信息和可见子项是否齐全。实际授权由 list_tree 在读取前核对。
			return core.Message{}, fmt.Errorf("%w：evidence[%d] 目录证据不完整", errInvalidToolResult, i)
		}
		content.Evidence[i] = treeMessageEvidence{
			ID: e.ID, Kind: e.Kind, Repo: e.Repo, SHA: e.SHA, Path: e.Path, Text: e.Text,
		}
	}

	// 这里只编码一次结果对象。下一轮的外层消息由模型适配器交给 SDK 编码。
	body, err := json.Marshal(content)
	if err != nil {
		// 非法 UTF-8 等编码错误可能包含原始内容，拒绝整条消息并只报告失败阶段。
		return core.Message{}, fmt.Errorf("%w：正文编码失败", errInvalidToolResult)
	}
	return core.Message{Role: core.RoleTool, ToolCallID: callID, Content: string(body)}, nil
}
