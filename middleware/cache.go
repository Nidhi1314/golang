// middleware/cache.go
package middleware

import (
	"bytes"
	"log"
	"net/http"
	"sync"
	"time"
)

// cacheEntry stores a cached HTTP response.
type cacheEntry struct {
	body       []byte
	statusCode int
	header     http.Header
	createdAt  time.Time

	// Doubly linked list pointers for LRU ordering
	prev *cacheEntry
	next *cacheEntry
	key  string
}

// LRUCache is a thread-safe LRU cache for HTTP responses.
type LRUCache struct {
	mu       sync.Mutex
	items    map[string]*cacheEntry // HashMap for O(1) lookup
	head     *cacheEntry            // Most recently used
	tail     *cacheEntry            // Least recently used
	capacity int
	ttl      time.Duration
}

// NewLRUCache creates a new LRU cache with the given capacity and TTL.
func NewLRUCache(capacity int, ttl time.Duration) *LRUCache {
	return &LRUCache{
		items:    make(map[string]*cacheEntry),
		capacity: capacity,
		ttl:      ttl,
	}
}

// get retrieves an entry from the cache.
// Returns nil if not found or expired.
func (c *LRUCache) get(key string) *cacheEntry {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry, exists := c.items[key]
	if !exists {
		return nil
	}

	// Check if the entry has expired
	if time.Since(entry.createdAt) > c.ttl {
		c.removeEntry(entry)
		return nil
	}

	// Move to front (most recently used)
	c.moveToFront(entry)
	return entry
}

// set adds a new entry to the cache.
// If the cache is full, it evicts the least recently used entry.
func (c *LRUCache) set(key string, entry *cacheEntry) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// If key already exists, update it
	if existing, ok := c.items[key]; ok {
		c.removeEntry(existing)
	}

	// If cache is full, evict the least recently used (tail)
	if len(c.items) >= c.capacity {
		log.Printf("[CACHE] Evicting LRU entry: %s", c.tail.key)
		c.removeEntry(c.tail)
	}

	entry.key = key
	c.items[key] = entry
	c.addToFront(entry)
}

// addToFront adds an entry to the front of the linked list (most recent).
func (c *LRUCache) addToFront(entry *cacheEntry) {
	entry.prev = nil
	entry.next = c.head

	if c.head != nil {
		c.head.prev = entry
	}
	c.head = entry

	if c.tail == nil {
		c.tail = entry
	}
}

// removeEntry removes an entry from the linked list and map.
func (c *LRUCache) removeEntry(entry *cacheEntry) {
	// Update linked list pointers
	if entry.prev != nil {
		entry.prev.next = entry.next
	} else {
		c.head = entry.next // entry was head
	}

	if entry.next != nil {
		entry.next.prev = entry.prev
	} else {
		c.tail = entry.prev // entry was tail
	}

	delete(c.items, entry.key)
}

// moveToFront moves an existing entry to the front (mark as recently used).
func (c *LRUCache) moveToFront(entry *cacheEntry) {
	if c.head == entry {
		return // already at front
	}
	c.removeEntry(entry)
	c.items[entry.key] = entry // re-add to map since removeEntry deletes it
	c.addToFront(entry)
}

// responseRecorder captures the response from the backend
// so we can store it in the cache.
type responseRecorder struct {
	http.ResponseWriter
	statusCode int
	body       bytes.Buffer
}

func (rec *responseRecorder) WriteHeader(code int) {
	rec.statusCode = code
	rec.ResponseWriter.WriteHeader(code)
}

func (rec *responseRecorder) Write(b []byte) (int, error) {
	rec.body.Write(b) // Save a copy for the cache
	return rec.ResponseWriter.Write(b)
}

// CacheMiddleware wraps a handler with caching logic.
// Only GET requests with 200 OK responses are cached.
func CacheMiddleware(cache *LRUCache, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Only cache GET requests
		if r.Method != http.MethodGet {
			next.ServeHTTP(w, r)
			return
		}

		cacheKey := r.URL.Path

		// Try to serve from cache
		if entry := cache.get(cacheKey); entry != nil {
			log.Printf("[CACHE] ⚡ HIT: %s", cacheKey)
			// Copy cached headers to the response
			for k, v := range entry.header {
				w.Header()[k] = v
			}
			w.Header().Set("X-Cache", "HIT")
			w.WriteHeader(entry.statusCode)
			w.Write(entry.body)
			return
		}

		log.Printf("[CACHE] MISS: %s", cacheKey)

		// Cache miss — forward to backend, but record the response
		rec := &responseRecorder{
			ResponseWriter: w,
			statusCode:     200,
		}

		next.ServeHTTP(rec, r)

		// Only cache successful responses
		if rec.statusCode == http.StatusOK {
			cache.set(cacheKey, &cacheEntry{
				body:       rec.body.Bytes(),
				statusCode: rec.statusCode,
				header:     rec.Header().Clone(),
				createdAt:  time.Now(),
			})
		}
	})
}
