package limiter

import (
	"context"
	"fmt"

	"github.com/AnoushkaSamanta/distributed-rate-limiter/config"
	"github.com/redis/go-redis/v9"
)

// NewRedisClient initializes a connection to Redis using the provided config.
func NewRedisClient(cfg config.RedisConfig) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr: cfg.Address,
		PoolSize:     100, // Max number of concurrent socket connections
		MinIdleConns: 10,  // Keep at least 10 connections open and warm at all times
	})

	// Ping the server to ensure the connection is actually valid before starting the gateway
	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis at %s: %w", cfg.Address, err)
	}

	return client, nil
}
