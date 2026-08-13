// main.go
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/Nidhi1314/edgegate/config"
	"github.com/Nidhi1314/edgegate/middleware"
	"github.com/Nidhi1314/edgegate/proxy"
)

func main() {
	// Step 1: Load configuration
	cfg, err := config.Load("config.yaml")
	if err != nil {
		log.Fatalf("[EDGEGATE] Failed to load config: %v", err)
	}

	// Step 2: Build the router
	routes, err := proxy.NewRouter(cfg.Services)
	if err != nil {
		log.Fatalf("[EDGEGATE] Failed to create router: %v", err)
	}

	// Step 3: Create the proxy handler
	proxyHandler := proxy.Handler(routes)

	// Step 4: Wrap with cache middleware
	cache := middleware.NewLRUCache(
		cfg.Cache.Capacity,
		time.Duration(cfg.Cache.TTLSeconds)*time.Second,
	)
	cachedHandler := middleware.CacheMiddleware(cache, proxyHandler)

	// Step 5: Connect to Redis and create rate limiter
	redisClient := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	// Check Redis connection
	ctx := context.Background()
	var handler http.Handler

	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Printf("[EDGEGATE] ⚠️ Redis unavailable (%v) — falling back to in-memory rate limiter", err)
		inMemoryRL := middleware.NewRateLimiter(cfg.RateLimit.RequestsPerSecond, cfg.RateLimit.Burst)
		handler = inMemoryRL.Limit(cachedHandler)
	} else {
		log.Printf("[EDGEGATE] ✅ Connected to Redis at %s", cfg.Redis.Addr)
		redisRL := middleware.NewRedisRateLimiter(redisClient, cfg.RateLimit.RequestsPerSecond, cfg.RateLimit.Burst)
		handler = redisRL.Limit(cachedHandler)
	}

	// Step 6: Start the server
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("[EDGEGATE] 🚀 Gateway running on http://localhost%s", addr)
	log.Printf("[EDGEGATE] Rate limit: %.0f req/s, burst: %d", cfg.RateLimit.RequestsPerSecond, cfg.RateLimit.Burst)
	log.Printf("[EDGEGATE] Cache: capacity=%d, TTL=%ds", cfg.Cache.Capacity, cfg.Cache.TTLSeconds)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatalf("[EDGEGATE] Server failed: %v", err)
	}
}
