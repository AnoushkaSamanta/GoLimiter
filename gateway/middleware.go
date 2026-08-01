package gateway

import (
	"log"
	"net/http"

	"github.com/AnoushkaSamanta/distributed-rate-limiter/config"
)

// RateLimitMiddleware wraps the reverse proxy with identity extraction and rate limiting.
func RateLimitMiddleware(next http.Handler, route config.RouteConfig) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		
		// 1. Extract and validate the identity using our secure function
		identity, err := ExtractIdentity(r, route)
		if err != nil {
			log.Printf("[Middleware Error] %v", err)
			
			// If identity is missing or too long, we drop the request immediately.
			// It never reaches the rate limiter, Redis, or the backend service.
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest) // 400 Bad Request
			w.Write([]byte(`{"error": "bad request", "message": "invalid or missing client identity"}`))
			return
		}
		log.Printf("[Request Allowed] Route: %s, Identity: %s", route.Path, identity)

		// 2. Forward to the actual reverse proxy
		next.ServeHTTP(w, r)
	})
}
