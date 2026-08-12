package ratelimit

import (
	"context"
	"time"
)

type RateLimiter struct {
	tokens chan time.Time
	cancel context.CancelFunc
}

func startRateLimiter(ctx context.Context, rate time.Duration, tokens chan time.Time) {
	go func() {
		ticker := time.NewTicker(rate)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case t := <-ticker.C:
				select {
				case tokens <- t:
				default:
				}
			}
		}
	}()
}

func NewRateLimiter(rate time.Duration, burstLimit int) *RateLimiter {
	tokens := make(chan time.Time, burstLimit)

	for range burstLimit {
		tokens <- time.Now()
	}

	ctx, cancel := context.WithCancel(context.Background())
	startRateLimiter(ctx, rate, tokens)

	return &RateLimiter{tokens: tokens, cancel: cancel}
}

func (rl *RateLimiter) Stop() {
	rl.cancel()
}
