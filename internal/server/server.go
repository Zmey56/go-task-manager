// Package server provides the HTTP server implementation.
package server

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/Zmey56/go-task-manager/internal/cache"
	"github.com/Zmey56/go-task-manager/internal/handlers"
	"github.com/Zmey56/go-task-manager/internal/health"
	"github.com/Zmey56/go-task-manager/internal/logger"
	"github.com/Zmey56/go-task-manager/internal/metrics"
	"github.com/Zmey56/go-task-manager/internal/middleware"
	"github.com/Zmey56/go-task-manager/internal/models"
	"github.com/Zmey56/go-task-manager/internal/persistence"
)

const (
	// DefaultPort is the default HTTP server port
	DefaultPort = "8080"
)

// DataStore defines the interface for accessing data
type DataStore interface {
	GetUsers() []models.User
	GetUserByID(id int) *models.User
	GetTasks(status, userID string) []models.Task
	GetTaskByID(id int) *models.Task
	GetStats() models.StatsResponse
	GetNextUserID() int
	GetNextTaskID() int
	AddUser(user models.User) (*models.User, error)
	AddTask(task models.Task) (*models.Task, error)
	UpdateTask(id int, updateReq models.UpdateTaskRequest) (*models.Task, error)
	GetPersistenceManager() *persistence.Manager
}

// Server represents the HTTP server
type Server struct {
	dataStore     DataStore
	cache         *cache.Cache
	handlers      *handlers.Handlers
	healthService *health.Service
}

// New creates a new Server instance
func New(dataStore DataStore, c *cache.Cache) *Server {
	// Get environment for health service
	env := os.Getenv("ENV")
	if env == "" {
		env = "development"
	}

	// Create health service
	healthService := health.NewService("1.0.0", "task-manager-api", env)

	// Register health checkers
	healthService.RegisterChecker(health.NewDataStoreChecker(dataStore))
	healthService.RegisterChecker(health.NewCacheChecker(c))

	// Register persistence checker if available
	if pm := dataStore.GetPersistenceManager(); pm != nil {
		healthService.RegisterChecker(health.NewPersistenceChecker(pm))
	}

	// Set metadata
	healthService.SetMetadata("cache_ttl", c.TTL().String())

	return &Server{
		dataStore:     dataStore,
		cache:         c,
		handlers:      handlers.New(dataStore, c),
		healthService: healthService,
	}
}

// SetupRoutes sets up all HTTP routes
func (s *Server) SetupRoutes() {
	// Apply logging and metrics middleware to all routes
	// PrometheusMiddleware wraps LoggingMiddleware for complete observability

	// Health check endpoints (advanced)
	http.HandleFunc("/health", metrics.PrometheusMiddleware(middleware.Logging(s.healthService.Handler())))
	http.HandleFunc("/livez", s.healthService.LivenessHandler())   // Kubernetes liveness probe
	http.HandleFunc("/readyz", s.healthService.ReadinessHandler()) // Kubernetes readiness probe

	// Legacy health endpoint for backward compatibility
	http.HandleFunc("/health/simple", metrics.PrometheusMiddleware(middleware.Logging(s.handleHealthSimple)))

	// API routes
	http.HandleFunc("/api/users", metrics.PrometheusMiddleware(middleware.Logging(s.handleUsers)))
	http.HandleFunc("/api/users/", metrics.PrometheusMiddleware(middleware.Logging(s.handleUserByID)))
	http.HandleFunc("/api/tasks", metrics.PrometheusMiddleware(middleware.Logging(s.handleTasks)))
	http.HandleFunc("/api/tasks/", metrics.PrometheusMiddleware(middleware.Logging(s.handleTaskByID)))
	http.HandleFunc("/api/stats", metrics.PrometheusMiddleware(middleware.Logging(s.handleStats)))
	http.HandleFunc("/api/cache/stats", metrics.PrometheusMiddleware(middleware.Logging(s.handleCacheStats)))

	// Prometheus metrics endpoint (no middleware needed for metrics)
	http.Handle("/metrics", metrics.Handler())
}

