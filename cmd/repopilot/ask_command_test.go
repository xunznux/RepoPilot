package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"xunznux.top/repopilot/internal/core"
)

// TestRunAskLocalErrors
// 输入：错误参数、仓库版本错配、损坏的清单或配置错误。
// 输出：退出 2，标准输出为空，诊断可定位错误且不披露输入原文。
// 逻辑简述：从命令分发入口验证装配前拒绝，任何一次模型或 GitHub 请求都会使测试失败。
func TestRunAskLocalErrors(t *testing.T) {
	args := []string{"ask", "--repo", "cloudwego/eino", "--ref", askCommit, "private-question"}
	for _, tc := range []struct {
		name string   // 本地失败场景。
		args []string // 包含子命令的模拟参数。
		lock string   // 临时目录的清单内容。
		key  string   // 模拟的模型凭据，空值表示缺失。
		hint string   // 脱敏错误中应出现的定位信息。
	}{
		{"缺少参数", []string{"ask"}, askTestLock, "", "用法"},
		{"非法参数", []string{"ask", "--private-flag"}, askTestLock, "private-key", "用法"},
		{"版本错配", []string{"ask", "--repo", "cloudwego/eino", "--ref", "private-ref", "问题"}, askTestLock, "private-key", "repos.lock"},
		{"清单损坏", args, `{"private":`, "private-key", "repos.lock"},
		{"缺少配置", args, askTestLock, "", "RP_CHAT_KEY"},
		{"凭据格式", args, askTestLock, "private key", "APIKey"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(writeAskLock(t, tc.lock))
			interceptAsk(t, 0, nil)
			t.Setenv("RP_CHAT_KEY", tc.key)
			var out, diag bytes.Buffer
			code := runCLI(t.Context(), tc.args, &out, &diag)
			if code != 2 || out.Len() != 0 || !strings.Contains(diag.String(), tc.hint) ||
				strings.Contains(diag.String(), "private") || strings.Contains(diag.String(), "run_id") {
				t.Fatalf("运行前应只提示本地错误，退出码为 %d", code)
			}
		})
	}
}

// TestRunAsk
// 输入：从 ask 子命令查询根目录，变更受控模型的最后一条回复或模拟任务中断。
// 输出：一份可解析的答复、同一运行编号的诊断和独立的退出码。
// 逻辑简述：完整和部分回答都要实际查证。比较同为 invalid_output 的引用失败与正文格式错误。
func TestRunAsk(t *testing.T) {
	const missing = `{"model":"test-chat","choices":[{"index":0,"finish_reason":"stop","message":{"role":"assistant",
		"content":"{\"claims\":[],\"unknowns\":[\"缺少证据\"]}"}}]}`
	args := []string{"ask", "--repo", "cloudwego/eino", "--ref", askCommit, askQuestion}
	for _, tc := range []struct {
		name   string // 从命令行进入的场景。
		root   bool   // 是否需要在两次模型生成之间实际执行目录工具。
		calls  int    // 未查根目录时预期的模型请求数。
		reply  string // 最终模型响应，未查根目录时每次返回同一份。
		status string // answered 完整、abstained 缺证、partial 部分有据、failed 失败。
		reason string // 运行时的公开停止原因。
		code   int    // 0 完成、3 依赖或格式错误、4 未完成、5 拒绝。
	}{
		{"根目录有据", true, 0, askAnswer, "answered", "complete", 0},
		{"部分有据", true, 0, strings.Replace(askAnswer, "[]", `[\"缺少源码\"]`, 1), "partial", "insufficient_evidence", 4},
		{"查证后误引", true, 0, strings.Replace(askAnswer, "E1", "E9", 1), "failed", "invalid_output", 5},
		{"正常缺证", false, 1, missing, "abstained", "insufficient_evidence", 0},
		{"猜中仍无依据", false, 1, askAnswer, "failed", "invalid_output", 5},
		{"修正后仍是纯文本", false, 2, doctorTextReply, "failed", "invalid_output", 3},
		{"目录越权", false, 1, doctorToolReply(strings.Replace(askCall, ".", "private", 1)), "failed", "forbidden", 5},
		{"取消", false, 0, "", "failed", "cancelled", 4},
		{"已过截止时间", false, 0, "", "failed", "timeout", 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(writeAskLock(t, askTestLock))
			if tc.root {
				interceptAskRoot(t, tc.reply)
			} else {
				interceptAsk(t, tc.calls, func(_ int, req *http.Request) string {
					if req.URL.Host != "chat.invalid" {
						t.Error("该场景不允许访问数据源")
					}
					return tc.reply
				})
			}
			ctx := t.Context()
			switch tc.reason {
			case "cancelled":
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			case "timeout":
				var cancel context.CancelFunc
				ctx, cancel = context.WithDeadline(ctx, time.Unix(0, 0))
				defer cancel()
			}
			var out, diag bytes.Buffer
			code := runCLI(ctx, args, &out, &diag)
			var got askAnswerJSON
			if err := json.Unmarshal(out.Bytes(), &got); err != nil || got.RunID == "" || got.Status != tc.status ||
				got.StopReason != tc.reason || code != tc.code || !strings.Contains(diag.String(), "run_id="+got.RunID) {
				t.Fatalf("答复、诊断或退出码不符，得到 %s/%s，退出 %d，解码错误 %v", got.Status, got.StopReason, code, err)
			}
			if strings.Contains(out.String()+diag.String(), "private") || strings.Contains(out.String()+diag.String(), "test-only") {
				t.Fatal("命令不能披露内部标记或凭据")
			}
			if (tc.status == "abstained" || tc.status == "partial") != (len(got.Unknowns) > 0) {
				t.Fatal("本组仅缺证与部分回答应有缺口")
			}
			if tc.reason == "invalid_output" && (code == 5) != strings.Contains(diag.String(), "引用核验失败") {
				t.Fatal("同为 invalid_output，诊断应能区分引用失败和格式错误")
			}
			if tc.root {
				if len(got.Evidence) != 1 || got.Evidence[0].ID != "E1" || got.Evidence[0].SHA != askCommit || got.Evidence[0].Path != "." {
					t.Fatal("查证后应保留实际的根目录定位，即使最终引用失败")
				}
			} else if len(got.Evidence) != 0 {
				t.Fatal("没有可用证据时不得生成定位")
			}
			if tc.status == "answered" || tc.status == "partial" {
				if len(got.Claims) != 1 || got.Claims[0].Text != "存在路径「compose/」" ||
					len(got.Claims[0].EvidenceIDs) != 1 || got.Claims[0].EvidenceIDs[0] != "E1" {
					t.Fatal("应交付本次 E1 支持的目录结论")
				}
			} else if len(got.Claims) != 0 {
				t.Fatal("缺证或失败时不得交付结论")
			}
		})
	}
}

