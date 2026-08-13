// middleware/redis_ratelimit.go
package middleware

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
)

// luaScript is a Redis Lua script that implements Token Bucket atomically.
// It runs entirely on the Redis server, so it's safe for multiple
// EdgeGate instances to call it simultaneously without race conditions.
//
// KEYS[1] = the rate limit key (e.g., "ratelimit:192.168.1.1")
// ARGV[1] = max tokens (burst)
// ARGV[2] = refill rate (tokens per second)
// ARGV[3] = current timestamp in milliseconds
// ARGV[4] = TTL in seconds (for key expiry)
var luaScript = redis.NewScript(`
	local key = KEYS[1]
	local max_tokens = tonumber(ARGV[1])
	local refill_rate = tonumber(ARGV[2])
	local now = tonumber(ARGV[3])
	local ttl = tonumber(ARGV[4])

	-- Get current state or initialize
	local data = redis.call("HMGET", key, "tokens", "last_refill")
	local tokens = tonumber(data[1])
	local last_refill = tonumber(data[2])

	if tokens == nil then
		-- First request from this IP: start with full bucket
		tokens = max_tokens
		last_refill = now
	end

	-- Refill tokens based on elapsed time
	local elapsed = (now - last_refill) / 1000  -- convert ms to seconds
	tokens = math.min(max_tokens, tokens + (elapsed * refill_rate))

	local allowed = 0
	if tokens >= 1 then
		tokens = tokens - 1
		allowed = 1
	end

	-- Save state back to Redis
	redis.call("HMSET", key, "tokens", tokens, "last_refill", now)
	redis.call("EXPIRE", key, ttl)

	return allowed
`)

// RedisRateLimiter uses Redis for distributed rate limiting.
type RedisRateLimiter struct {
	client *redis.Client
	rate   float64
	burst  int
}

// NewRedisRateLimiter creates a rate limiter backed by Redis.
func NewRedisRateLimiter(client *redis.Client, requestsPerSecond float64, burst int) *RedisRateLimiter {
	return &RedisRateLimiter{
		client: client,
		rate:   requestsPerSecond,
		burst:  burst,
	}
}

// Limit is the middleware handler (same interface as the in-memory version).
func (rl *RedisRateLimiter) Limit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clientIP := getClientIP(r)
		ctx := context.Background()

		// Run the Lua script on Redis
		key := "ratelimit:" + clientIP
		now := time.Now().UnixMilli()

		result, err := luaScript.Run(ctx, rl.client, []string{key},
			rl.burst,   // max tokens
			rl.rate,    // refill rate
			now,        // current time
			300,        // TTL: 5 minutes
		).Int()

		if err != nil {
			// If Redis is down, allow the request (fail open)
			log.Printf("[REDIS-RATE-LIMIT] ⚠️ Redis error: %v — allowing request", err)
			next.ServeHTTP(w, r)
			return
		}

		if result == 0 {
			log.Printf("[REDIS-RATE-LIMIT] 🚫 Blocked %s", clientIP)
			http.Error(w, `{"error": "rate limit exceeded"}`, http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}
