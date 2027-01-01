package github

import (
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// rateLimitDelay
// 输入：GitHub 429 或 403 的响应头以及接收时刻。
// 输出：最短等待时长和是否有明确的限流信号。429 本身已能确认限流，403 还需检查信号。
// 逻辑简述：先读取通用等待提示。仅当额度耗尽时，额外核对 GitHub 的重置时刻，取较晚的期限。
// case：Retry-After 为 2 秒，剩余额度为 0，10 秒后重置，本次至少等 10 秒。
func rateLimitDelay(header http.Header, now time.Time) (time.Duration, bool) {
	delay, valid := parseRetryAfter(header.Get("Retry-After"), now)
	if header.Get("X-RateLimit-Remaining") != "0" {
		// 正常请求也能带有重置时刻，单凭这个头不能把权限拒绝判成限流。
		return delay, valid
	}
	reset, err := strconv.ParseInt(header.Get("X-RateLimit-Reset"), 10, 64)
	if err == nil && reset > now.Unix() {
		// 先限制极远的时间戳，避免构造超出 time.Time 表示范围的时间。
		if reset > now.Add(math.MaxInt64).Unix() {
			return time.Duration(math.MaxInt64), true
		}
		delay = max(delay, time.Unix(reset, 0).Sub(now))
	}
	return delay, true
}

// parseRetryAfter
// 输入：Retry-After 响应头和收到响应的时间。
// 输出：非负等待时长和格式是否合法。合法的零秒与无效提示要分开判断。
// 逻辑简述：只接受十进制非负整数秒或 HTTP 日期，限流类别与是否重试由调用方分别决定。
// case：当前为 12:00:00 GMT，值为 "5" 或当天 12:00:05 GMT 的 HTTP 日期，均返回 5 秒和 true。
func parseRetryAfter(value string, now time.Time) (time.Duration, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, false
	}
	if strings.Trim(value, "0123456789") == "" {
		seconds, err := strconv.ParseUint(value, 10, 64)
		if err != nil || seconds > math.MaxInt64/uint64(time.Second) {
			// 超大整数仍是等待要求。饱和到最大时长，避免乘法溢出变成负数后提前访问。
			return time.Duration(math.MaxInt64), true
		}
		return time.Duration(seconds) * time.Second, true
	}
	at, err := http.ParseTime(value)
	if err != nil {
		return 0, false
	}
	// 过期日期没有额外等待要求，仍保留它是合法 HTTP 日期这一事实。
	return max(0, at.Sub(now)), true
}

// rateLimitWindow 仅在读取器内记录服务端明确要求等待到何时。不在数据源内部等待或重发请求。
type rateLimitWindow struct {
	mu    sync.Mutex // 只保护期限的读取和更新，网络访问和退避都在锁外。
	until time.Time  // 此时间前不再发起 GET。零值表示尚未收到等待要求。
}

// remaining
// 输入：无显式参数。
// 输出：还需等待的时间。零表示可尝试请求。
// 逻辑简述：读取当前期限并计算剩余时间，后续调用无需重新等待完整时长。
func (w *rateLimitWindow) remaining() time.Duration {
	w.mu.Lock()
	defer w.mu.Unlock()
	return max(0, time.Until(w.until))
}

// extend
// 输入：根据上游响应计算的最早可再次请求时间。
// 输出：无。
// 逻辑简述：多个在途请求可能先后返回限流，较短的提示不能提前解除已有的等待要求。
func (w *rateLimitWindow) extend(until time.Time) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if until.After(w.until) {
		w.until = until
	}
}
