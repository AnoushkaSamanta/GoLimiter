package limiter

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/AnoushkaSamanta/distributed-rate-limiter/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSlidingWindow_BasicLimit(t *testing.T) {
	mr, client := setupTestRedis(t)
	defer mr.Close()
	defer client.Close()

	sw := NewSlidingWindowLimiter(client)
	ctx := context.Background()

	route := config.RouteConfig{
		Path: "/api/test",
		RateLimit: config.RateLimitConfig{
			Capacity:      5,
			WindowSeconds: 2, // 5 requests per 2 seconds
		},
	}

	for i := 0; i < 5; i++ {
		res, err := sw.Allow(ctx, "user1", route)
		require.NoError(t, err)
		assert.True(t, res.Allowed, "Request %d should be allowed", i)
	}

	res, err := sw.Allow(ctx, "user1", route)
	require.NoError(t, err)
	assert.False(t, res.Allowed, "6th request should be blocked")

	// In a sliding window, exactly 1 window duration (2s) means the previous window
	// still carries 100% weight at the very start of the new window!
	// We sleep for 3 seconds to ensure enough of the previous window has slid out of view.
	time.Sleep(3 * time.Second)

	res, err = sw.Allow(ctx, "user1", route)
	require.NoError(t, err)
	assert.True(t, res.Allowed, "Should be allowed after waiting")
}

func TestSlidingWindow_RaceCondition(t *testing.T) {
	mr, client := setupTestRedis(t)
	defer mr.Close()
	defer client.Close()

	sw := NewSlidingWindowLimiter(client)
	ctx := context.Background()

	capacity := int64(20)
	route := config.RouteConfig{
		Path: "/api/race",
		RateLimit: config.RateLimitConfig{
			Capacity:      capacity,
			WindowSeconds: 60, // large window so boundary crossing is rare during the 200ms test
		},
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	allowedCount := 0

	workers := 100
	wg.Add(workers)

	startCh := make(chan struct{})

	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			<-startCh

			res, err := sw.Allow(ctx, "race_user", route)
			if err == nil && res.Allowed {
				mu.Lock()
				allowedCount++
				mu.Unlock()
			}
		}()
	}

	close(startCh)
	wg.Wait()

	assert.Equal(t, int(capacity), allowedCount, "Race condition detected!")
}
