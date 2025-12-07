package rate

import (
	"testing"
	"time"
)

func TestManager_Allow(t *testing.T) {
	// Scenario 1: Verify basic blocking logic
	// We expect the first N requests to succeed, and the (N+1)th to fail.
	t.Run("Basic Blocking Strategy", func(t *testing.T) {
		rps := 5
		m := NewManager(rps)
		ip := "1.2.3.4"

		// Consume all available tokens
		for i := 0; i < 5; i++ {
			if !m.Allow(ip) {
				t.Errorf("Request %d should be allowed", i+1)
			}
		}

		// The next request must be blocked
		if m.Allow(ip) {
			t.Error("Request 6 should be blocked (rate limit exceeded)")
		}
	})

	// Scenario 2: Verify token refill mechanism
	// We exhaust tokens, wait for a specific duration, and ensure tokens are regenerated.
	t.Run("Token Refill Over Time", func(t *testing.T) {
		rps := 10
		m := NewManager(rps)
		ip := "5.5.5.5"

		// 1. Drain the bucket
		for i := 0; i < 10; i++ {
			m.Allow(ip)
		}

		// 2. Verify immediate block
		if m.Allow(ip) {
			t.Error("Should be blocked immediately after draining")
		}

		// 3. Wait for refill (10 RPS = 1 token every 100ms)
		// We wait slightly more (110ms) to guarantee a token is available.
		time.Sleep(110 * time.Millisecond)

		// 4. Verify access is restored
		if !m.Allow(ip) {
			t.Error("Should be allowed after refill time elapsed")
		}
	})

	// Scenario 3: Verify isolation between clients
	// Actions by one IP should not affect the limits of another IP.
	t.Run("Client Isolation", func(t *testing.T) {
		m := NewManager(1) // Limit: 1 request
		ipA := "10.0.0.1"
		ipB := "10.0.0.2"

		// Block IP A
		if !m.Allow(ipA) { t.Error("IP A should pass") }
		if m.Allow(ipA)  { t.Error("IP A should be blocked") }

		// IP B should still be fresh
		if !m.Allow(ipB) {
			t.Error("IP B should be allowed regardless of IP A's status")
		}
	})
}