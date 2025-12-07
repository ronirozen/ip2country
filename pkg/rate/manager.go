package rate

import (
	"sync"
	"time"
)

type clientBucket struct {
	tokens     float64
	lastUpdate time.Time
}

func (b *clientBucket) refill(rps, capacity float64) {
    now := time.Now()
    elapsed := now.Sub(b.lastUpdate).Seconds()
    
    b.tokens = min(b.tokens + elapsed * rps, capacity)
    b.lastUpdate = now
}

type Manager struct {
	// mu protects the clients map. 
    // Optimization Note: For extremely high concurrency, strict locking can be a bottleneck.
    // Ideally, we would use a Sharded Map (splitting the map into N buckets with separate locks)
    // to reduce lock contention by a factor of N.
	mu       sync.Mutex
	clients  map[string]*clientBucket
	rps      float64
	capacity float64
}

func NewManager(rps int) *Manager {
	m := &Manager{
		clients:  make(map[string]*clientBucket),
		rps:      float64(rps),
		capacity: float64(rps),
	}
	
	go m.cleanupLoop()
	return m
}

func (m *Manager) Allow(ip string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	bucket, exists := m.clients[ip]

	if !exists {
		bucket = &clientBucket{tokens: max(m.capacity - 1, 0), lastUpdate: time.Now()}
		m.clients[ip] = bucket

		return true
	}

	bucket.refill(m.rps, m.capacity)

    if bucket.tokens >= 1.0 {
        bucket.tokens--
        return true
    }
    return false
}

// Deletes IPs that have not visited in the last 5 minutes
func (m *Manager) cleanupLoop() {
	for {
		time.Sleep(1 * time.Minute)
		m.mu.Lock()
		for ip, bucket := range m.clients {
			if time.Since(bucket.lastUpdate) > 5 * time.Minute {
				delete(m.clients, ip)
			}
		}
		m.mu.Unlock()
	}
}