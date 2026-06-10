package consumer

import (
	"sync"
	"time"
)

// ============================================================
// 简单令牌桶限流器
// 用于控制模板消息发送速率，避免触发微信 API 频率限制
// ============================================================

// RateLimiter 令牌桶限流器，线程安全
type RateLimiter struct {
	mu     sync.Mutex
	rate   float64 // 每秒生成令牌数
	burst  int     // 桶容量
	tokens float64
	last   time.Time
}

// NewRateLimiter 创建限流器
// rate: 每秒允许的请求数
// burst: 突发允许的最大请求数
func NewRateLimiter(rate float64, burst int) *RateLimiter {
	return &RateLimiter{
		rate:   rate,
		burst:  burst,
		tokens: float64(burst),
		last:   time.Now(),
	}
}

// Allow 检查是否允许一个请求通过
// 返回 true 表示允许，false 表示需要等待
func (rl *RateLimiter) Allow() bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(rl.last).Seconds()
	rl.tokens += elapsed * rl.rate
	if rl.tokens > float64(rl.burst) {
		rl.tokens = float64(rl.burst)
	}
	rl.last = now

	if rl.tokens >= 1.0 {
		rl.tokens -= 1.0
		return true
	}
	return false
}

// Wait 阻塞直到令牌可用（带超时）
// 返回 true 表示获取到令牌，false 表示超时
func (rl *RateLimiter) Wait(timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for {
		if rl.Allow() {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		// 根据当前速率计算等待时间（超过 100ms 则直接 sleep）
		rl.mu.Lock()
		sleepDuration := time.Duration((1-rl.tokens)/rl.rate*1000) * time.Millisecond
		rl.mu.Unlock()
		if sleepDuration < 10*time.Millisecond {
			sleepDuration = 10 * time.Millisecond
		}
		if sleepDuration > 500*time.Millisecond {
			sleepDuration = 500 * time.Millisecond
		}
		remaining := time.Until(deadline)
		if sleepDuration > remaining {
			sleepDuration = remaining
		}
		if sleepDuration <= 0 {
			return false
		}
		time.Sleep(sleepDuration)
	}
}

// defaultTemplateRateLimiter 模板消息发送限流器单例
// 微信服务号模板消息 API 限制：日调用上限 10 万次，建议不超过 100 次/分钟
var defaultTemplateRateLimiter *RateLimiter

func initTemplateRateLimiter() {
	defaultTemplateRateLimiter = NewRateLimiter(2, 5) // 每秒 2 个，突发 5 个
}

// getTemplateRateLimiter 获取模板消息发送限流器
func getTemplateRateLimiter() *RateLimiter {
	if defaultTemplateRateLimiter == nil {
		initTemplateRateLimiter()
	}
	return defaultTemplateRateLimiter
}
