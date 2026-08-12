package app

import (
	"context"
	"sync"
	"time"
)

// RateLimiter 速率控制器，用于恒定 QPS 模式
// 采用 token bucket 算法实现
type RateLimiter struct {
	mu         sync.Mutex
	rate       float64   // 每秒允许的请求数
	burst      int       // 桶容量（突发量）
	tokens     float64   // 当前令牌数
	lastRefill time.Time // 上次补充令牌的时间
}

// NewRateLimiter 创建速率控制器
func NewRateLimiter(qps int) *RateLimiter {
	rate := float64(qps)
	burst := qps
	if burst < 1 {
		burst = 1
	}
	return &RateLimiter{
		rate:       rate,
		burst:      burst,
		tokens:     float64(burst),
		lastRefill: time.Now(),
	}
}

// Wait 等待获取一个令牌，返回是否成功
// 如果 ctx 被取消则返回 false
func (rl *RateLimiter) Wait(ctx context.Context) bool {
	for {
		rl.mu.Lock()
		rl.refill()
		if rl.tokens >= 1 {
			rl.tokens--
			rl.mu.Unlock()
			return true
		}
		// 计算距离下一个令牌的等待时间
		waitDuration := time.Duration(float64(time.Second) / rl.rate)
		rl.mu.Unlock()

		select {
		case <-ctx.Done():
			return false
		case <-time.After(waitDuration):
			// 重试
		}
	}
}

// refill 补充令牌（内部方法，调用前需持有锁）
func (rl *RateLimiter) refill() {
	now := time.Now()
	elapsed := now.Sub(rl.lastRefill).Seconds()
	rl.tokens += elapsed * rl.rate
	if rl.tokens > float64(rl.burst) {
		rl.tokens = float64(rl.burst)
	}
	rl.lastRefill = now
}
