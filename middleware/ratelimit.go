
package middleware

import (
	"log"
	"net"
	"net/http"
	"sync"
	"time"
)

// TokenBucket represents a single client's rate limit state.
// Each IP address gets its own bucket.
type TokenBucket struct {
	tokens     float64   // Current number of tokens available
	maxTokens  float64   // Maximum tokens (burst size)
	refillRate float64   // Tokens added per second
	lastRefill time.Time // Last time we added tokens
}

// Allow checks if the client can make a request.
// It refills tokens based on elapsed time, then tries to consume one.
func (tb *TokenBucket) Allow() bool {
	now := time.Now()
	// Calculate how many tokens to add based on time elapsed
	elapsed := now.Sub(tb.lastRefill).Seconds()
	tb.tokens += elapsed * tb.refillRate
	tb.lastRefill = now

	// Cap tokens at the maximum (bucket can't overflow)
	if tb.tokens > tb.maxTokens {
		tb.tokens = tb.maxTokens
	}

	// Try to consume one token
	if tb.tokens >= 1 {
		tb.tokens--
		return true // Request allowed
	}

	return false // No tokens left, reject
}

// RateLimiter manages per-IP token buckets.
type RateLimiter struct {
	buckets map[string]*TokenBucket // Map of IP → their bucket
	mu      sync.Mutex             // Mutex to protect concurrent map access
	rate    float64                // Tokens added per second
	burst   int                    // Max tokens per bucket
}

// NewRateLimiter creates a new rate limiter.
func NewRateLimiter(requestsPerSecond float64, burst int) *RateLimiter {
	rl := &RateLimiter{
		buckets: make(map[string]*TokenBucket),
		rate:    requestsPerSecond,
		burst:   burst,
	}

	// Start a background goroutine to clean up stale buckets
	// (clients who haven't sent requests in a while)
	go rl.cleanup()

	return rl
}

// getClientIP extracts the real client IP from the request.
func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header first (if behind another proxy)
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return xff
	}
	// Fall back to the direct connection IP
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	return ip
}

// Limit is the middleware handler.
// It wraps the next handler and checks rate limits before passing through.
func (rl *RateLimiter) Limit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clientIP := getClientIP(r)

		rl.mu.Lock()
		// Get or create a bucket for this IP
		bucket, exists := rl.buckets[clientIP]
		if !exists {
			bucket = &TokenBucket{
				tokens:     float64(rl.burst), // Start with full bucket
				maxTokens:  float64(rl.burst),
				refillRate: rl.rate,
				lastRefill: time.Now(),
			}
			rl.buckets[clientIP] = bucket
		}

		allowed := bucket.Allow()
		rl.mu.Unlock()

		if !allowed {
			log.Printf("[RATE-LIMIT] 🚫 Blocked %s — too many requests", clientIP)
			http.Error(w, `{"error": "rate limit exceeded"}`, http.StatusTooManyRequests)
			return
		}

		// Request is allowed — pass it to the next handler (the proxy)
		next.ServeHTTP(w, r)
	})
}

// cleanup removes buckets for IPs that haven't been seen in 5 minutes.
// This prevents memory from growing forever.
func (rl *RateLimiter) cleanup() {
	for {
		time.Sleep(1 * time.Minute)
		rl.mu.Lock()
		for ip, bucket := range rl.buckets {
			if time.Since(bucket.lastRefill) > 5*time.Minute {
				delete(rl.buckets, ip)
				log.Printf("[RATE-LIMIT] Cleaned up bucket for %s", ip)
			}
		}
		rl.mu.Unlock()
	}
}
