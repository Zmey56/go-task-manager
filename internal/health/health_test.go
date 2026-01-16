// Package health provides comprehensive health check functionality for the application.
package health

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// ============================================================================
// MOCK IMPLEMENTATIONS
// ============================================================================

// mockDataStore implements DataStoreHealth for testing
type mockDataStore struct {
	users []interface{}
	stats map[string]interface{}
}

func (m *mockDataStore) GetUsers() interface{} {
	return m.users
}

func (m *mockDataStore) GetStats() interface{} {
	return m.stats
}

// mockCache implements CacheHealth for testing
type mockCache struct {
	size  int
	stats map[string]interface{}
}

func (m *mockCache) Size() int {
	return m.size
}

func (m *mockCache) GetStats() interface{} {
	return m.stats
}

// mockPersistence implements PersistenceHealth for testing
type mockPersistence struct {
	fileExists   bool
	lastSaveTime time.Time
	filePath     string
}

func (m *mockPersistence) FileExists() bool {
	return m.fileExists
}

func (m *mockPersistence) GetLastSaveTime() time.Time {
	return m.lastSaveTime
}

func (m *mockPersistence) GetFilePath() string {
	return m.filePath
}

// ============================================================================
// SERVICE TESTS
// ============================================================================

func TestNewService(t *testing.T) {
	service := NewService("1.0.0", "test-app", "test")

	if service.version != "1.0.0" {
		t.Errorf("expected version 1.0.0, got %s", service.version)
	}

	if service.appName != "test-app" {
		t.Errorf("expected appName test-app, got %s", service.appName)
	}

	if service.environment != "test" {
		t.Errorf("expected environment test, got %s", service.environment)
	}

	if service.startTime.IsZero() {
		t.Error("expected startTime to be set")
	}
}

func TestService_RegisterChecker(t *testing.T) {
	service := NewService("1.0.0", "test-app", "test")

	mockStore := &mockDataStore{
		stats: map[string]interface{}{"users": 5},
	}

	checker := NewDataStoreChecker(mockStore)
	service.RegisterChecker(checker)

	if len(service.checkers) != 1 {
		t.Errorf("expected 1 checker, got %d", len(service.checkers))
	}
}

func TestService_SetMetadata(t *testing.T) {
	service := NewService("1.0.0", "test-app", "test")

	service.SetMetadata("build", "12345")
	service.SetMetadata("commit", "abc123")

	if service.metadata["build"] != "12345" {
		t.Errorf("expected build 12345, got %s", service.metadata["build"])
	}

	if service.metadata["commit"] != "abc123" {
		t.Errorf("expected commit abc123, got %s", service.metadata["commit"])
	}
}

func TestService_Check(t *testing.T) {
	service := NewService("1.0.0", "test-app", "test")

	mockStore := &mockDataStore{
		stats: map[string]interface{}{"users": 5, "tasks": 10},
	}
	mockCacheInst := &mockCache{
		size:  100,
		stats: map[string]interface{}{"hits": 50, "misses": 10},
	}

	service.RegisterChecker(NewDataStoreChecker(mockStore))
	service.RegisterChecker(NewCacheChecker(mockCacheInst))

	ctx := context.Background()
	response := service.Check(ctx)

	if response.Status != StatusHealthy {
		t.Errorf("expected status healthy, got %s", response.Status)
	}

	if response.Version != "1.0.0" {
		t.Errorf("expected version 1.0.0, got %s", response.Version)
	}

	if len(response.Checks) != 2 {
		t.Errorf("expected 2 checks, got %d", len(response.Checks))
	}

	if _, ok := response.Checks[ComponentDataStore]; !ok {
		t.Error("expected datastore check in response")
	}

	if _, ok := response.Checks[ComponentCache]; !ok {
		t.Error("expected cache check in response")
	}

	if response.System.NumCPU <= 0 {
		t.Error("expected NumCPU > 0")
	}

	if response.System.GoVersion == "" {
		t.Error("expected GoVersion to be set")
	}
}

func TestService_Check_UnhealthyStatus(t *testing.T) {
	service := NewService("1.0.0", "test-app", "test")

	// Register a checker with nil store (will return unhealthy)
	service.RegisterChecker(NewDataStoreChecker(nil))

	ctx := context.Background()
	response := service.Check(ctx)

	if response.Status != StatusUnhealthy {
		t.Errorf("expected status unhealthy, got %s", response.Status)
	}
}