// TestFinishAskUnknownFailures
// 输入：启动前的非参数错误和运行后无法识别的状态。
// 输出：均退出 3，只有已经启动的任务交付 JSON。
// 逻辑简述：验证异常兜底不会暴露装配原文，也不会把未知状态当成正常完成。
func TestFinishAskUnknownFailures(t *testing.T) {
	var out, diag bytes.Buffer
	if code := finishAsk(core.Answer{}, errors.New("private-setup"), &out, &diag); code != 3 ||
		out.Len() != 0 || diag.Len() == 0 || strings.Contains(diag.String(), "private") {
		t.Fatal("装配失败应只输出安全诊断")
	}
	diag.Reset()
	if code := finishAsk(core.Answer{RunID: "demo", Status: "unknown"}, nil, &out, &diag); code != 3 || !json.Valid(out.Bytes()) {
		t.Fatal("未知状态应交付已有答复并按失败退出")
	}
}

// brokenAskOutput 模拟已经交付一部分字节，随后写入失败的下游。
type brokenAskOutput struct {
	writes int // 实际尝试写入的次数，用于发现失败后从头重发。
}

// Write
// 输入：编码后的 JSON。
// 输出：已接收的字节数和合成的底层错误。
// 逻辑简述：保留非零写入进度，错误原文包含不应出现在诊断中的标记。
func (w *brokenAskOutput) Write(p []byte) (int, error) {
	w.writes++
	return len(p) / 2, errors.New("private-writer")
}

// TestFinishAsk
// 输入：任务结果与可分类的运行错误，分别组合正常写入和写到一半失败。
// 输出：普通写入故障退出 3，越权和引用拒绝保留退出 5，两种故障均有安全诊断。
// 逻辑简述：注入双故障，断言不重试、不覆盖原故障类别、不打印错误原文。
func TestFinishAsk(t *testing.T) {
	cause := errors.New("private-cause")
	for _, tc := range []struct {
		reason string // 运行时给出的停止原因。
		err    error  // 本地保留的错误，可包含被包装的引用错误。
		code   int    // 正常写入时的退出码。
		broken int    // 同时发生写入错误时的退出码。
	}{
		{"complete", nil, 0, 3},
		{"dependency_error", cause, 3, 3},
		{"budget_exhausted", cause, 4, 3},
		{"forbidden", cause, 5, 5},
		{"invalid_output", fmt.Errorf("private-cause: %w", core.ErrInvalidCitation), 5, 5},
	} {
		t.Run(tc.reason, func(t *testing.T) {
			answer := core.Answer{RunID: "demo", Status: "failed", StopReason: tc.reason}
			if tc.err == nil {
				answer.Status = "answered"
			}
			var out, diag bytes.Buffer
			if code := finishAsk(answer, tc.err, &out, &diag); code != tc.code || !json.Valid(out.Bytes()) {
				t.Fatalf("写入成功时应交付一份 JSON，退出码为 %d", code)
			}
			diag.Reset()
			broken := &brokenAskOutput{}
			code := finishAsk(answer, tc.err, broken, &diag)
			if code != tc.broken || broken.writes != 1 || !strings.Contains(diag.String(), "run_id=demo") ||
				!strings.Contains(diag.String(), "写入") || strings.Contains(diag.String(), "private") ||
				(tc.err != nil && !strings.Contains(diag.String(), tc.reason)) {
				t.Fatalf("应保留两类诊断且不重发，退出 %d，写入 %d 次", code, broken.writes)
			}
		})
	}
}
