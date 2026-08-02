package gateway

import (
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/AnoushkaSamanta/distributed-rate-limiter/config"
	"github.com/AnoushkaSamanta/distributed-rate-limiter/limiter"
)

// RateLimitMiddleware wraps the reverse proxy with identity extraction and rate limiting.
func RateLimitMiddleware(rl limiter.RateLimiter, next http.Handler, route config.RouteConfig) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		
		// 1. Extract and validate the identity using our secure function
		identity, err := ExtractIdentity(r, route)
		if err != nil {
			log.Printf("[Middleware Error] %v", err)
			
			// If identity is missing or too long, drop the request immediately.
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest) // 400 Bad Request
			w.Write([]byte(`{"error": "bad request", "message": "invalid or missing client identity"}`))
			return
		}

		// 2. Execute rate limiting if enabled for this route
		if route.RateLimit.Enabled && rl != nil {
			result, err := rl.Allow(r.Context(), identity, route)
			if err != nil {
				log.Printf("[RateLimiter Error] %v", err)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				w.Write([]byte(`{"error": "internal_error", "message": "failed to check rate limit"}`))
				return
			}

			// 3. Set standard rate limit observability headers
			w.Header().Set("X-RateLimit-Remaining", strconv.FormatInt(result.Remaining, 10))
			w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(result.ResetTime, 10))

			// 4. Block if limit exceeded
			if !result.Allowed {
				log.Printf("[RateLimit Exceeded] Route: %s, Identity: %s", route.Path, identity)
				
				// Calculate Retry-After header (seconds until reset)
				resetSecs := result.ResetTime - time.Now().Unix()
				if resetSecs < 0 {
					resetSecs = 0
				}
				w.Header().Set("Retry-After", strconv.FormatInt(resetSecs, 10))
				
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusTooManyRequests) // 429 Too Many Requests
				w.Write([]byte(`{"error": "too_many_requests", "message": "rate limit exceeded"}`))
				return
			}
		}
		
		log.Printf("[Request Allowed] Route: %s, Identity: %s", route.Path, identity)

		// 5. Forward to the actual reverse proxy
		next.ServeHTTP(w, r)
	})
}
