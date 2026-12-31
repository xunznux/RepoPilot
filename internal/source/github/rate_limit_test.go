package github

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"xunznux.top/repopilot/internal/core"
	"xunznux.top/repopilot/internal/tools"
)

// TestTreeRateLimit
// 输入：模拟提交接口的限流、权限拒绝和普通服务错误，分别从读取器与真实目录工具发起查询。
// 输出：只有确认限流时才提供重试信息。两层都不自行等待或重试，错误与摘要不包含响应原文。
// 逻辑简述：分别创建读取器，避免已收到的等待要求影响另一次独立查询。
func TestTreeRateLimit(t *testing.T) {
	repos, err := loadTestLock(t, testLock)
	if err != nil {
		t.Fatal(err)
	}
	repo := core.Repo{Name: repos[0].Repo, SHA: repos[0].SHA, Allow: repos[0].Allow}
	scope := core.Scope{Repos: []core.Repo{repo}}
	for _, tc := range []struct {
		name      string // 要验证的 HTTP 分类场景。
		status    int    // 429 限流、403 拒绝或限流、401 未认证、503 不可用。
		after     string // Retry-After 原始值，空串代表无此响应头。
		remaining string // GitHub 剩余额度，0 可独立确认限流。
		want      error  // 读取器需要保留的错误类别。
		code      string // RATE_LIMITED 限流、FORBIDDEN 权限拒绝、UNAVAILABLE 普通不可用。
	}{
		{"限流有等待提示", 429, "5", "", errRateLimited, "RATE_LIMITED"},
		{"限流无等待提示", 429, "", "", errRateLimited, "RATE_LIMITED"},
		{"限流提示损坏", 429, "private", "", errRateLimited, "RATE_LIMITED"},
		{"拒绝但额度耗尽", 403, "", "0", errRateLimited, "RATE_LIMITED"},
		{"拒绝但有等待提示", 403, "5", "", errRateLimited, "RATE_LIMITED"},
		{"零秒也是合法提示", 403, "0", "", errRateLimited, "RATE_LIMITED"},
		{"损坏的提示不能解除拒绝", 403, "private", "", fs.ErrPermission, "FORBIDDEN"},
		{"未认证优先", 401, "5", "0", fs.ErrPermission, "FORBIDDEN"},
		{"其他不可用", 503, "5", "", errTreeRequest, "UNAVAILABLE"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requests atomic.Int32
			handler := func(w http.ResponseWriter, _ *http.Request) {
				requests.Add(1)
				if tc.after != "" {
					w.Header().Set("Retry-After", tc.after)
				}
				if tc.remaining != "" {
					w.Header().Set("X-RateLimit-Remaining", tc.remaining)
				}
				w.WriteHeader(tc.status)
				io.WriteString(w, "private")
			}
			reader := testTreeReader(t, repos, handler)
			_, err := reader.ReadDir(t.Context(), repo.Name, repo.SHA, ".")
			if !errors.Is(err, tc.want) || strings.Contains(err.Error(), "private") || requests.Load() != 1 {
				t.Fatalf("读取器分类或调用次数错误，期望 %v，调用 %d 次", tc.want, requests.Load())
			}
			tool := tools.NewListTree(scope.Repos, testTreeReader(t, repos, handler).ReadDir)
			got, err := tool.Execute(t.Context(), scope, []byte(`{"path":"."}`))
			var wantDelay time.Duration
			if tc.code == "RATE_LIMITED" && tc.after == "5" {
				wantDelay = 5 * time.Second
			}
			if err != nil || got.Code != tc.code || got.Retryable != (tc.code == "RATE_LIMITED") ||
				got.RetryAfter != wantDelay || len(got.Evidence) != 0 || strings.Contains(got.Summary, "private") || requests.Load() != 2 {
				t.Fatalf("实际 %s，重试标志 %t，预期 %s，调用 %d 次", got.Code, got.Retryable, tc.code, requests.Load())
			}
		})
	}
}

// TestParseRetryAfter
// 输入：固定的响应时间，整数秒、HTTP 日期、缺失、损坏及超大数值。
// 输出：等待时长和格式有效性。不能把超大正数转成负数或把非法值解释为合法的零。
// 逻辑简述：用固定时刻计算日期差，单独检查解析溢出与乘法溢出。
func TestParseRetryAfter(t *testing.T) {
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		value string        // 原始等待提示，不含业务数据。
		wait  time.Duration // 期望的非负等待时长。
		valid bool          // 是否能作为 403 的限流信号。
	}{
		{" 005 ", 5 * time.Second, true},
		{"0", 0, true},
		{"Wed, 30 Dec 2026 12:00:05 GMT", 5 * time.Second, true},
		{"Wed, 30 Dec 2026 11:59:59 GMT", 0, true},
		{"", 0, false},
		{"-1", 0, false},
		{"+5", 0, false},
		{"1.5", 0, false},
		{"9223372037", math.MaxInt64, true},
		{"18446744073709551616", math.MaxInt64, true},
	} {
		if wait, valid := parseRetryAfter(tc.value, now); wait != tc.wait || valid != tc.valid {
			t.Errorf("%q 解析为 %v/%t，期望 %v/%t", tc.value, wait, valid, tc.wait, tc.valid)
		}
	}
}

