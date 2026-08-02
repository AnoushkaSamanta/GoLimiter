package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// HttpRequestsTotal counts all incoming HTTP requests by route and status code.
	HttpRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gateway_http_requests_total",
		Help: "Total number of HTTP requests processed, partitioned by route and status code.",
	}, []string{"route", "status_code"})

	// HttpRequestDuration measures latency of processing requests.
	HttpRequestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "gateway_http_request_duration_seconds",
		Help:    "Latency of HTTP requests in seconds.",
		Buckets: prometheus.DefBuckets,
	}, []string{"route"})
	
	// RateLimitBlockedTotal counts how many requests were blocked by the rate limiter.
	RateLimitBlockedTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gateway_rate_limit_blocked_total",
		Help: "Total number of requests blocked by rate limiting.",
	}, []string{"route", "algorithm"})

	// RedisPoolActive tracks active connections to Redis.
	RedisPoolActive = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "gateway_redis_pool_active_connections",
		Help: "Number of active connections to the Redis cluster.",
	})

	// RedisPoolIdle tracks idle connections to Redis.
	RedisPoolIdle = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "gateway_redis_pool_idle_connections",
		Help: "Number of idle connections to the Redis cluster.",
	})
)
