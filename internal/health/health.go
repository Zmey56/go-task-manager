// Package health provides comprehensive health check functionality for the application.
// It includes system metrics, dependency status checks, and uptime tracking.
package health

import (
	"context"
	"encoding/json"
	"net/http"
	"runtime"
	"sync"
	"time"
)

// ============================================================================
// TYPES AND CONSTANTS
// ============================================================================

// Status constants for health check results
const (
	StatusHealthy   = "healthy"
	StatusUnhealthy = "unhealthy"
	StatusDegraded  = "degraded"
)

// Component names for health checks
const (
	ComponentDataStore   = "datastore"
	ComponentCache       = "cache"
	ComponentPersistence = "persistence"
)

// Response represents the complete health check response
type Response struct {
	Status      string                 `json:"status"`
	Version     string                 `json:"version"`
	Uptime      string                 `json:"uptime"`
	UptimeMs    int64                  `json:"uptime_ms"`
	Timestamp   time.Time              `json:"timestamp"`
	Checks      map[string]CheckResult `json:"checks"`
	System      SystemInfo             `json:"system"`
	Application ApplicationInfo        `json:"application"`
}

// CheckResult represents the result of a single health check
type CheckResult struct {
	Status       string        `json:"status"`
	Message      string        `json:"message,omitempty"`
	ResponseTime time.Duration `json:"response_time_ms,omitempty"`
	Details      interface{}   `json:"details,omitempty"`
}

// SystemInfo contains runtime system information
type SystemInfo struct {
	GoVersion    string `json:"go_version"`
	NumCPU       int    `json:"num_cpu"`
	NumGoroutine int    `json:"num_goroutine"`
	MemoryAlloc  uint64 `json:"memory_alloc_mb"`
	MemoryTotal  uint64 `json:"memory_total_mb"`
	MemorySys    uint64 `json:"memory_sys_mb"`
	GCPauseNs    uint64 `json:"gc_pause_ns"`
	NumGC        uint32 `json:"num_gc"`
}