// handleHealthSimple provides a simplified health check for backward compatibility
func (s *Server) handleHealthSimple(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get cache stats
	cacheStats := s.cache.GetStats()

	// Calculate hit rate
	totalRequests := cacheStats.Hits + cacheStats.Misses
	hitRate := 0.0
	if totalRequests > 0 {
		hitRate = float64(cacheStats.Hits) / float64(totalRequests) * 100
	}

	// Get data store stats
	dataStats := s.dataStore.GetStats()

	// Build simple health response
	response := map[string]interface{}{
		"status":  "ok",
		"message": "Go backend is running",
		"cache": map[string]interface{}{
			"hits":      cacheStats.Hits,
			"misses":    cacheStats.Misses,
			"evictions": cacheStats.Evictions,
			"hit_rate":  hitRate,
		},
		"data": map[string]interface{}{
			"users":       dataStats.Users.Total,
			"tasks":       dataStats.Tasks.Total,
			"tasks_todo":  dataStats.Tasks.Pending,
			"tasks_doing": dataStats.Tasks.InProgress,
			"tasks_done":  dataStats.Tasks.Completed,
		},
		"persistence": map[string]interface{}{
			"enabled": s.dataStore.GetPersistenceManager() != nil,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(response)
}

func (s *Server) handleUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	switch r.Method {
	case http.MethodGet:
		// Try to get from cache first
		var response models.UsersResponse

		if s.cache.GetJSON(cache.KeyUsers, &response) {
			// Cache hit - return cached data
			json.NewEncoder(w).Encode(response)
			return
		}

		// Cache miss - get from data store
		users := s.dataStore.GetUsers()
		response = models.UsersResponse{
			Users: users,
			Count: len(users),
		}

		// Store in cache
		s.cache.SetJSON(cache.KeyUsers, response)

		json.NewEncoder(w).Encode(response)
	case http.MethodPost:
		// Delegate to the handlers
		s.handlers.CreateUser(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleUserByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract ID from path
	path := strings.TrimPrefix(r.URL.Path, "/api/users/")
	id, err := strconv.Atoi(path)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	user := s.dataStore.GetUserByID(id)
	if user == nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(user)
}

func (s *Server) handleTasks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	switch r.Method {
	case http.MethodGet:
		status := r.URL.Query().Get("status")
		userID := r.URL.Query().Get("userId")

		// Try to get from cache first
		cacheKey := cache.BuildTasksCacheKey(status, userID)
		var response models.TasksResponse

		if s.cache.GetJSON(cacheKey, &response) {
			// Cache hit - return cached data
			json.NewEncoder(w).Encode(response)
			return
		}

		// Cache miss - get from data store
		tasks := s.dataStore.GetTasks(status, userID)
		response = models.TasksResponse{
			Tasks: tasks,
			Count: len(tasks),
		}

		// Store in cache
		s.cache.SetJSON(cacheKey, response)

		json.NewEncoder(w).Encode(response)
	case http.MethodPost:
		// Delegate to the handlers
		s.handlers.CreateTask(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	stats := s.dataStore.GetStats()

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(stats)
}

func (s *Server) handleCacheStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	stats := s.cache.GetStatsResponse()

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(stats)
}

// handleTaskByID handles PUT /api/tasks/:id for task updates
func (s *Server) handleTaskByID(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPut:
		// Delegate to the update task handler
		s.handlers.UpdateTask(w, r)
	default:
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		handlers.WriteErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed", "METHOD_NOT_ALLOWED")
	}
}

// Start starts the HTTP server
func (s *Server) Start(port string) {
	s.SetupRoutes()

	if port == "" {
		port = DefaultPort
	}

	log.Printf("Go backend server starting on http://localhost:%s", port)
	log.Printf("Serving data directly from Go backend")

	logger.Logger.Info().
		Str("port", port).
		Str("metrics_endpoint", "http://localhost:"+port+"/metrics").
		Msg("Server started successfully")

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
		logger.Fatal(err, "Server failed to start")
	}
}
