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

func TestLeakyBucket_BasicLimit(t *testing.T) {
	mr, client := setupTestRedis(t)
	defer mr.Close()
	defer client.Close()

	lb := NewLeakyBucketLimiter(client)
	ctx := context.Background()

	route := config.RouteConfig{
		Path: "/api/test",
		RateLimit: config.RateLimitConfig{
			Capacity: 5,
			Rate:     1, // leak 1 request per second
		},
	}

	for i := 0; i < 5; i++ {
		res, err := lb.Allow(ctx, "user1", route)
		require.NoError(t, err)
		assert.True(t, res.Allowed, "Request %d should be allowed", i)
	}

	res, err := lb.Allow(ctx, "user1", route)
	require.NoError(t, err)
	assert.False(t, res.Allowed, "6th request should be blocked")

	time.Sleep(2 * time.Second)

	res, err = lb.Allow(ctx, "user1", route)
	require.NoError(t, err)
	assert.True(t, res.Allowed, "Should be allowed after waiting")
}

func TestLeakyBucket_RaceCondition(t *testing.T) {
	mr, client := setupTestRedis(t)
	defer mr.Close()
	defer client.Close()

	lb := NewLeakyBucketLimiter(client)
	ctx := context.Background()

	capacity := int64(20)
	route := config.RouteConfig{
		Path: "/api/race",
		RateLimit: config.RateLimitConfig{
			Capacity: capacity,
			Rate:     0.001, // extremely slow leak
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

			res, err := lb.Allow(ctx, "race_user", route)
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
