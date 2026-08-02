package limiter

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/AnoushkaSamanta/distributed-rate-limiter/config"
	"github.com/redis/go-redis/v9"
)

//go:embed lua/token_bucket.lua
var tokenBucketScript string

type TokenBucketLimiter struct {
	client redis.UniversalClient
	script *redis.Script
}

// NewTokenBucketLimiter creates a new instance of the TokenBucketLimiter.
func NewTokenBucketLimiter(client redis.UniversalClient) *TokenBucketLimiter {
	script := redis.NewScript(tokenBucketScript)

	return &TokenBucketLimiter{
		client: client,
		script: script,
	}
}

// Allow executes the token bucket algorithm in Redis atomically.
func (tb *TokenBucketLimiter) Allow(ctx context.Context, identity string, route config.RouteConfig) (*Result, error) {
	// 1. Construct the cluster-safe key using Redis hash tags {}

	key := fmt.Sprintf("{ratelimit:%s}:%s", identity, route.Path)

	// 2. Execute the Lua script
	res, err := tb.script.Run(ctx, tb.client, []string{key},
		route.RateLimit.Capacity,
		route.RateLimit.Rate,
		1, // requested tokens (always 1 for standard HTTP requests)
	).Result()

	if err != nil {
		return nil, fmt.Errorf("redis script execution failed: %w", err)
	}

	// 3. Parse the results returned from the Lua script {allowed, remaining, reset_time}
	results, ok := res.([]interface{})
	if !ok || len(results) != 3 {
		return nil, fmt.Errorf("unexpected script result format: %v", res)
	}

	allowedInt, ok1 := results[0].(int64)
	remaining, ok2 := results[1].(int64)
	resetTime, ok3 := results[2].(int64)

	if !ok1 || !ok2 || !ok3 {
		return nil, fmt.Errorf("unexpected data types in script result")
	}

	return &Result{
		Allowed:   allowedInt == 1,
		Remaining: remaining,
		ResetTime: resetTime,
	}, nil
}
