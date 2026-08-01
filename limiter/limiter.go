package limiter

import (
	"context"
	"github.com/AnoushkaSamanta/distributed-rate-limiter/config"
)

// Result contains the outcome of a rate limit check.
type Result struct {
	Allowed   bool
	Remaining int64
	ResetTime int64 
}

// RateLimiter defines the behavior that all our algorithms must implement.
type RateLimiter interface {
	// Allow checks if a request is permitted for the given identity and route.
	Allow(ctx context.Context, identity string, route config.RouteConfig) (*Result, error)
}