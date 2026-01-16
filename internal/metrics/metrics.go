// Package metrics provides Prometheus metrics collection and HTTP middleware.
package metrics

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/Zmey56/go-task-manager/internal/cache"
	"github.com/Zmey56/go-task-manager/internal/models"
)

// ============================================================================
// DATA STORE INTERFACE
// ============================================================================

// DataStore defines the interface for accessing data store metrics
type DataStore interface {
	GetUsers() []models.User
	GetTasks(status, userID string) []models.Task
}

// ============================================================================
// PROMETHEUS METRICS DEFINITIONS
// ============================================================================

var (
	// HTTP Request Metrics
	httpRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests by method, endpoint, and status code",
		},
		[]string{"method", "endpoint", "status"},
	)

	httpRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: []float64{.001, .005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10},
		},
		[]string{"method", "endpoint"},
	)

	httpRequestSize = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_size_bytes",
			Help:    "HTTP request size in bytes",
			Buckets: prometheus.ExponentialBuckets(100, 10, 8),
		},
		[]string{"method", "endpoint"},
	)

	httpResponseSize = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_response_size_bytes",
			Help:    "HTTP response size in bytes",
			Buckets: prometheus.ExponentialBuckets(100, 10, 8),
		},
		[]string{"method", "endpoint"},
	)

	// Business Metrics
	usersTotal = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "users_total",
		Help: "Total number of users in the system",
	})

	tasksTotal = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "tasks_total",
			Help: "Total number of tasks by status",
		},
		[]string{"status"},
	)

	usersByRole = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "users_by_role",
			Help: "Number of users by role",
		},
		[]string{"role"},
	)

	// Cache Metrics
	cacheHitsTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "cache_hits_total",
		Help: "Total number of cache hits",
	})

	cacheMissesTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "cache_misses_total",
		Help: "Total number of cache misses",
	})

	cacheEvictionsTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "cache_evictions_total",
		Help: "Total number of cache evictions",
	})

	cacheSize = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "cache_size_entries",
		Help: "Current number of entries in cache",
	})

	// Database/Storage Metrics
	dataStoreOperationsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "datastore_operations_total",
			Help: "Total number of datastore operations",
		},
		[]string{"operation", "status"},
	)

	dataStoreOperationDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "datastore_operation_duration_seconds",
			Help:    "Datastore operation duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"operation"},
	)

	// Persistence Metrics
	persistenceSavesTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "persistence_saves_total",
			Help: "Total number of persistence save operations",
		},
		[]string{"status"},
	)

	persistenceLoadsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "persistence_loads_total",
			Help: "Total number of persistence load operations",
		},
		[]string{"status"},
	)

	persistenceLastSaveTimestamp = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "persistence_last_save_timestamp",
		Help: "Timestamp of last successful save (unix seconds)",
	})

	// System Metrics
	goRoutinesCount = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "go_goroutines_count",
		Help: "Current number of goroutines",
	})

	// Error Metrics
	errorsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "errors_total",
			Help: "Total number of errors by type",
		},
		[]string{"type", "operation"},
	)
)

// ============================================================================
// METRICS MIDDLEWARE
// ============================================================================

// PrometheusMiddleware wraps HTTP handlers to collect metrics
func PrometheusMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Wrap response writer to capture status and size
		wrapped := &responseWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		// Record request size
		if r.ContentLength > 0 {
			httpRequestSize.WithLabelValues(r.Method, r.URL.Path).Observe(float64(r.ContentLength))
		}

		// Call next handler
		next.ServeHTTP(wrapped, r)

		// Record metrics
		duration := time.Since(start).Seconds()
		status := strconv.Itoa(wrapped.statusCode)

		httpRequestsTotal.WithLabelValues(r.Method, r.URL.Path, status).Inc()
		httpRequestDuration.WithLabelValues(r.Method, r.URL.Path).Observe(duration)
		httpResponseSize.WithLabelValues(r.Method, r.URL.Path).Observe(float64(wrapped.size))
	}
}

// responseWriter wraps http.ResponseWriter to capture metrics
type responseWriter struct {
	http.ResponseWriter
	statusCode int
	size       int
}

func (mrw *responseWriter) WriteHeader(code int) {
	mrw.statusCode = code
	mrw.ResponseWriter.WriteHeader(code)
}

func (mrw *responseWriter) Write(data []byte) (int, error) {
	n, err := mrw.ResponseWriter.Write(data)
	mrw.size += n
	return n, err
}

// ============================================================================
// METRICS UPDATERS
// ============================================================================

// UpdateBusinessMetrics updates business-related metrics
func UpdateBusinessMetrics(store DataStore) {
	users := store.GetUsers()
	usersTotal.Set(float64(len(users)))

	// Count users by role
	roleCount := make(map[string]int)
	for _, user := range users {
		roleCount[user.Role]++
	}
	for role, count := range roleCount {
		usersByRole.WithLabelValues(role).Set(float64(count))
	}

	// Count tasks by status
	tasks := store.GetTasks("", "")
	statusCount := make(map[string]int)
	for _, task := range tasks {
		statusCount[task.Status]++
	}

	for _, status := range []string{"pending", "in-progress", "completed"} {
		tasksTotal.WithLabelValues(status).Set(float64(statusCount[status]))
	}
}

// UpdateCacheMetrics updates cache-related metrics
func UpdateCacheMetrics(c *cache.Cache) {
	if c == nil {
		return
	}

	stats := c.GetStats()
	cacheHitsTotal.Add(float64(stats.Hits))
	cacheMissesTotal.Add(float64(stats.Misses))
	cacheEvictionsTotal.Add(float64(stats.Evictions))
	cacheSize.Set(float64(c.Size()))
}

// RecordDataStoreOperation records datastore operation metrics
func RecordDataStoreOperation(operation string, duration time.Duration, err error) {
	status := "success"
	if err != nil {
		status = "error"
		errorsTotal.WithLabelValues("datastore", operation).Inc()
	}

	dataStoreOperationsTotal.WithLabelValues(operation, status).Inc()
	dataStoreOperationDuration.WithLabelValues(operation).Observe(duration.Seconds())
}

// RecordPersistenceSave records persistence save operation
func RecordPersistenceSave(err error) {
	status := "success"
	if err != nil {
		status = "error"
		errorsTotal.WithLabelValues("persistence", "save").Inc()
	}

	persistenceSavesTotal.WithLabelValues(status).Inc()

	if err == nil {
		persistenceLastSaveTimestamp.Set(float64(time.Now().Unix()))
	}
}

// RecordPersistenceLoad records persistence load operation
func RecordPersistenceLoad(err error) {
	status := "success"
	if err != nil {
		status = "error"
		errorsTotal.WithLabelValues("persistence", "load").Inc()
	}

	persistenceLoadsTotal.WithLabelValues(status).Inc()
}

// ============================================================================
// METRICS HTTP HANDLER
// ============================================================================

// Handler returns the Prometheus metrics HTTP handler
func Handler() http.Handler {
	return promhttp.Handler()
}

// ============================================================================
// PERIODIC METRICS UPDATER
// ============================================================================

// StartUpdater starts a goroutine that periodically updates metrics
func StartUpdater(store DataStore, c *cache.Cache, interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			UpdateBusinessMetrics(store)
			if c != nil {
				UpdateCacheMetrics(c)
			}
		}
	}()
}
