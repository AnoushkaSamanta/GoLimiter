package limiter

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/AnoushkaSamanta/distributed-rate-limiter/config"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupTestRedis spins up an in-memory Redis instance for our tests.
func setupTestRedis(t *testing.T) (*miniredis.Miniredis, *redis.Client) {
	mr, err := miniredis.Run()
	require.NoError(t, err)

	client := redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	})
	
	mr.FastForward(100 * time.Second)
	
	return mr, client
}

func TestTokenBucket_BasicLimit(t *testing.T) {
	mr, client := setupTestRedis(t)
	defer mr.Close()
	defer client.Close()

	tb := NewTokenBucketLimiter(client)
	ctx := context.Background()

	route := config.RouteConfig{
		Path: "/api/test",
		RateLimit: config.RateLimitConfig{
			Capacity: 5,
			Rate:     1, // 1 token per second
		},
	}

	// 1. Consume all 5 tokens
	for i := 0; i < 5; i++ {
		res, err := tb.Allow(ctx, "user1", route)
		require.NoError(t, err)
		assert.True(t, res.Allowed, "Request %d should be allowed", i)
		assert.Equal(t, int64(4-i), res.Remaining)
	}

	// 2. 6th request should be blocked immediately
	res, err := tb.Allow(ctx, "user1", route)
	require.NoError(t, err)
	assert.False(t, res.Allowed, "6th request should be blocked")
	assert.Equal(t, int64(0), res.Remaining)

	// 3. Sleep for 2 seconds to allow tokens to regenerate
	time.Sleep(2 * time.Second)

	// 4. We should now have 2 new tokens to use
	res, err = tb.Allow(ctx, "user1", route)
	require.NoError(t, err)
	assert.True(t, res.Allowed, "Should be allowed after waiting for refill")
	assert.True(t, res.Remaining >= int64(1), "Should have at least 1 remaining token")
}

func TestTokenBucket_RaceCondition(t *testing.T) {
	mr, client := setupTestRedis(t)
	defer mr.Close()
	defer client.Close()

	tb := NewTokenBucketLimiter(client)
	ctx := context.Background()
	
	capacity := int64(20)
	route := config.RouteConfig{
		Path: "/api/race",
		RateLimit: config.RateLimitConfig{
			Capacity: capacity,
			Rate:     0.001, 
		},
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	allowedCount := 0

	// Launch 100 concurrent goroutines requesting tokens
	workers := 100
	wg.Add(workers)

	startCh := make(chan struct{})

	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			<-startCh // Wait for the green light
			
			res, err := tb.Allow(ctx, "race_user", route)
			if err == nil && res.Allowed {
				mu.Lock()
				allowedCount++
				mu.Unlock()
			}
		}()
	}

	// Unleash all 100 goroutines simultaneously
	close(startCh)
	wg.Wait()
	assert.Equal(t, int(capacity), allowedCount, "Race condition detected! Allowed more requests than capacity.")
}
