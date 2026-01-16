// Package cache provides a thread-safe in-memory cache with TTL support.
package cache

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/Zmey56/go-task-manager/internal/models"
)

// ============================================================================
// CACHE CONFIGURATION
// ============================================================================

const (
	// DefaultCacheTTL is the default time-to-live for cache entries
	DefaultCacheTTL = 5 * time.Minute

	// CleanupInterval is how often to run the background cleanup
	CleanupInterval = 1 * time.Minute
)

// ============================================================================
// CACHE ENTRY
// ============================================================================

// CacheEntry represents a single cached item with expiration
type CacheEntry struct {
	Data      []byte    // Serialized JSON data
	ExpiresAt time.Time // Expiration timestamp
	CreatedAt time.Time // Creation timestamp
}

// IsExpired checks if the cache entry has expired
func (ce *CacheEntry) IsExpired() bool {
	return time.Now().After(ce.ExpiresAt)
}

// Age returns how old the cache entry is
func (ce *CacheEntry) Age() time.Duration {
	return time.Since(ce.CreatedAt)
}

// ============================================================================
// CACHE MANAGER
// ============================================================================

// Cache provides a thread-safe in-memory cache with TTL
type Cache struct {
	mu             sync.RWMutex
	entries        map[string]*CacheEntry
	ttl            time.Duration
	shutdownSignal chan struct{}
	stats          Stats
}

// Stats holds statistics about cache performance
type Stats struct {
	Hits          int64 // Number of cache hits
	Misses        int64 // Number of cache misses
	Sets          int64 // Number of cache sets
	Invalidations int64 // Number of invalidations
	Evictions     int64 // Number of expired entries evicted
}

// NewCache creates a new cache with the given TTL
func NewCache(ttl time.Duration) *Cache {
	if ttl == 0 {
		ttl = DefaultCacheTTL
	}

	cache := &Cache{
		entries:        make(map[string]*CacheEntry),
		ttl:            ttl,
		shutdownSignal: make(chan struct{}),
	}

	// Start background cleanup goroutine
	go cache.cleanupWorker()

	return cache
}

// ============================================================================
// CACHE OPERATIONS
// ============================================================================

// Get retrieves a value from the cache
// Returns the data and true if found and not expired, nil and false otherwise
func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	entry, exists := c.entries[key]
	if !exists {
		c.stats.Misses++
		return nil, false
	}

	if entry.IsExpired() {
		c.stats.Misses++
		return nil, false
	}

	c.stats.Hits++
	return entry.Data, true
}

// Set stores a value in the cache with the default TTL
func (c *Cache) Set(key string, data []byte) {
	c.SetWithTTL(key, data, c.ttl)
}

// SetWithTTL stores a value in the cache with a custom TTL
func (c *Cache) SetWithTTL(key string, data []byte, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	c.entries[key] = &CacheEntry{
		Data:      data,
		ExpiresAt: now.Add(ttl),
		CreatedAt: now,
	}

	c.stats.Sets++
}

// SetJSON stores a JSON-serializable value in the cache
func (c *Cache) SetJSON(key string, value interface{}) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}

	c.Set(key, data)
	return nil
}

// GetJSON retrieves and unmarshals a JSON value from the cache
func (c *Cache) GetJSON(key string, dest interface{}) bool {
	data, found := c.Get(key)
	if !found {
		return false
	}

	if err := json.Unmarshal(data, dest); err != nil {
		return false
	}

	return true
}

// Invalidate removes a specific key from the cache
func (c *Cache) Invalidate(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.entries[key]; exists {
		delete(c.entries, key)
		c.stats.Invalidations++
	}
}

// InvalidatePattern removes all keys matching a pattern
// For simplicity, this does prefix matching
func (c *Cache) InvalidatePattern(prefix string) int {
	c.mu.Lock()
	defer c.mu.Unlock()

	count := 0
	for key := range c.entries {
		if len(key) >= len(prefix) && key[:len(prefix)] == prefix {
			delete(c.entries, key)
			count++
		}
	}

	c.stats.Invalidations += int64(count)
	return count
}

// Clear removes all entries from the cache
func (c *Cache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	count := len(c.entries)
	c.entries = make(map[string]*CacheEntry)
	c.stats.Invalidations += int64(count)
}

// ============================================================================
// CACHE MAINTENANCE
// ============================================================================

// cleanupWorker periodically removes expired entries
func (c *Cache) cleanupWorker() {
	ticker := time.NewTicker(CleanupInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.EvictExpired()

		case <-c.shutdownSignal:
			return
		}
	}
}

// EvictExpired removes all expired entries from the cache
func (c *Cache) EvictExpired() {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	evicted := 0

	for key, entry := range c.entries {
		if now.After(entry.ExpiresAt) {
			delete(c.entries, key)
			evicted++
		}
	}

	c.stats.Evictions += int64(evicted)
}

// Shutdown gracefully shuts down the cache
func (c *Cache) Shutdown() {
	close(c.shutdownSignal)
}

// ============================================================================
// CACHE STATISTICS
// ============================================================================

// GetStats returns current cache statistics
func (c *Cache) GetStats() Stats {
	c.mu.RLock()
	defer c.mu.RUnlock()

	stats := c.stats
	return stats
}

// GetStatsResponse returns cache statistics in a response format
func (c *Cache) GetStatsResponse() models.CacheStatsResponse {
	c.mu.RLock()
	defer c.mu.RUnlock()

	hitRate := 0.0
	totalRequests := c.stats.Hits + c.stats.Misses
	if totalRequests > 0 {
		hitRate = float64(c.stats.Hits) / float64(totalRequests) * 100
	}

	return models.CacheStatsResponse{
		Entries:       len(c.entries),
		Hits:          c.stats.Hits,
		Misses:        c.stats.Misses,
		HitRate:       hitRate,
		Sets:          c.stats.Sets,
		Invalidations: c.stats.Invalidations,
		Evictions:     c.stats.Evictions,
		TTL:           c.ttl.String(),
	}
}

// Size returns the current number of entries in the cache
func (c *Cache) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.entries)
}

// TTL returns the default TTL of the cache
func (c *Cache) TTL() time.Duration {
	return c.ttl
}

// ============================================================================
// CACHE KEYS CONSTANTS
// ============================================================================

const (
	// KeyUsers is the cache key for all users
	KeyUsers = "users:all"

	// KeyUserPrefix is the prefix for individual user cache keys
	KeyUserPrefix = "user:"

	// KeyTasksPrefix is the cache key prefix for tasks
	KeyTasksPrefix = "tasks:"

	// KeyStats is the cache key for stats
	KeyStats = "stats"
)

// BuildUserCacheKey builds a cache key for a specific user
func BuildUserCacheKey(userID int) string {
	return KeyUserPrefix + string(rune(userID))
}

// BuildTasksCacheKey builds a cache key for tasks with filters
func BuildTasksCacheKey(status, userID string) string {
	key := KeyTasksPrefix
	if status != "" {
		key += "status:" + status
	}
	if userID != "" {
		if status != "" {
			key += ":"
		}
		key += "user:" + userID
	}
	if status == "" && userID == "" {
		key += "all"
	}
	return key
}

// ============================================================================
// GLOBAL CACHE INSTANCE
// ============================================================================

var globalCache *Cache

// Initialize initializes the global cache instance
func Initialize(ttl time.Duration) {
	globalCache = NewCache(ttl)
}

// Get returns the global cache instance
func Get() *Cache {
	if globalCache == nil {
		Initialize(DefaultCacheTTL)
	}
	return globalCache
}
