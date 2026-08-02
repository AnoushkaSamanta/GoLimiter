package main

import (
	"fmt"
	"log"
	"net/http"
	"github.com/AnoushkaSamanta/distributed-rate-limiter/config"
	"github.com/AnoushkaSamanta/distributed-rate-limiter/gateway"
	"github.com/AnoushkaSamanta/distributed-rate-limiter/limiter"
	"github.com/AnoushkaSamanta/distributed-rate-limiter/resiliency"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	// 1. Load the configuration
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 2. Initialize Redis Client
	redisClient, err := limiter.NewRedisClient(cfg.Redis)
	if err != nil {
		log.Fatalf("Failed to initialize Redis: %v", err)
	}
	defer redisClient.Close()

	cbRegistry := resiliency.NewRegistry()

	// 3. Initialize the standard library HTTP router
	mux := http.NewServeMux()
	mux.Handle("/metrics", basicAuthMiddleware(promhttp.Handler(), "admin", "secret123"))

	// 4. Setup routes dynamically from the YAML file
	for _, route := range cfg.Routes {
		// Create the reverse proxy for this specific backend
		proxy, err := gateway.NewReverseProxy(route.BackendURL)
		if err != nil {
			log.Fatalf("Failed to create proxy for route %s: %v", route.Path, err)
		}

		// Select the correct rate limiter algorithm
		var rl limiter.RateLimiter
		if route.RateLimit.Enabled {
			switch route.RateLimit.Algorithm {
			case "token_bucket":
				rl = limiter.NewTokenBucketLimiter(redisClient)
			case "sliding_window":
				rl = limiter.NewSlidingWindowLimiter(redisClient)
			case "leaky_bucket":
				rl = limiter.NewLeakyBucketLimiter(redisClient)
			default:
				log.Fatalf("Unsupported rate limit algorithm '%s' for route %s", route.RateLimit.Algorithm, route.Path)
			}
		}
       
		rl = limiter.NewCircuitBreakerLimiter(rl, cbRegistry)
		// WRAP the proxy in security and rate limiting middleware
		handler := gateway.RateLimitMiddleware(rl, proxy, route)

		mux.Handle(route.Path, handler)
		
		log.Printf("Mapped route %s -> %s (Identity: %s, Limiter: %s)", route.Path, route.BackendURL, route.IdentitySource, route.RateLimit.Algorithm)
	}

	// 5. Start the server
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("Starting API Gateway on %s", addr)
	
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
func basicAuthMiddleware(next http.Handler, expectedUser, expectedPass string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != expectedUser || pass != expectedPass {
			w.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}