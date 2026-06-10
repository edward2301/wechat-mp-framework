package consumer

import (
	"sync"
	"testing"
	"time"
)

func TestRateLimiterAllow(t *testing.T) {
	// 限速 2/s，突发 5
	rl := NewRateLimiter(2, 5)

	// 突发容量内应该全部通过
	for i := 0; i < 5; i++ {
		if !rl.Allow() {
			t.Errorf("step %d: expected Allow()=true (within burst)", i+1)
		}
	}

	// 第 6 次应该被限流
	if rl.Allow() {
		t.Error("6th Allow() should be false (exceeded burst)")
	}
}

func TestRateLimiterRefill(t *testing.T) {
	rl := NewRateLimiter(10, 2) // 高速率便于测试

	// 先用完令牌
	rl.Allow()
	rl.Allow()
	if rl.Allow() {
		t.Fatal("should be exhausted")
	}

	// 等待令牌恢复
	time.Sleep(150 * time.Millisecond)
	if !rl.Allow() {
		t.Error("expected Allow()=true after refill")
	}
}

func TestRateLimiterWaitSuccess(t *testing.T) {
	rl := NewRateLimiter(20, 2) // 高恢复速率

	// 消耗完
	rl.Allow()
	rl.Allow()

	// Wait 应该很快成功
	if !rl.Wait(time.Second) {
		t.Error("Wait should succeed within timeout")
	}
}

func TestRateLimiterWaitTimeout(t *testing.T) {
	rl := NewRateLimiter(0.5, 1) // 极低速率

	// 消耗完
	rl.Allow()

	// 令牌恢复需要 2 秒（0.5/s → 1 token）
	if rl.Wait(50 * time.Millisecond) {
		t.Error("Wait should timeout with very low rate")
	}
}

func TestRateLimiterConcurrent(t *testing.T) {
	rl := NewRateLimiter(100, 50)
	var wg sync.WaitGroup
	allowCount := make(chan int, 100)

	// 100 个 goroutine 并发抢令牌
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if rl.Allow() {
				allowCount <- 1
			}
		}()
	}
	wg.Wait()
	close(allowCount)

	count := 0
	for range allowCount {
		count++
	}

	// 应该不超过 50（burst 容量）
	if count > 50 {
		t.Errorf("expected ≤50 allows, got %d", count)
	}
	if count < 1 {
		t.Error("expected at least 1 allow")
	}
}

func TestRateLimiterSmallBurst(t *testing.T) {
	rl := NewRateLimiter(1, 1)
	if !rl.Allow() {
		t.Error("first Allow should succeed")
	}
	if rl.Allow() {
		t.Error("second Allow should fail (burst=1)")
	}
}

func TestRateLimiterZeroRate(t *testing.T) {
	rl := NewRateLimiter(0, 1)
	// 零速率时仅 burst 可用
	if !rl.Allow() {
		t.Error("first Allow should succeed (burst)")
	}
	// 一秒后仍然不会恢复
	time.Sleep(100 * time.Millisecond)
	if rl.Allow() {
		t.Error("second Allow should fail (zero rate, no refill)")
	}
}

func TestGetTemplateRateLimiter(t *testing.T) {
	rl := getTemplateRateLimiter()
	if rl == nil {
		t.Fatal("getTemplateRateLimiter should not be nil")
	}
	// 验证默认限流器可用
	if !rl.Allow() {
		t.Error("first Allow should succeed (within burst=5)")
	}
}
