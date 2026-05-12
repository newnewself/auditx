package model

import (
	"context"
	"testing"
	"time"
)

func TestRateLimiterWait_GotToken(t *testing.T) {
	// 每秒 100 个令牌 → 10ms 一个，很快就能拿到
	limiter := NewRateLimiter(100)
	ctx := context.Background()

	start := time.Now()
	err := limiter.Wait(ctx)
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("Wait 应该拿到令牌，但返回了错误: %v", err)
	}
	if elapsed > 50*time.Millisecond {
		t.Fatalf("拿到令牌太慢: %v，预期 < 50ms", elapsed)
	}
}

func TestRateLimiterWait_Timeout(t *testing.T) {
	limiter := NewRateLimiter(1) // 每秒 1 个
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	// 先吃掉第一个令牌
	_ = limiter.Wait(context.Background())

	// 第二个令牌要等 1 秒，但 ctx 10ms 就超时了
	err := limiter.Wait(ctx)

	if err == nil {
		t.Fatal("预期超时错误，但拿到了令牌")
	}
}

func TestRateLimiterWait_RateControl(t *testing.T) {
	rate := 20 // 每秒 20 个令牌 → 50ms 一个
	limiter := NewRateLimiter(rate)
	ctx := context.Background()

	// 连续取 3 个令牌，总时间应 > 100ms（3 × 50ms = 150ms，给点误差）
	start := time.Now()
	for i := 0; i < 3; i++ {
		if err := limiter.Wait(ctx); err != nil {
			t.Fatalf("第 %d 次 Wait 失败: %v", i, err)
		}
	}
	elapsed := time.Since(start)

	if elapsed < 100*time.Millisecond {
		t.Fatalf("限流失效！3 个令牌只用了 %v，预期 > 100ms", elapsed)
	}
}
