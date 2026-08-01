package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/AnoushkaSamanta/distributed-rate-limiter/config"
	"github.com/AnoushkaSamanta/distributed-rate-limiter/gateway"
)

func main() {
	// 1. Load the configuration
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 2. Initialize the standard library HTTP router
	mux := http.NewServeMux()

	// 3. Setup routes dynamically from the YAML file
	for _, route := range cfg.Routes {
		// Create the reverse proxy for this specific backend
		proxy, err := gateway.NewReverseProxy(route.BackendURL)
		if err != nil {
			log.Fatalf("Failed to create proxy for route %s: %v", route.Path, err)
		}

		// WRAP the proxy in security middleware
		handler := gateway.RateLimitMiddleware(proxy, route)

		mux.Handle(route.Path, handler)
		
		log.Printf("Mapped route %s -> %s (Identity: %s)", route.Path, route.BackendURL, route.IdentitySource)
	}

	// 4. Start the server
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("Starting API Gateway on %s", addr)
	
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
