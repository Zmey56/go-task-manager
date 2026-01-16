// Package logger provides structured logging utilities for the application.
package logger

import (
	"context"
	"net/http"
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// Logger is a global logger instance
var Logger zerolog.Logger

// Init initializes the global logger based on environment
func Init(env string) {
	// Configure based on environment
	if env == "development" || env == "dev" {
		// Pretty console output for development
		log.Logger = log.Output(zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: time.RFC3339,
		})
	} else {
		// JSON output for production
		zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	}

	// Set global log level
	zerolog.SetGlobalLevel(zerolog.InfoLevel)

	Logger = log.Logger
	Logger.Info().
		Str("environment", env).
		Msg("Logger initialized")
}

// Info logs an informational message
func Info(msg string) *zerolog.Event {
	return Logger.Info().Str("msg", msg)
}

// Error logs an error message
func Error(err error, msg string) *zerolog.Event {
	return Logger.Error().Err(err).Str("msg", msg)
}

// Warn logs a warning message
func Warn(msg string) *zerolog.Event {
	return Logger.Warn().Str("msg", msg)
}

// Debug logs a debug message
func Debug(msg string) *zerolog.Event {
	return Logger.Debug().Str("msg", msg)
}

// Fatal logs a fatal message and exits
func Fatal(err error, msg string) {
	Logger.Fatal().Err(err).Str("msg", msg).Msg("")
}

// RequestLog holds HTTP request log details
type RequestLog struct {
	Method       string
	Path         string
	RemoteAddr   string
	UserAgent    string
	StatusCode   int
	Duration     time.Duration
	BytesWritten int
}

// LogRequest logs an HTTP request with all details
func LogRequest(rl RequestLog) {
	event := Logger.Info().
		Str("method", rl.Method).
		Str("path", rl.Path).
		Str("remote_addr", rl.RemoteAddr).
		Str("user_agent", rl.UserAgent).
		Int("status_code", rl.StatusCode).
		Dur("duration_ms", rl.Duration).
		Int("bytes_written", rl.BytesWritten)

	// Color-code by status
	if rl.StatusCode >= 500 {
		event = Logger.Error().
			Str("method", rl.Method).
			Str("path", rl.Path).
			Str("remote_addr", rl.RemoteAddr).
			Int("status_code", rl.StatusCode).
			Dur("duration_ms", rl.Duration)
	} else if rl.StatusCode >= 400 {
		event = Logger.Warn().
			Str("method", rl.Method).
			Str("path", rl.Path).
			Str("remote_addr", rl.RemoteAddr).
			Int("status_code", rl.StatusCode).
			Dur("duration_ms", rl.Duration)
	}

	event.Msg("HTTP request")
}

// DataStoreOperation logs datastore operations
func DataStoreOperation(operation string, entityType string, entityID string, duration time.Duration, err error) {
	event := Logger.Info().
		Str("operation", operation).
		Str("entity_type", entityType).
		Str("entity_id", entityID).
		Dur("duration_ms", duration)

	if err != nil {
		event = Logger.Error().
			Err(err).
			Str("operation", operation).
			Str("entity_type", entityType).
			Str("entity_id", entityID).
			Dur("duration_ms", duration)
	}

	event.Msg("DataStore operation")
}

// CacheOperation logs cache operations
func CacheOperation(operation string, key string, hit bool) {
	Logger.Debug().
		Str("operation", operation).
		Str("key", key).
		Bool("hit", hit).
		Msg("Cache operation")
}

// PersistenceOperation logs persistence operations
func PersistenceOperation(operation string, duration time.Duration, err error) {
	event := Logger.Info().
		Str("operation", operation).
		Dur("duration_ms", duration)

	if err != nil {
		event = Logger.Error().
			Err(err).
			Str("operation", operation).
			Dur("duration_ms", duration)
	}

	event.Msg("Persistence operation")
}

// ValidationError logs validation errors with details
func ValidationError(entityType string, entityID string, validationErrors []string) {
	Logger.Warn().
		Str("entity_type", entityType).
		Str("entity_id", entityID).
		Strs("validation_errors", validationErrors).
		Msg("Validation failed")
}

// Startup logs application startup information
func Startup(port string, config map[string]interface{}) {
	Logger.Info().
		Str("port", port).
		Interface("config", config).
		Msg("Server starting")
}

// Shutdown logs application shutdown information
func Shutdown(reason string) {
	Logger.Info().
		Str("reason", reason).
		Msg("Server shutting down")
}

// Panic recovers from panics and logs them
func Panic(r interface{}) {
	Logger.Error().
		Interface("panic", r).
		Msg("Panic recovered")
}

// ResponseWriter wraps http.ResponseWriter to capture status code and bytes written
type ResponseWriter struct {
	http.ResponseWriter
	StatusCode   int
	BytesWritten int
}

// WriteHeader captures the status code
func (lrw *ResponseWriter) WriteHeader(statusCode int) {
	lrw.StatusCode = statusCode
	lrw.ResponseWriter.WriteHeader(statusCode)
}

// Write captures the bytes written
func (lrw *ResponseWriter) Write(b []byte) (int, error) {
	n, err := lrw.ResponseWriter.Write(b)
	lrw.BytesWritten += n
	return n, err
}

// StructuredLoggingMiddleware is a middleware that logs HTTP requests with structured logging
func StructuredLoggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Create a custom response writer to capture status code and bytes written
		lrw := &ResponseWriter{
			ResponseWriter: w,
			StatusCode:     http.StatusOK,
			BytesWritten:   0,
		}

		// Call the next handler
		next.ServeHTTP(lrw, r)

		// Log the request
		duration := time.Since(start)
		LogRequest(RequestLog{
			Method:       r.Method,
			Path:         r.URL.Path,
			RemoteAddr:   r.RemoteAddr,
			UserAgent:    r.UserAgent(),
			StatusCode:   lrw.StatusCode,
			Duration:     duration,
			BytesWritten: lrw.BytesWritten,
		})
	}
}

// WithContext adds logger to context
func WithContext(ctx context.Context) context.Context {
	return Logger.WithContext(ctx)
}

// FromContext retrieves logger from context
func FromContext(ctx context.Context) *zerolog.Logger {
	return zerolog.Ctx(ctx)
}

// UserOperation logs user-related operations
func UserOperation(operation string, userID string, email string, role string, err error) {
	event := Logger.Info().
		Str("operation", operation).
		Str("user_id", userID).
		Str("email", email).
		Str("role", role)

	if err != nil {
		event = Logger.Error().
			Err(err).
			Str("operation", operation).
			Str("user_id", userID).
			Str("email", email).
			Str("role", role)
	}

	event.Msg("User operation")
}

// TaskOperation logs task-related operations
func TaskOperation(operation string, taskID string, userID string, status string, err error) {
	event := Logger.Info().
		Str("operation", operation).
		Str("task_id", taskID).
		Str("user_id", userID).
		Str("status", status)

	if err != nil {
		event = Logger.Error().
			Err(err).
			Str("operation", operation).
			Str("task_id", taskID).
			Str("user_id", userID).
			Str("status", status)
	}

	event.Msg("Task operation")
}
