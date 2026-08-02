package limiter

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/AnoushkaSamanta/distributed-rate-limiter/config"
	"github.com/redis/go-redis/v9"
)

//go:embed lua/leaky_bucket.lua
var leakyBucketScript string

type LeakyBucketLimiter struct {
	client redis.UniversalClient
	script *redis.Script
}

// NewLeakyBucketLimiter creates a new instance of the LeakyBucketLimiter.
func NewLeakyBucketLimiter(client  redis.UniversalClient) *LeakyBucketLimiter {
	return &LeakyBucketLimiter{
		client: client,
		script: redis.NewScript(leakyBucketScript),
	}
}

// Allow executes the leaky bucket algorithm in Redis atomically.
func (lb *LeakyBucketLimiter) Allow(ctx context.Context, identity string, route config.RouteConfig) (*Result, error) {
	key := fmt.Sprintf("{ratelimit:%s}:%s", identity, route.Path)

	res, err := lb.script.Run(ctx, lb.client, []string{key},
		route.RateLimit.Capacity,
		route.RateLimit.Rate, // Used as the leak rate
		1,
	).Result()

	if err != nil {
		return nil, fmt.Errorf("leaky bucket script failed: %w", err)
	}

	results, ok := res.([]interface{})
	if !ok || len(results) != 3 {
		return nil, fmt.Errorf("unexpected script result format")
	}

	return &Result{
		Allowed:   results[0].(int64) == 1,
		Remaining: results[1].(int64),
		ResetTime: results[2].(int64),
	}, nil
}