func TestService_Check_DegradedStatus(t *testing.T) {
	service := NewService("1.0.0", "test-app", "test")

	// Register a healthy checker
	mockStore := &mockDataStore{
		stats: map[string]interface{}{"users": 5},
	}
	service.RegisterChecker(NewDataStoreChecker(mockStore))

	// Register a degraded checker (persistence without file)
	mockPersist := &mockPersistence{
		fileExists:   false,
		lastSaveTime: time.Now(),
		filePath:     "data.json",
	}
	service.RegisterChecker(NewPersistenceChecker(mockPersist))

	ctx := context.Background()
	response := service.Check(ctx)

	if response.Status != StatusDegraded {
		t.Errorf("expected status degraded, got %s", response.Status)
	}
}

func TestService_Uptime(t *testing.T) {
	service := NewService("1.0.0", "test-app", "test")

	time.Sleep(10 * time.Millisecond)

	uptime := service.Uptime()

	if uptime < 10*time.Millisecond {
		t.Errorf("expected uptime >= 10ms, got %v", uptime)
	}
}

// ============================================================================
// HTTP HANDLER TESTS
// ============================================================================

func TestService_Handler(t *testing.T) {
	service := NewService("1.0.0", "test-app", "test")

	mockStore := &mockDataStore{
		stats: map[string]interface{}{"users": 5},
	}
	service.RegisterChecker(NewDataStoreChecker(mockStore))

	handler := service.Handler()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	contentType := rec.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("expected Content-Type application/json, got %s", contentType)
	}

	var response Response
	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Errorf("failed to decode response: %v", err)
	}

	if response.Status != StatusHealthy {
		t.Errorf("expected status healthy, got %s", response.Status)
	}
}

func TestService_Handler_MethodNotAllowed(t *testing.T) {
	service := NewService("1.0.0", "test-app", "test")
	handler := service.Handler()

	methods := []string{http.MethodPost, http.MethodPut, http.MethodDelete}

	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			req := httptest.NewRequest(method, "/health", nil)
			rec := httptest.NewRecorder()

			handler(rec, req)

			if rec.Code != http.StatusMethodNotAllowed {
				t.Errorf("expected status 405 for %s, got %d", method, rec.Code)
			}
		})
	}
}

func TestService_Handler_UnhealthyStatus(t *testing.T) {
	service := NewService("1.0.0", "test-app", "test")
	service.RegisterChecker(NewDataStoreChecker(nil)) // nil causes unhealthy

	handler := service.Handler()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	handler(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("expected status 503 for unhealthy, got %d", rec.Code)
	}
}

func TestService_LivenessHandler(t *testing.T) {
	service := NewService("1.0.0", "test-app", "test")
	handler := service.LivenessHandler()

	req := httptest.NewRequest(http.MethodGet, "/livez", nil)
	rec := httptest.NewRecorder()

	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	var response map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Errorf("failed to decode response: %v", err)
	}

	if response["status"] != "alive" {
		t.Errorf("expected status alive, got %s", response["status"])
	}
}

func TestService_ReadinessHandler(t *testing.T) {
	t.Run("ready", func(t *testing.T) {
		service := NewService("1.0.0", "test-app", "test")
		mockStore := &mockDataStore{
			stats: map[string]interface{}{"users": 5},
		}
		service.RegisterChecker(NewDataStoreChecker(mockStore))

		handler := service.ReadinessHandler()

		req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
		rec := httptest.NewRecorder()

		handler(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", rec.Code)
		}
	})

	t.Run("not ready", func(t *testing.T) {
		service := NewService("1.0.0", "test-app", "test")
		service.RegisterChecker(NewDataStoreChecker(nil)) // nil causes unhealthy

		handler := service.ReadinessHandler()

		req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
		rec := httptest.NewRecorder()

		handler(rec, req)

		if rec.Code != http.StatusServiceUnavailable {
			t.Errorf("expected status 503, got %d", rec.Code)
		}
	})
}

// ============================================================================
// CHECKER TESTS
// ============================================================================

func TestDataStoreChecker(t *testing.T) {
	t.Run("healthy", func(t *testing.T) {
		mockStore := &mockDataStore{
			stats: map[string]interface{}{"users": 5, "tasks": 10},
		}
		checker := NewDataStoreChecker(mockStore)

		if checker.Name() != ComponentDataStore {
			t.Errorf("expected name %s, got %s", ComponentDataStore, checker.Name())
		}

		result := checker.Check(context.Background())

		if result.Status != StatusHealthy {
			t.Errorf("expected status healthy, got %s", result.Status)
		}
	})

	t.Run("unhealthy - nil store", func(t *testing.T) {
		checker := NewDataStoreChecker(nil)
		result := checker.Check(context.Background())

		if result.Status != StatusUnhealthy {
			t.Errorf("expected status unhealthy, got %s", result.Status)
		}
	})
}