// ApplicationInfo contains application-specific information
type ApplicationInfo struct {
	Name        string            `json:"name"`
	Environment string            `json:"environment"`
	StartTime   time.Time         `json:"start_time"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// ============================================================================
// CHECKER INTERFACE
// ============================================================================

// Checker defines the interface for health check components
type Checker interface {
	Check(ctx context.Context) CheckResult
	Name() string
}

// ============================================================================
// HEALTH SERVICE
// ============================================================================

// Service manages health checks for the application
type Service struct {
	mu          sync.RWMutex
	version     string
	appName     string
	environment string
	startTime   time.Time
	checkers    []Checker
	metadata    map[string]string
}

// NewService creates a new health service instance
func NewService(version, appName, environment string) *Service {
	return &Service{
		version:     version,
		appName:     appName,
		environment: environment,
		startTime:   time.Now(),
		checkers:    make([]Checker, 0),
		metadata:    make(map[string]string),
	}
}

// RegisterChecker adds a health checker to the service
func (s *Service) RegisterChecker(checker Checker) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.checkers = append(s.checkers, checker)
}

// SetMetadata sets custom metadata for the health response
func (s *Service) SetMetadata(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.metadata[key] = value
}

// Check performs all registered health checks and returns the result
func (s *Service) Check(ctx context.Context) Response {
	s.mu.RLock()
	defer s.mu.RUnlock()

	checks := make(map[string]CheckResult)
	overallStatus := StatusHealthy

	// Run all registered checkers
	for _, checker := range s.checkers {
		start := time.Now()
		result := checker.Check(ctx)
		result.ResponseTime = time.Since(start)
		checks[checker.Name()] = result

		// Update overall status based on check results
		if result.Status == StatusUnhealthy {
			overallStatus = StatusUnhealthy
		} else if result.Status == StatusDegraded && overallStatus != StatusUnhealthy {
			overallStatus = StatusDegraded
		}
	}

	// Collect system info
	systemInfo := collectSystemInfo()

	// Build metadata copy
	metadata := make(map[string]string)
	for k, v := range s.metadata {
		metadata[k] = v
	}

	uptime := time.Since(s.startTime)

	return Response{
		Status:    overallStatus,
		Version:   s.version,
		Uptime:    uptime.String(),
		UptimeMs:  uptime.Milliseconds(),
		Timestamp: time.Now(),
		Checks:    checks,
		System:    systemInfo,
		Application: ApplicationInfo{
			Name:        s.appName,
			Environment: s.environment,
			StartTime:   s.startTime,
			Metadata:    metadata,
		},
	}
}

// Uptime returns the duration since the service started
func (s *Service) Uptime() time.Duration {
	return time.Since(s.startTime)
}

// ============================================================================
// HTTP HANDLER
// ============================================================================

// Handler returns an HTTP handler for the health check endpoint
func (s *Service) Handler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		ctx := r.Context()
		response := s.Check(ctx)

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")

		// Set appropriate status code based on health status
		switch response.Status {
		case StatusUnhealthy:
			w.WriteHeader(http.StatusServiceUnavailable)
		case StatusDegraded:
			w.WriteHeader(http.StatusOK) // Still operational, but degraded
		default:
			w.WriteHeader(http.StatusOK)
		}

		if err := json.NewEncoder(w).Encode(response); err != nil {
			http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		}
	}
}

// LivenessHandler returns a simple liveness probe handler (for Kubernetes)
func (s *Service) LivenessHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"status": "alive",
		})
	}
}

// ReadinessHandler returns a readiness probe handler (for Kubernetes)
func (s *Service) ReadinessHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		ctx := r.Context()
		response := s.Check(ctx)

		w.Header().Set("Content-Type", "application/json")

		if response.Status == StatusUnhealthy {
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]string{
				"status": "not ready",
			})
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"status": "ready",
		})
	}
}

// ============================================================================
// SYSTEM INFO COLLECTOR
// ============================================================================

// collectSystemInfo gathers runtime system information
func collectSystemInfo() SystemInfo {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	return SystemInfo{
		GoVersion:    runtime.Version(),
		NumCPU:       runtime.NumCPU(),
		NumGoroutine: runtime.NumGoroutine(),
		MemoryAlloc:  m.Alloc / 1024 / 1024,
		MemoryTotal:  m.TotalAlloc / 1024 / 1024,
		MemorySys:    m.Sys / 1024 / 1024,
		GCPauseNs:    m.PauseNs[(m.NumGC+255)%256],
		NumGC:        m.NumGC,
	}
}

// ============================================================================
// BUILT-IN CHECKERS
// ============================================================================

// DataStoreChecker checks the health of the data store
type DataStoreChecker struct {
	store      interface{}
	statsFunc  func() interface{}
	accessible bool
}

// NewDataStoreChecker creates a new data store health checker
// The store parameter should have a GetStats() method
func NewDataStoreChecker(store interface{}) *DataStoreChecker {
	checker := &DataStoreChecker{
		store:      store,
		accessible: store != nil,
	}

	// Use type assertion to get stats function
	if store != nil {
		// Try to get stats via reflection-free approach
		if s, ok := store.(interface{ GetStats() interface{} }); ok {
			checker.statsFunc = s.GetStats
		}
	}

	return checker
}

// Name returns the name of this checker
func (c *DataStoreChecker) Name() string {
	return ComponentDataStore
}

// Check performs the data store health check
func (c *DataStoreChecker) Check(ctx context.Context) CheckResult {
	if c.store == nil {
		return CheckResult{
			Status:  StatusUnhealthy,
			Message: "DataStore is not initialized",
		}
	}

	// Try to access the data store
	defer func() {
		if r := recover(); r != nil {
			// Recovered from panic - store is unhealthy
		}
	}()

	var details interface{}
	if c.statsFunc != nil {
		details = c.statsFunc()
	}

	return CheckResult{
		Status:  StatusHealthy,
		Message: "DataStore is operational",
		Details: details,
	}
}

// CacheChecker checks the health of the cache
type CacheChecker struct {
	cache     interface{}
	sizeFunc  func() int
	statsFunc func() interface{}
}

// NewCacheChecker creates a new cache health checker
// The cache parameter should have Size() and GetStats() methods
func NewCacheChecker(cache interface{}) *CacheChecker {
	checker := &CacheChecker{
		cache: cache,
	}

	// Use type assertions to get functions
	if cache != nil {
		if s, ok := cache.(interface{ Size() int }); ok {
			checker.sizeFunc = s.Size
		}
		if s, ok := cache.(interface{ GetStats() interface{} }); ok {
			checker.statsFunc = s.GetStats
		}
	}

	return checker
}

// Name returns the name of this checker
func (c *CacheChecker) Name() string {
	return ComponentCache
}

// Check performs the cache health check
func (c *CacheChecker) Check(ctx context.Context) CheckResult {
	if c.cache == nil {
		return CheckResult{
			Status:  StatusUnhealthy,
			Message: "Cache is not initialized",
		}
	}

	var stats interface{}
	var size int

	if c.statsFunc != nil {
		stats = c.statsFunc()
	}
	if c.sizeFunc != nil {
		size = c.sizeFunc()
	}

	return CheckResult{
		Status:  StatusHealthy,
		Message: "Cache is operational",
		Details: map[string]interface{}{
			"entries": size,
			"stats":   stats,
		},
	}
}

// PersistenceChecker checks the health of the persistence layer
type PersistenceChecker struct {
	persistence      interface{}
	fileExistsFunc   func() bool
	lastSaveTimeFunc func() time.Time
	filePathFunc     func() string
}

// NewPersistenceChecker creates a new persistence health checker
// The persistence parameter should have FileExists(), GetLastSaveTime(), and GetFilePath() methods
func NewPersistenceChecker(persistence interface{}) *PersistenceChecker {
	checker := &PersistenceChecker{
		persistence: persistence,
	}

	// Use type assertions to get functions
	if persistence != nil {
		if p, ok := persistence.(interface{ FileExists() bool }); ok {
			checker.fileExistsFunc = p.FileExists
		}
		if p, ok := persistence.(interface{ GetLastSaveTime() time.Time }); ok {
			checker.lastSaveTimeFunc = p.GetLastSaveTime
		}
		if p, ok := persistence.(interface{ GetFilePath() string }); ok {
			checker.filePathFunc = p.GetFilePath
		}
	}

	return checker
}

// Name returns the name of this checker
func (c *PersistenceChecker) Name() string {
	return ComponentPersistence
}

// Check performs the persistence health check
func (c *PersistenceChecker) Check(ctx context.Context) CheckResult {
	if c.persistence == nil {
		return CheckResult{
			Status:  StatusDegraded,
			Message: "Persistence is not configured (running in-memory only)",
		}
	}

	var fileExists bool
	var lastSave time.Time
	var filePath string

	if c.fileExistsFunc != nil {
		fileExists = c.fileExistsFunc()
	}
	if c.lastSaveTimeFunc != nil {
		lastSave = c.lastSaveTimeFunc()
	}
	if c.filePathFunc != nil {
		filePath = c.filePathFunc()
	}

	status := StatusHealthy
	message := "Persistence is operational"

	if !fileExists {
		status = StatusDegraded
		message = "Data file does not exist yet"
	}

	// Check if last save was too long ago (more than 5 minutes)
	if !lastSave.IsZero() && time.Since(lastSave) > 5*time.Minute {
		status = StatusDegraded
		message = "Last save was more than 5 minutes ago"
	}

	return CheckResult{
		Status:  status,
		Message: message,
		Details: map[string]interface{}{
			"file_exists":   fileExists,
			"file_path":     filePath,
			"last_save":     lastSave,
			"last_save_ago": time.Since(lastSave).String(),
		},
	}
}

// ============================================================================
// CUSTOM CHECKER HELPER
// ============================================================================

// CustomChecker allows creating simple inline health checks
type CustomChecker struct {
	name      string
	checkFunc func(ctx context.Context) CheckResult
}

// NewCustomChecker creates a new custom health checker
func NewCustomChecker(name string, checkFunc func(ctx context.Context) CheckResult) *CustomChecker {
	return &CustomChecker{
		name:      name,
		checkFunc: checkFunc,
	}
}

// Name returns the name of this checker
func (c *CustomChecker) Name() string {
	return c.name
}

// Check performs the custom health check
func (c *CustomChecker) Check(ctx context.Context) CheckResult {
	if c.checkFunc == nil {
		return CheckResult{
			Status:  StatusUnhealthy,
			Message: "Check function not configured",
		}
	}
	return c.checkFunc(ctx)
}
