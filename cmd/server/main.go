// Package main implements a RESTful API server for task management.
//
// The server provides endpoints for managing users and tasks with features including:
//   - User management (create, read)
//   - Task management (create, read, update with filtering)
//   - Statistics and health checks
//   - In-memory caching with TTL
//   - File-based persistence with automatic backups
//   - Request logging middleware
//
// Environment Variables:
//
//	PORT - Server port (default: 8080)
//	DATA_FILE - Path to data persistence file (default: data.json)
//
// Example:
//
//	PORT=3000 DATA_FILE=/path/to/data.json go run ./cmd/server
package main

import (
	"log"
	"os"
	"time"

	"github.com/Zmey56/go-task-manager/internal/cache"
	"github.com/Zmey56/go-task-manager/internal/logger"
	"github.com/Zmey56/go-task-manager/internal/metrics"
	"github.com/Zmey56/go-task-manager/internal/server"
	"github.com/Zmey56/go-task-manager/internal/store"
)

const (
	// defaultPort is the default HTTP server port
	defaultPort = "8080"

	// defaultDataFile is the default file path for data persistence
	defaultDataFile = "data.json"
)

// main is the application entry point.
// It initializes the cache, sets up data persistence, loads existing data,
// and starts the HTTP server.
func main() {
	// Get environment
	env := os.Getenv("ENV")
	if env == "" {
		env = "development"
	}

	// Initialize logger
	logger.Init(env)
	logger.Logger.Info().Msg("Starting Task Manager API")

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	// Get data file path from environment or use default
	dataFile := os.Getenv("DATA_FILE")
	if dataFile == "" {
		dataFile = defaultDataFile
	}

	// Log startup configuration
	logger.Startup(port, map[string]interface{}{
		"environment": env,
		"data_file":   dataFile,
		"cache_ttl":   cache.DefaultCacheTTL.String(),
	})

	// Initialize cache
	log.Println("Initializing cache...")
	cache.Initialize(cache.DefaultCacheTTL)
	appCache := cache.Get()
	logger.Logger.Info().Dur("ttl", cache.DefaultCacheTTL).Msg("Cache initialized")

	// Initialize data store
	log.Println("Initializing data store...")
	dataStore := store.New()

	// Initialize persistence
	log.Println("Initializing data persistence...")
	dataStore.InitializePersistence(dataFile)

	// Try to load data from file
	if err := dataStore.LoadFromFile(); err != nil {
		log.Printf("Warning: failed to load data from file: %v", err)
		log.Println("Using default in-memory data")
		logger.Error(err, "Failed to load data from file - using default in-memory data")
	} else {
		log.Printf("Data loaded successfully from %s", dataFile)
		logger.Logger.Info().Str("file", dataFile).Msg("Data loaded successfully")
	}

	// Start metrics updater in background
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			metrics.UpdateBusinessMetrics(dataStore)
			metrics.UpdateCacheMetrics(appCache)
		}
	}()
	logger.Logger.Info().Msg("Metrics updater started (30s interval)")

	// Create and start server
	srv := server.New(dataStore, appCache)
	srv.Start(port)
}
