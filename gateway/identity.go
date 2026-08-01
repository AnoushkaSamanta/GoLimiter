package gateway

import (
	"fmt"
	"net"
	"net/http"
	"strings"

	"github.com/AnoushkaSamanta/distributed-rate-limiter/config"
)

// MaxIdentityLength caps the length of the extracted client identifier.
const MaxIdentityLength = 256

// ExtractIdentity determines the unique string to use as the rate limit key
// based on the incoming request and the route configuration.
func ExtractIdentity(r *http.Request, route config.RouteConfig) (string, error) {
	var identity string

	switch route.IdentitySource {
	case "ip":
		// Handle potential proxies/load balancers by checking X-Forwarded-For first
		forwarded := r.Header.Get("X-Forwarded-For")
		if forwarded != "" {
			parts := strings.Split(forwarded, ",")
			identity = strings.TrimSpace(parts[0])
		} else {
			ip, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				return "", fmt.Errorf("failed to parse RemoteAddr: %w", err)
			}
			identity = ip
		}

	case "header":
		if route.IdentityHeader == "" {
			return "", fmt.Errorf("identity_header cannot be empty in config when source is 'header'")
		}
		
		identity = r.Header.Get(route.IdentityHeader)
		if identity == "" {
			return "", fmt.Errorf("missing required identity header: %s", route.IdentityHeader)
		}

	default:
		// Default to IP if the config is unknown or missing
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			return "", fmt.Errorf("failed to parse RemoteAddr: %w", err)
		}
		identity = ip
	}

	// SECURITY HARDENING: Cap the identity string length.
	if len(identity) > MaxIdentityLength {
		return "", fmt.Errorf("identity string exceeds maximum allowed length of %d bytes", MaxIdentityLength)
	}

	return identity, nil
}
