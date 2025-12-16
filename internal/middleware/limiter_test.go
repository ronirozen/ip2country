package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLimiterMiddleware_IPv6(t *testing.T) {
	// RPS = 1.
	// Request 1 consumes the only token for IP A.
	// Request 2 (IP B) should succeed if IPs are distinguished correctly.
	// If parsing is broken (e.g. splitting on ':' naively), Request 2 will be blocked
	// because both might resolve to something like "[".
	mw := NewLimiterMiddleware(1)

	handler := mw.Handle(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Request 1: IPv6 address 1
	req1 := httptest.NewRequest("GET", "/", nil)
	req1.RemoteAddr = "[::1]:12345"
	w1 := httptest.NewRecorder()
	handler.ServeHTTP(w1, req1)

	if w1.Code != http.StatusOK {
		t.Fatalf("First request failed: code %d", w1.Code)
	}

	// Request 2: IPv6 address 2 (Different IP)
	req2 := httptest.NewRequest("GET", "/", nil)
	req2.RemoteAddr = "[::2]:54321"
	w2 := httptest.NewRecorder()
	handler.ServeHTTP(w2, req2)

	if w2.Code != http.StatusOK {
		t.Errorf("Second request (different IPv6) failed: code %d. Possible IPv6 parsing bug colliding IPs.", w2.Code)
	}
}
