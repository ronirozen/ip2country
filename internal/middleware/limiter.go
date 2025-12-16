package middleware

import (
	"encoding/json"
	"net"
	"net/http"
	"strings"

	"ip2country/pkg/rate"
)

type LimiterMiddleware struct {
	manager *rate.Manager
}

func NewLimiterMiddleware(rps int) *LimiterMiddleware {
	return &LimiterMiddleware{
		manager: rate.NewManager(rps),
	}
}

func (lm *LimiterMiddleware) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// Extract the IP to use as the rate-limiting key.
		// NOTE: Since this service is public and unauthenticated, we must rely on IP.
		// In a fully authenticated system, we would prefer using a distinct UserID or API Key
		// to avoid limiting multiple users sharing the same NAT/Public IP.
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			// Fallback if RemoteAddr is not in the expected format (e.g. mock tests without port)
			ip = strings.Split(r.RemoteAddr, ":")[0]
		}

		if !lm.manager.Allow(ip) {
			w.WriteHeader(http.StatusTooManyRequests)
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"error": "Rate limit exceeded"})
			return
		}

		next.ServeHTTP(w, r)
	})
}
