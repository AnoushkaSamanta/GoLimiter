package limiter

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/AnoushkaSamanta/distributed-rate-limiter/config"
	"github.com/AnoushkaSamanta/distributed-rate-limiter/metrics"
	"github.com/redis/go-redis/v9"
)

// NewRedisClient initializes a Universal Redis client (Single Node or Cluster).
func NewRedisClient(cfg config.RedisConfig) (redis.UniversalClient, error) {
	addrs := strings.Split(cfg.Address, ",")

	client := redis.NewUniversalClient(&redis.UniversalOptions{
		Addrs:        addrs,
		PoolSize:     500,
		MinIdleConns: 100,
	})

	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis at %v: %w", addrs, err)
	}

	// Periodically export pool stats to Prometheus
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			stats := client.PoolStats()
			if stats != nil {
				metrics.RedisPoolIdle.Set(float64(stats.IdleConns))
				metrics.RedisPoolActive.Set(float64(stats.TotalConns - stats.IdleConns))
			}
		}
	}()

	return client, nil
}
