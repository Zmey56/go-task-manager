// Package middleware provides HTTP middleware for logging, CORS, and request handling.
package middleware

import (
	"log"
	"net/http"
	"time"
)

// ============================================================================
// REQUEST LOGGING MIDDLEWARE
// ============================================================================

// Logging creates a middleware that logs all HTTP requests
func Logging(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Wrap the ResponseWriter to capture status code and response size
		wrapped := &responseWriter{
			ResponseWriter: w,
			statusCode:     200, // Default to 200 if not explicitly set
		}

		// Call the next handler
		next.ServeHTTP(wrapped, r)

		// Calculate duration
		duration := time.Since(start)

		// Log the request with structured format
		log.Printf("method=%s path=%s status=%d duration=%v size=%d remote=%s",
			r.Method,
			r.URL.Path,
			wrapped.statusCode,
			duration,
			wrapped.size,
			getClientIP(r),
		)
	})
}

// ============================================================================
// RESPONSE WRITER WRAPPER
// ============================================================================

// responseWriter wraps http.ResponseWriter to capture status code and response size
type responseWriter struct {
	http.ResponseWriter
	statusCode int
	size       int
}

// WriteHeader captures the status code
func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// Write captures the response size and delegates to the original writer
func (rw *responseWriter) Write(data []byte) (int, error) {
	n, err := rw.ResponseWriter.Write(data)
	rw.size += n
	return n, err
}

// ============================================================================
// ENHANCED LOGGING MIDDLEWARE
// ============================================================================

// LoggingConfig holds configuration for logging middleware
type LoggingConfig struct {
	LogLevel        string
	LogRequestBody  bool
	LogResponseBody bool
	MaxBodySize     int64
	SkipPaths       []string
}

// DefaultLoggingConfig returns sensible default configuration
func DefaultLoggingConfig() LoggingConfig {
	return LoggingConfig{
		LogLevel:        "INFO",
		LogRequestBody:  false, // Disabled by default for security
		LogResponseBody: false, // Disabled by default for performance
		MaxBodySize:     1024,  // 1KB max for body logging
		SkipPaths:       []string{"/health"}, // Skip health checks by default
	}
}

// EnhancedLogging creates configurable logging middleware
func EnhancedLogging(config LoggingConfig) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Skip logging for configured paths
			if shouldSkipLogging(r.URL.Path, config.SkipPaths) {
				next.ServeHTTP(w, r)
				return
			}

			start := time.Now()

			// Enhanced response writer with more features
			wrapped := &enhancedResponseWriter{
				ResponseWriter: w,
				statusCode:     200,
				size:           0,
			}

			// Call the next handler
			next.ServeHTTP(wrapped, r)

			// Calculate metrics
			duration := time.Since(start)

			// Enhanced logging with more details
			log.Printf("timestamp=%s method=%s path=%s status=%d duration=%v size=%d remote=%s user_agent=%q referer=%q",
				start.Format(time.RFC3339),
				r.Method,
				r.URL.Path,
				wrapped.statusCode,
				duration,
				wrapped.size,
				getClientIP(r),
				truncate(r.UserAgent(), 100),
				truncate(r.Referer(), 100),
			)
		})
	}
}

// enhancedResponseWriter extends responseWriter with additional features
type enhancedResponseWriter struct {
	http.ResponseWriter
	statusCode int
	size       int
}

func (rw *enhancedResponseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *enhancedResponseWriter) Write(data []byte) (int, error) {
	n, err := rw.ResponseWriter.Write(data)
	rw.size += n
	return n, err
}

// ============================================================================
// ERROR LOGGING MIDDLEWARE
// ============================================================================

// ErrorLogging logs errors with additional context
func ErrorLogging(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wrapped := &errorCapturingWriter{
			ResponseWriter: w,
			statusCode:     200,
		}

		next.ServeHTTP(wrapped, r)

		// Log errors with additional context
		if wrapped.statusCode >= 400 {
			level := "WARN"
			if wrapped.statusCode >= 500 {
				level = "ERROR"
			}

			log.Printf("level=%s method=%s path=%s status=%d remote=%s error_type=%s",
				level,
				r.Method,
				r.URL.Path,
				wrapped.statusCode,
				getClientIP(r),
				getErrorType(wrapped.statusCode),
			)
		}
	})
}

