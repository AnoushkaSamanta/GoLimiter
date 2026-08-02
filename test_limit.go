package main

import (
	"context"
	"fmt"
	"github.com/AnoushkaSamanta/distributed-rate-limiter/config"
	"github.com/AnoushkaSamanta/distributed-rate-limiter/limiter"
)

func main() {
	cfg := config.RedisConfig{Address: "localhost:6380"}
	client, err := limiter.NewRedisClient(cfg)
	if err != nil { panic(err) }
	
	rl := limiter.NewTokenBucketLimiter(client)
	route := config.RouteConfig{Path: "/test", RateLimit: config.RateLimitConfig{Capacity: 1, Rate: 1}}
	
	for i := 0; i < 3; i++ {
		res, err := rl.Allow(context.Background(), "user-1", route)
		if err != nil { fmt.Println("err:", err) }
		fmt.Printf("req %d: allowed=%v\n", i, res.Allowed)
	}
}
