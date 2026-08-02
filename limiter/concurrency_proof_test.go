package limiter

import (
	"context"
	"sync"
	"testing"

	"github.com/AnoushkaSamanta/distributed-rate-limiter/config"
	"github.com/stretchr/testify/assert"
)

func TestConcurrency_DoubleCountingProof(t *testing.T) {
	// reuse setupTestRedis which spins up miniredis
	mr, client := setupTestRedis(t)
	defer mr.Close()
	defer client.Close()

	tb := NewTokenBucketLimiter(client)
	ctx := context.Background()

	capacity := int64(100)
	workers := 500

	route := config.RouteConfig{
		Path: "/api/proof",
		RateLimit: config.RateLimitConfig{
			Capacity: capacity,
			Rate:     0.001, // extremely slow refill to avoid boundary ticks
		},
	}

	for iteration := 1; iteration <= 10; iteration++ {
		t.Logf("Running concurrency proof iteration %d/10", iteration)

		// Reset Redis state between iterations
		mr.FlushAll()

		var wg sync.WaitGroup
		var mu sync.Mutex
		var allowedCount, deniedCount int

		wg.Add(workers)
		startCh := make(chan struct{})

		for i := 0; i < workers; i++ {
			go func() {
				defer wg.Done()
				<-startCh // wait for green light

				res, err := tb.Allow(ctx, "proof_user", route)
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
					return
				}

				mu.Lock()
				if res.Allowed {
					allowedCount++
				} else {
					deniedCount++
				}
				mu.Unlock()
			}()
		}

		// Unleash all 500 requests at the exact same millisecond
		close(startCh)
		wg.Wait()

		// Prove exactly 100 were allowed and 400 were denied.
		// If 101 were allowed, we have a double-counting race condition.
		assert.Equal(t, int(capacity), allowedCount, "Iteration %d: Expected exactly %d allowed requests", iteration, capacity)
		assert.Equal(t, workers-int(capacity), deniedCount, "Iteration %d: Expected exactly %d denied requests", iteration, workers-int(capacity))
	}
}