// errorCapturingWriter captures response status for error logging
type errorCapturingWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *errorCapturingWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// ============================================================================
// HELPER FUNCTIONS
// ============================================================================

// getClientIP extracts the real client IP from request headers
func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header first (most common)
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return xff
	}

	// Check X-Real-Ip header
	if xri := r.Header.Get("X-Real-Ip"); xri != "" {
		return xri
	}

	// Fall back to RemoteAddr
	return r.RemoteAddr
}

// shouldSkipLogging checks if the path should be skipped from logging
func shouldSkipLogging(path string, skipPaths []string) bool {
	for _, skipPath := range skipPaths {
		if path == skipPath {
			return true
		}
	}
	return false
}

// truncate limits string length for cleaner logs
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// getErrorType returns human-readable error type based on status code
func getErrorType(statusCode int) string {
	switch {
	case statusCode >= 500:
		return "server_error"
	case statusCode >= 400:
		return "client_error"
	case statusCode >= 300:
		return "redirect"
	default:
		return "success"
	}
}

// ============================================================================
// CORS MIDDLEWARE
// ============================================================================

// CORS adds CORS headers to responses
func CORS(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Set CORS headers
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Max-Age", "86400") // 24 hours

		// Handle preflight requests
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// ============================================================================
// MIDDLEWARE CHAINING HELPER
// ============================================================================

// Chain combines multiple middlewares into one
func Chain(middlewares ...func(http.HandlerFunc) http.HandlerFunc) func(http.HandlerFunc) http.HandlerFunc {
	return func(final http.HandlerFunc) http.HandlerFunc {
		for i := len(middlewares) - 1; i >= 0; i-- {
			final = middlewares[i](final)
		}
		return final
	}
}

// ============================================================================
// REQUEST ID MIDDLEWARE
// ============================================================================

// RequestID adds unique request ID to context and logs
func RequestID(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Generate or extract request ID
		requestID := r.Header.Get("X-Request-ID")
		if requestID == "" {
			requestID = generateRequestID()
		}

		// Add to response header
		w.Header().Set("X-Request-ID", requestID)

		next.ServeHTTP(w, r)
	})
}

// generateRequestID creates a simple request ID (in production use UUID)
func generateRequestID() string {
	return time.Now().Format("20060102-150405") + "-" + generateRandomString(6)
}

// generateRandomString creates a simple random string (in production use crypto/rand)
func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	result := make([]byte, length)
	for i := range result {
		result[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(result)
}

// ============================================================================
// METRICS MIDDLEWARE (for custom metrics collection)
// ============================================================================

// RequestMetrics holds request metrics
type RequestMetrics struct {
	TotalRequests    int64
	TotalErrors      int64
	TotalDuration    time.Duration
	StatusCodeCounts map[int]int64
}

// Metrics collects basic request metrics
func Metrics(metrics *RequestMetrics) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			wrapped := &metricsResponseWriter{
				ResponseWriter: w,
				statusCode:     200,
			}

			next.ServeHTTP(wrapped, r)

			duration := time.Since(start)

			// Update metrics (in production, use atomic operations or mutex)
			metrics.TotalRequests++
			metrics.TotalDuration += duration

			if wrapped.statusCode >= 400 {
				metrics.TotalErrors++
			}

			if metrics.StatusCodeCounts == nil {
				metrics.StatusCodeCounts = make(map[int]int64)
			}
			metrics.StatusCodeCounts[wrapped.statusCode]++
		})
	}
}

// metricsResponseWriter wraps http.ResponseWriter to capture metrics
type metricsResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (mrw *metricsResponseWriter) WriteHeader(code int) {
	mrw.statusCode = code
	mrw.ResponseWriter.WriteHeader(code)
}
