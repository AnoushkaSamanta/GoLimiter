package gateway

import (
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/AnoushkaSamanta/distributed-rate-limiter/config"
	"github.com/AnoushkaSamanta/distributed-rate-limiter/limiter"
	"github.com/AnoushkaSamanta/distributed-rate-limiter/metrics"
)

// statusRecorder is a custom wrapper to capture the HTTP status code
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// RateLimitMiddleware wraps the reverse proxy with identity extraction and rate limiting.
func RateLimitMiddleware(rl limiter.RateLimiter, next http.Handler, route config.RouteConfig) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		
		// Wrap response writer to capture status code
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		
		// Automatically record metrics when the request finishes
		defer func() {
			duration := time.Since(start).Seconds()
			metrics.HttpRequestDuration.WithLabelValues(route.Path).Observe(duration)
			metrics.HttpRequestsTotal.WithLabelValues(route.Path, strconv.Itoa(recorder.status)).Inc()
		}()

		identity, err := ExtractIdentity(r, route)
		if err != nil {
			log.Printf("[Middleware Error] %v", err)
			recorder.Header().Set("Content-Type", "application/json")
			recorder.WriteHeader(http.StatusBadRequest) 
			recorder.Write([]byte(`{"error": "bad request", "message": "invalid or missing client identity"}`))
			return
		}

		if route.RateLimit.Enabled && rl != nil {
			result, err := rl.Allow(r.Context(), identity, route)
			if err != nil {
				log.Printf("[RateLimiter Error] %v", err)
				recorder.Header().Set("Content-Type", "application/json")
				recorder.WriteHeader(http.StatusInternalServerError)
				recorder.Write([]byte(`{"error": "internal_error", "message": "failed to check rate limit"}`))
				return
			}

			recorder.Header().Set("X-RateLimit-Remaining", strconv.FormatInt(result.Remaining, 10))
			recorder.Header().Set("X-RateLimit-Reset", strconv.FormatInt(result.ResetTime, 10))

			if !result.Allowed {
				// Record that we blocked a request
				metrics.RateLimitBlockedTotal.WithLabelValues(route.Path, route.RateLimit.Algorithm).Inc()
				
				resetSecs := result.ResetTime - time.Now().Unix()
				if resetSecs < 0 { resetSecs = 0 }
				
				recorder.Header().Set("Retry-After", strconv.FormatInt(resetSecs, 10))
				recorder.Header().Set("Content-Type", "application/json")
				recorder.WriteHeader(http.StatusTooManyRequests)
				recorder.Write([]byte(`{"error": "too_many_requests", "message": "rate limit exceeded"}`))
				return
			}
		}
		
		next.ServeHTTP(recorder, r)
	})
}
