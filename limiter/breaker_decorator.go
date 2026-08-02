package limiter

import (
	"context"
	"github.com/AnoushkaSamanta/distributed-rate-limiter/config"
	"github.com/AnoushkaSamanta/distributed-rate-limiter/resiliency"
)

type CircuitBreakerLimiter struct {
	delegate RateLimiter
	registry *resiliency.Registry
}

func NewCircuitBreakerLimiter(delegate RateLimiter, registry *resiliency.Registry) *CircuitBreakerLimiter {
	return &CircuitBreakerLimiter{
		delegate: delegate,
		registry: registry,
	}
}

func (c *CircuitBreakerLimiter) Allow(ctx context.Context, identity string, route config.RouteConfig) (*Result, error) {
	// Key by the Redis node/shard. We use a static key for now, 
	// but for demonstration of "per keyspace" isolation, we will key it by the route path.
	breakerKey := "redis-shard-" + route.Path
	breaker := c.registry.Get(breakerKey)

	var res *Result
	err := breaker.Execute(func() error {
		var innerErr error
		res, innerErr = c.delegate.Allow(ctx, identity, route)
		return innerErr
	})

	if err != nil {
		// If the circuit tripped or Redis threw an error, check the FailOpen policy
		if route.RateLimit.FailOpen {
			return &Result{
				Allowed:   true, // Gracefully degrade by letting the traffic through
				Remaining: 1,
				ResetTime: 0,
			}, nil
		}
		// Fail closed (deny traffic and return the error)
		return nil, err
	}

	return res, nil
}
