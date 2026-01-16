package cache

import (
	"testing"
	"time"
)

// ============================================================================
// CACHE ENTRY TESTS
// ============================================================================

func TestCacheEntry_IsExpired(t *testing.T) {
	tests := []struct {
		name      string
		expiresAt time.Time
		want      bool
	}{
		{
			name:      "not expired",
			expiresAt: time.Now().Add(5 * time.Minute),
			want:      false,
		},
		{
			name:      "expired",
			expiresAt: time.Now().Add(-5 * time.Minute),
			want:      true,
		},
		{
			name:      "just expired",
			expiresAt: time.Now().Add(-1 * time.Millisecond),
			want:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry := &CacheEntry{
				Data:      []byte("test"),
				ExpiresAt: tt.expiresAt,
				CreatedAt: time.Now(),
			}

			if got := entry.IsExpired(); got != tt.want {
				t.Errorf("IsExpired() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCacheEntry_Age(t *testing.T) {
	createdAt := time.Now().Add(-5 * time.Minute)
	entry := &CacheEntry{
		Data:      []byte("test"),
		ExpiresAt: time.Now().Add(5 * time.Minute),
		CreatedAt: createdAt,
	}

	age := entry.Age()
	if age < 4*time.Minute || age > 6*time.Minute {
		t.Errorf("Age() = %v, expected around 5 minutes", age)
	}
}

// ============================================================================
// CACHE TESTS
// ============================================================================

func TestNewCache(t *testing.T) {
	tests := []struct {
		name    string
		ttl     time.Duration
		wantTTL time.Duration
	}{
		{
			name:    "with custom TTL",
			ttl:     10 * time.Minute,
			wantTTL: 10 * time.Minute,
		},
		{
			name:    "with zero TTL uses default",
			ttl:     0,
			wantTTL: DefaultCacheTTL,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cache := NewCache(tt.ttl)
			defer cache.Shutdown()

			if cache.ttl != tt.wantTTL {
				t.Errorf("NewCache() ttl = %v, want %v", cache.ttl, tt.wantTTL)
			}

			if cache.entries == nil {
				t.Error("NewCache() entries map is nil")
			}
		})
	}
}

func TestCache_Get_Set(t *testing.T) {
	cache := NewCache(5 * time.Minute)
	defer cache.Shutdown()

	// Test Set and Get
	key := "test-key"
	data := []byte("test-data")

	cache.Set(key, data)

	got, found := cache.Get(key)
	if !found {
		t.Error("Get() found = false, want true")
	}
	if string(got) != string(data) {
		t.Errorf("Get() = %s, want %s", got, data)
	}

	// Test Get non-existent key
	_, found = cache.Get("non-existent")
	if found {
		t.Error("Get() found = true for non-existent key, want false")
	}
}

func TestCache_Get_Expired(t *testing.T) {
	cache := NewCache(1 * time.Millisecond)
	defer cache.Shutdown()

	key := "test-key"
	data := []byte("test-data")

	cache.Set(key, data)

	// Wait for expiration
	time.Sleep(5 * time.Millisecond)

	_, found := cache.Get(key)
	if found {
		t.Error("Get() found = true for expired key, want false")
	}
}

func TestCache_SetWithTTL(t *testing.T) {
	cache := NewCache(5 * time.Minute)
	defer cache.Shutdown()

	key := "test-key"
	data := []byte("test-data")
	customTTL := 10 * time.Millisecond

	cache.SetWithTTL(key, data, customTTL)

	// Should exist immediately
	_, found := cache.Get(key)
	if !found {
		t.Error("Get() found = false immediately after SetWithTTL, want true")
	}

	// Wait for custom TTL to expire
	time.Sleep(15 * time.Millisecond)

	_, found = cache.Get(key)
	if found {
		t.Error("Get() found = true after custom TTL expired, want false")
	}
}

func TestCache_SetJSON_GetJSON(t *testing.T) {
	cache := NewCache(5 * time.Minute)
	defer cache.Shutdown()

	type TestStruct struct {
		Name  string
		Count int
	}

	key := "test-json"
	original := TestStruct{Name: "test", Count: 42}

	// Test SetJSON
	err := cache.SetJSON(key, original)
	if err != nil {
		t.Errorf("SetJSON() error = %v", err)
	}

	// Test GetJSON
	var result TestStruct
	found := cache.GetJSON(key, &result)
	if !found {
		t.Error("GetJSON() found = false, want true")
	}

	if result.Name != original.Name || result.Count != original.Count {
		t.Errorf("GetJSON() = %+v, want %+v", result, original)
	}

	// Test GetJSON non-existent key
	var empty TestStruct
	found = cache.GetJSON("non-existent", &empty)
	if found {
		t.Error("GetJSON() found = true for non-existent key, want false")
	}
}

func TestCache_SetJSON_InvalidJSON(t *testing.T) {
	cache := NewCache(5 * time.Minute)
	defer cache.Shutdown()

	// Test SetJSON with invalid data (channel cannot be marshaled)
	key := "test-invalid"
	invalidData := make(chan int)

	err := cache.SetJSON(key, invalidData)
	if err == nil {
		t.Error("SetJSON() error = nil for invalid data, want error")
	}
}

func TestCache_GetJSON_InvalidJSON(t *testing.T) {
	cache := NewCache(5 * time.Minute)
	defer cache.Shutdown()

	// Set invalid JSON data
	key := "test-invalid"
	cache.Set(key, []byte("invalid json"))

	var result map[string]string
	found := cache.GetJSON(key, &result)
	if found {
		t.Error("GetJSON() found = true for invalid JSON, want false")
	}
}

func TestCache_Invalidate(t *testing.T) {
	cache := NewCache(5 * time.Minute)
	defer cache.Shutdown()

	key := "test-key"
	cache.Set(key, []byte("test-data"))

	// Verify it exists
	_, found := cache.Get(key)
	if !found {
		t.Error("Get() found = false before invalidation, want true")
	}

	// Invalidate
	cache.Invalidate(key)

	// Verify it's gone
	_, found = cache.Get(key)
	if found {
		t.Error("Get() found = true after invalidation, want false")
	}

	// Invalidate non-existent key (should not panic)
	cache.Invalidate("non-existent")
}

func TestCache_InvalidatePattern(t *testing.T) {
	cache := NewCache(5 * time.Minute)
	defer cache.Shutdown()

	// Set multiple keys with same prefix
	cache.Set("tasks:all", []byte("data1"))
	cache.Set("tasks:pending", []byte("data2"))
	cache.Set("tasks:completed", []byte("data3"))
	cache.Set("users:all", []byte("data4"))

	// Invalidate tasks pattern
	count := cache.InvalidatePattern("tasks:")
	if count != 3 {
		t.Errorf("InvalidatePattern() invalidated %d entries, want 3", count)
	}

	// Verify tasks are gone
	_, found := cache.Get("tasks:all")
	if found {
		t.Error("Get() found tasks:all after invalidation, want false")
	}

	// Verify users still exist
	_, found = cache.Get("users:all")
	if !found {
		t.Error("Get() users:all not found, want true")
	}
}

func TestCache_Clear(t *testing.T) {
	cache := NewCache(5 * time.Minute)
	defer cache.Shutdown()

	// Add multiple entries
	cache.Set("key1", []byte("data1"))
	cache.Set("key2", []byte("data2"))
	cache.Set("key3", []byte("data3"))

	if cache.Size() != 3 {
		t.Errorf("Size() = %d before clear, want 3", cache.Size())
	}

	// Clear cache
	cache.Clear()

	if cache.Size() != 0 {
		t.Errorf("Size() = %d after clear, want 0", cache.Size())
	}

	// Verify all keys are gone
	_, found := cache.Get("key1")
	if found {
		t.Error("Get() found key1 after clear, want false")
	}
}

func TestCache_Size(t *testing.T) {
	cache := NewCache(5 * time.Minute)
	defer cache.Shutdown()

	if cache.Size() != 0 {
		t.Errorf("Size() = %d for empty cache, want 0", cache.Size())
	}

	cache.Set("key1", []byte("data1"))
	if cache.Size() != 1 {
		t.Errorf("Size() = %d after 1 set, want 1", cache.Size())
	}

	cache.Set("key2", []byte("data2"))
	if cache.Size() != 2 {
		t.Errorf("Size() = %d after 2 sets, want 2", cache.Size())
	}

	cache.Invalidate("key1")
	if cache.Size() != 1 {
		t.Errorf("Size() = %d after invalidation, want 1", cache.Size())
	}
}

func TestCache_GetStats(t *testing.T) {
	cache := NewCache(5 * time.Minute)
	defer cache.Shutdown()

	// Initial stats
	stats := cache.GetStats()
	if stats.Hits != 0 || stats.Misses != 0 || stats.Sets != 0 {
		t.Errorf("Initial stats should be zero, got %+v", stats)
	}

	// Perform operations
	cache.Set("key1", []byte("data1"))
	cache.Get("key1")         // hit
	cache.Get("non-existent") // miss

	stats = cache.GetStats()
	if stats.Sets != 1 {
		t.Errorf("Sets = %d, want 1", stats.Sets)
	}
	if stats.Hits != 1 {
		t.Errorf("Hits = %d, want 1", stats.Hits)
	}
	if stats.Misses != 1 {
		t.Errorf("Misses = %d, want 1", stats.Misses)
	}
}

func TestCache_GetStatsResponse(t *testing.T) {
	cache := NewCache(5 * time.Minute)
	defer cache.Shutdown()

	// Add some data and generate stats
	cache.Set("key1", []byte("data1"))
	cache.Set("key2", []byte("data2"))
	cache.Get("key1")         // hit
	cache.Get("key2")         // hit
	cache.Get("non-existent") // miss
	cache.Invalidate("key1")

	resp := cache.GetStatsResponse()

	if resp.Entries != 1 {
		t.Errorf("Entries = %d, want 1", resp.Entries)
	}
	if resp.Sets != 2 {
		t.Errorf("Sets = %d, want 2", resp.Sets)
	}
	if resp.Hits != 2 {
		t.Errorf("Hits = %d, want 2", resp.Hits)
	}
	if resp.Misses != 1 {
		t.Errorf("Misses = %d, want 1", resp.Misses)
	}
	if resp.Invalidations != 1 {
		t.Errorf("Invalidations = %d, want 1", resp.Invalidations)
	}

	// Check hit rate calculation
	expectedHitRate := (2.0 / 3.0) * 100
	if resp.HitRate < expectedHitRate-0.1 || resp.HitRate > expectedHitRate+0.1 {
		t.Errorf("HitRate = %f, want ~%f", resp.HitRate, expectedHitRate)
	}

	if resp.TTL != "5m0s" {
		t.Errorf("TTL = %s, want 5m0s", resp.TTL)
	}
}

func TestCache_EvictExpired(t *testing.T) {
	cache := NewCache(50 * time.Millisecond)
	defer cache.Shutdown()

	// Add entries
	cache.Set("key1", []byte("data1"))
	cache.Set("key2", []byte("data2"))

	if cache.Size() != 2 {
		t.Errorf("Size() = %d before expiration, want 2", cache.Size())
	}

	// Wait for expiration
	time.Sleep(100 * time.Millisecond)

	// Manually trigger cleanup
	cache.EvictExpired()

	if cache.Size() != 0 {
		t.Errorf("Size() = %d after eviction, want 0", cache.Size())
	}
}

func TestCache_Shutdown(t *testing.T) {
	cache := NewCache(5 * time.Minute)

	// Add some data
	cache.Set("key1", []byte("data1"))

	// Shutdown should not panic
	cache.Shutdown()

	// Give cleanup worker time to stop
	time.Sleep(10 * time.Millisecond)
}

func TestBuildUserCacheKey(t *testing.T) {
	key := BuildUserCacheKey(42)
	if len(key) < len("user:") {
		t.Errorf("BuildUserCacheKey(42) = %s, should have prefix 'user:'", key)
	}
}

func TestBuildTasksCacheKey(t *testing.T) {
	tests := []struct {
		name   string
		status string
		userID string
		want   string
	}{
		{
			name:   "all tasks",
			status: "",
			userID: "",
			want:   "tasks:all",
		},
		{
			name:   "status only",
			status: "pending",
			userID: "",
			want:   "tasks:status:pending",
		},
		{
			name:   "userID only",
			status: "",
			userID: "1",
			want:   "tasks:user:1",
		},
		{
			name:   "status and userID",
			status: "completed",
			userID: "5",
			want:   "tasks:status:completed:user:5",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildTasksCacheKey(tt.status, tt.userID)
			if got != tt.want {
				t.Errorf("BuildTasksCacheKey(%q, %q) = %q, want %q",
					tt.status, tt.userID, got, tt.want)
			}
		})
	}
}

func TestGetCache(t *testing.T) {
	// Reset global cache
	globalCache = nil

	cache1 := Get()
	if cache1 == nil {
		t.Error("Get() returned nil")
	}

	cache2 := Get()
	if cache1 != cache2 {
		t.Error("Get() should return the same instance")
	}
}

func TestInitializeCache(t *testing.T) {
	customTTL := 10 * time.Minute
	Initialize(customTTL)

	cache := Get()
	if cache.ttl != customTTL {
		t.Errorf("Initialize() cache.ttl = %v, want %v", cache.ttl, customTTL)
	}
}

// ============================================================================
// CONCURRENCY TESTS
// ============================================================================

func TestCache_Concurrency(t *testing.T) {
	cache := NewCache(5 * time.Minute)
	defer cache.Shutdown()

	done := make(chan bool)

	// Concurrent writes
	for i := 0; i < 10; i++ {
		go func(n int) {
			key := "key-" + string(rune(n))
			data := []byte("data")
			cache.Set(key, data)
			done <- true
		}(i)
	}

	// Concurrent reads
	for i := 0; i < 10; i++ {
		go func(n int) {
			key := "key-" + string(rune(n))
			cache.Get(key)
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < 20; i++ {
		<-done
	}

	// Should not panic and should have some entries
	if cache.Size() == 0 {
		t.Error("Cache should have entries after concurrent operations")
	}
}
