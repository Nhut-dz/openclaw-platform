package apigateway

import (
	"net"
	"net/http"
	"sync"
	"time"
)

// bucket implements a token bucket for a single client.
type bucket struct {
	tokens     float64
	lastRefill time.Time
	mu         sync.Mutex
}

// RateLimiter implements a per-IP token bucket rate limiter.
type RateLimiter struct {
	rate    float64       // tokens added per second
	burst   int           // maximum tokens (bucket capacity)
	clients sync.Map      // map[string]*bucket
	cleanup time.Duration // how often to purge stale entries
}

// NewRateLimiter creates a RateLimiter that allows rate requests per second
// with a maximum burst size. Stale entries are cleaned up periodically.
func NewRateLimiter(rate float64, burst int) *RateLimiter {
	rl := &RateLimiter{
		rate:    rate,
		burst:   burst,
		cleanup: 5 * time.Minute,
	}
	go rl.cleanupLoop()
	return rl
}

// allow checks whether the client identified by key may proceed.
func (rl *RateLimiter) allow(key string) bool {
	val, _ := rl.clients.LoadOrStore(key, &bucket{
		tokens:     float64(rl.burst),
		lastRefill: time.Now(),
	})
	b := val.(*bucket)

	b.mu.Lock()
	defer b.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(b.lastRefill).Seconds()
	b.tokens += elapsed * rl.rate
	if b.tokens > float64(rl.burst) {
		b.tokens = float64(rl.burst)
	}
	b.lastRefill = now

	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// RateLimitMiddleware returns middleware that enforces the rate limit per
// client IP address. Requests that exceed the limit receive 429 Too Many
// Requests.
func (rl *RateLimiter) RateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := clientIP(r)
		if !rl.allow(ip) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			w.Write([]byte(`{"error":"rate limit exceeded"}`))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// clientIP extracts the client IP from the request, checking X-Forwarded-For
// and X-Real-IP headers before falling back to RemoteAddr.
func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		// Take the first IP in the chain.
		if i := len(xff); i > 0 {
			for j := 0; j < len(xff); j++ {
				if xff[j] == ',' {
					return xff[:j]
				}
			}
			return xff
		}
	}
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// cleanupLoop periodically removes stale entries from the clients map.
// An entry is considered stale if it has not been used for more than twice
// the cleanup interval.
func (rl *RateLimiter) cleanupLoop() {
	ticker := time.NewTicker(rl.cleanup)
	defer ticker.Stop()

	for range ticker.C {
		staleThreshold := time.Now().Add(-2 * rl.cleanup)
		rl.clients.Range(func(key, val any) bool {
			b := val.(*bucket)
			b.mu.Lock()
			lastUsed := b.lastRefill
			b.mu.Unlock()
			if lastUsed.Before(staleThreshold) {
				rl.clients.Delete(key)
			}
			return true
		})
	}
}