func TestCacheChecker(t *testing.T) {
	t.Run("healthy", func(t *testing.T) {
		mockCacheInst := &mockCache{
			size:  100,
			stats: map[string]interface{}{"hits": 50, "misses": 10},
		}
		checker := NewCacheChecker(mockCacheInst)

		if checker.Name() != ComponentCache {
			t.Errorf("expected name %s, got %s", ComponentCache, checker.Name())
		}

		result := checker.Check(context.Background())

		if result.Status != StatusHealthy {
			t.Errorf("expected status healthy, got %s", result.Status)
		}

		details := result.Details.(map[string]interface{})
		if details["entries"] != 100 {
			t.Errorf("expected entries 100, got %v", details["entries"])
		}
	})

	t.Run("unhealthy - nil cache", func(t *testing.T) {
		checker := NewCacheChecker(nil)
		result := checker.Check(context.Background())

		if result.Status != StatusUnhealthy {
			t.Errorf("expected status unhealthy, got %s", result.Status)
		}
	})
}

func TestPersistenceChecker(t *testing.T) {
	t.Run("healthy", func(t *testing.T) {
		mockPersist := &mockPersistence{
			fileExists:   true,
			lastSaveTime: time.Now(),
			filePath:     "data.json",
		}
		checker := NewPersistenceChecker(mockPersist)

		if checker.Name() != ComponentPersistence {
			t.Errorf("expected name %s, got %s", ComponentPersistence, checker.Name())
		}

		result := checker.Check(context.Background())

		if result.Status != StatusHealthy {
			t.Errorf("expected status healthy, got %s", result.Status)
		}
	})

	t.Run("degraded - file does not exist", func(t *testing.T) {
		mockPersist := &mockPersistence{
			fileExists:   false,
			lastSaveTime: time.Now(),
			filePath:     "data.json",
		}
		checker := NewPersistenceChecker(mockPersist)
		result := checker.Check(context.Background())

		if result.Status != StatusDegraded {
			t.Errorf("expected status degraded, got %s", result.Status)
		}
	})

	t.Run("degraded - old save time", func(t *testing.T) {
		mockPersist := &mockPersistence{
			fileExists:   true,
			lastSaveTime: time.Now().Add(-10 * time.Minute), // 10 minutes ago
			filePath:     "data.json",
		}
		checker := NewPersistenceChecker(mockPersist)
		result := checker.Check(context.Background())

		if result.Status != StatusDegraded {
			t.Errorf("expected status degraded, got %s", result.Status)
		}
	})

	t.Run("degraded - nil persistence", func(t *testing.T) {
		checker := NewPersistenceChecker(nil)
		result := checker.Check(context.Background())

		if result.Status != StatusDegraded {
			t.Errorf("expected status degraded, got %s", result.Status)
		}
	})
}

func TestCustomChecker(t *testing.T) {
	t.Run("healthy custom check", func(t *testing.T) {
		checker := NewCustomChecker("custom", func(ctx context.Context) CheckResult {
			return CheckResult{
				Status:  StatusHealthy,
				Message: "Custom check passed",
			}
		})

		if checker.Name() != "custom" {
			t.Errorf("expected name custom, got %s", checker.Name())
		}

		result := checker.Check(context.Background())

		if result.Status != StatusHealthy {
			t.Errorf("expected status healthy, got %s", result.Status)
		}
	})

	t.Run("unhealthy - nil check function", func(t *testing.T) {
		checker := NewCustomChecker("custom", nil)
		result := checker.Check(context.Background())

		if result.Status != StatusUnhealthy {
			t.Errorf("expected status unhealthy, got %s", result.Status)
		}
	})
}

// ============================================================================
// SYSTEM INFO TESTS
// ============================================================================

func TestCollectSystemInfo(t *testing.T) {
	info := collectSystemInfo()

	if info.GoVersion == "" {
		t.Error("expected GoVersion to be set")
	}

	if info.NumCPU <= 0 {
		t.Error("expected NumCPU > 0")
	}

	if info.NumGoroutine <= 0 {
		t.Error("expected NumGoroutine > 0")
	}

	// Memory values should be reasonable (not zero for a running process)
	// but we can't guarantee specific values
}

// ============================================================================
// CONCURRENCY TESTS
// ============================================================================

func TestService_ConcurrentAccess(t *testing.T) {
	service := NewService("1.0.0", "test-app", "test")

	mockStore := &mockDataStore{
		stats: map[string]interface{}{"users": 5},
	}
	service.RegisterChecker(NewDataStoreChecker(mockStore))

	// Concurrent reads
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func() {
			ctx := context.Background()
			_ = service.Check(ctx)
			done <- true
		}()
	}

	// Concurrent metadata writes
	for i := 0; i < 10; i++ {
		go func(i int) {
			service.SetMetadata("key", "value")
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < 20; i++ {
		<-done
	}
}
