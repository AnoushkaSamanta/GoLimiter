package limiter

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/AnoushkaSamanta/distributed-rate-limiter/config"
	"github.com/redis/go-redis/v9"
)

//go:embed lua/sliding_window.lua
var slidingWindowScript string

type SlidingWindowLimiter struct {
	client redis.UniversalClient
	script *redis.Script
}

// NewSlidingWindowLimiter creates a new instance of the SlidingWindowLimiter.
func NewSlidingWindowLimiter(client redis.UniversalClient) *SlidingWindowLimiter {
	return &SlidingWindowLimiter{
		client: client,
		script: redis.NewScript(slidingWindowScript), // Pre-loads for EVALSHA
	}
}

// Allow executes the sliding window algorithm in Redis atomically.
func (sw *SlidingWindowLimiter) Allow(ctx context.Context, identity string, route config.RouteConfig) (*Result, error) {
	// Construct the cluster-safe key
	key := fmt.Sprintf("{ratelimit:%s}:%s", identity, route.Path)

	res, err := sw.script.Run(ctx, sw.client, []string{key},
		route.RateLimit.Capacity,
		route.RateLimit.WindowSeconds,
		1, // requested tokens
	).Result()

	if err != nil {
		return nil, fmt.Errorf("sliding window script failed: %w", err)
	}

	results, ok := res.([]interface{})
	if !ok || len(results) != 3 {
		return nil, fmt.Errorf("unexpected script result format: %v", res)
	}

	return &Result{
		Allowed:   results[0].(int64) == 1,
		Remaining: results[1].(int64),
		ResetTime: results[2].(int64),
	}, nil
}