// TestRateLimitReset
// 输入：GitHub 额度、重置时刻和可选的 Retry-After 响应头。
// 输出：额度耗尽时采用较晚的有效等待要求。无耗尽信号时，重置时间不能单独证明限流。
// 逻辑简述：固定响应时间，区分绝对 Unix 秒与相对等待秒数。
func TestRateLimitReset(t *testing.T) {
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	future := strconv.FormatInt(now.Unix()+10, 10)
	for _, tc := range []struct {
		remaining string        // GitHub 当前剩余额度。
		reset     string        // GitHub 的 Unix 秒时间戳。
		after     string        // 相对等待秒数，空表示未提供。
		want      time.Duration // 最长的有效等待要求。
		limited   bool          // 是否足以将 403 识别为限流。
	}{
		{"0", future, "", 10 * time.Second, true},
		{"0", future, "2", 10 * time.Second, true},
		{"0", future, "15", 15 * time.Second, true},
		{"1", future, "", 0, false},
		{"1", future, "2", 2 * time.Second, true},
		{"0", "1", "", 0, true},
		{"0", "invalid", "2", 2 * time.Second, true},
		{"0", "9223372036854775807", "", math.MaxInt64, true},
	} {
		header := make(http.Header)
		header.Set("X-RateLimit-Remaining", tc.remaining)
		header.Set("X-RateLimit-Reset", tc.reset)
		header.Set("Retry-After", tc.after)
		if wait, limited := rateLimitDelay(header, now); wait != tc.want || limited != tc.limited {
			t.Errorf("剩余 %s，重置 %s，等待提示 %s，得到 %v/%t", tc.remaining, tc.reset, tc.after, wait, limited)
		}
	}
}

// TestRateLimitWindow
// 输入：多个在途请求同时报告不同等待时长，另有读取者查询剩余时间。
// 输出：较短的提示不能覆盖较长的期限，到期自动恢复。
// 逻辑简述：用标准库虚拟时钟验证最长等待时间和自然过期，配合竞态检测检查共享访问。
func TestRateLimitWindow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var window rateLimitWindow
		var wg sync.WaitGroup
		start := time.Now()
		for _, delay := range []time.Duration{2, 5, 3} {
			wg.Go(func() {
				window.extend(start.Add(delay * time.Second))
				if window.remaining() < delay*time.Second {
					t.Error("较长等待期限被覆盖")
				}
			})
		}
		wg.Wait()
		time.Sleep(2 * time.Second)
		if window.remaining() != 3*time.Second {
			t.Fatal("五秒期限已经过两秒，应只返回剩余三秒")
		}
		time.Sleep(3 * time.Second)
		if window.remaining() != 0 {
			t.Fatal("到期后应允许再次读取")
		}
	})
}

// TestTreeRateLimitPreservesCache
// 输入：首次查询根目录成功，随后子目录查询收到要求等待 30 秒的 429。
// 输出：等待期内重查子目录不会再次发 GET，仍能读取已缓存的根目录，权限检查仍然生效。
// 逻辑简述：用本地服务统计提交、根树和子树请求，核对等待期间每种读取的结果和上游调用次数。
func TestTreeRateLimitPreservesCache(t *testing.T) {
	repos, err := loadTestLock(t, testLock)
	if err != nil {
		t.Fatal(err)
	}
	repo := repos[0]
	var requests atomic.Int32
	reader := testTreeReader(t, repos, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		switch {
		case strings.HasSuffix(r.URL.Path, "/commits/"+repo.SHA):
			io.WriteString(w, commitJSON(repo.SHA))
		case strings.HasSuffix(r.URL.Path, "/git/trees/"+testRootSHA):
			fmt.Fprintf(w, `{"sha":%q,"tree":[{"path":"schema","mode":"040000","type":"tree","sha":%q}],"truncated":false}`, testRootSHA, testItemSHA)
		default:
			w.Header().Set("Retry-After", "30")
			w.WriteHeader(http.StatusTooManyRequests)
		}
	})
	for i := range 2 {
		_, err := reader.ReadDir(t.Context(), repo.Repo, repo.SHA, "schema")
		var limited *core.RateLimitError
		if !errors.Is(err, errRateLimited) || !errors.As(err, &limited) || limited.RetryAfter <= 0 ||
			limited.RetryAfter > 30*time.Second || requests.Load() != 3 {
			t.Fatalf("第 %d 次子目录读取应受限，总 GET 数为 3，实际 %d", i+1, requests.Load())
		}
	}
	root, err := reader.ReadDir(t.Context(), repo.Repo, repo.SHA, ".")
	if err != nil || len(root.Entries) != 1 || root.Entries[0].Name != "schema" || requests.Load() != 3 {
		t.Fatal("已缓存的根目录应当仍然可用")
	}
	if _, err := reader.ReadDir(t.Context(), repo.Repo, repo.SHA, "private"); !errors.Is(err, fs.ErrPermission) || requests.Load() != 3 {
		t.Fatal("等待期不能绕过权限检查")
	}
}
