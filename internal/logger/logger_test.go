// Package logger provides structured logging utilities for the application.
package logger

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog"
)

// TestInit tests logger initialization for different environments
func TestInit(t *testing.T) {
	tests := []struct {
		name        string
		environment string
	}{
		{
			name:        "development environment",
			environment: "development",
		},
		{
			name:        "dev environment (shorthand)",
			environment: "dev",
		},
		{
			name:        "production environment",
			environment: "production",
		},
		{
			name:        "empty environment defaults to production",
			environment: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Initialize logger with environment
			Init(tt.environment)

			// Verify Logger is properly initialized by checking it's not zero value
			// The global log level is set via zerolog.SetGlobalLevel, not on the logger instance
			globalLevel := zerolog.GlobalLevel()
			if globalLevel != zerolog.InfoLevel {
				t.Errorf("expected global log level InfoLevel, got %v", globalLevel)
			}
		})
	}
}

// TestLogFunctions tests basic logging functions
func TestLogFunctions(t *testing.T) {
	// Initialize logger
	Init("development")

	t.Run("Info", func(t *testing.T) {
		event := Info("test info message")
		if event == nil {
			t.Error("Info should return a non-nil event")
		}
	})

	t.Run("Error", func(t *testing.T) {
		testErr := errors.New("test error")
		event := Error(testErr, "test error message")
		if event == nil {
			t.Error("Error should return a non-nil event")
		}
	})

	t.Run("Warn", func(t *testing.T) {
		event := Warn("test warning message")
		if event == nil {
			t.Error("Warn should return a non-nil event")
		}
	})

	t.Run("Debug", func(t *testing.T) {
		// Note: Debug logs may return a disabled event when log level is INFO
		// This is expected behavior - we just test that the function doesn't panic
		Debug("test debug message")
		// If we get here without panic, the test passes
	})
}

// TestRequestLog tests HTTP request logging
func TestRequestLog(t *testing.T) {
	// Capture log output
	var buf bytes.Buffer
	Logger = zerolog.New(&buf)

	tests := []struct {
		name       string
		log        RequestLog
		expectWarn bool
		expectErr  bool
	}{
		{
			name: "successful request (200)",
			log: RequestLog{
				Method:       "GET",
				Path:         "/api/users",
				RemoteAddr:   "127.0.0.1:8080",
				UserAgent:    "test-agent",
				StatusCode:   200,
				Duration:     time.Millisecond * 50,
				BytesWritten: 100,
			},
			expectWarn: false,
			expectErr:  false,
		},
		{
			name: "client error (404)",
			log: RequestLog{
				Method:       "GET",
				Path:         "/api/users/999",
				RemoteAddr:   "127.0.0.1:8080",
				UserAgent:    "test-agent",
				StatusCode:   404,
				Duration:     time.Millisecond * 10,
				BytesWritten: 50,
			},
			expectWarn: true,
			expectErr:  false,
		},
		{
			name: "server error (500)",
			log: RequestLog{
				Method:       "POST",
				Path:         "/api/tasks",
				RemoteAddr:   "127.0.0.1:8080",
				UserAgent:    "test-agent",
				StatusCode:   500,
				Duration:     time.Millisecond * 100,
				BytesWritten: 200,
			},
			expectWarn: false,
			expectErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf.Reset()
			LogRequest(tt.log)

			output := buf.String()

			// Verify method is logged
			if !strings.Contains(output, tt.log.Method) {
				t.Errorf("expected method %s in log output", tt.log.Method)
			}

			// Verify path is logged
			if !strings.Contains(output, tt.log.Path) {
				t.Errorf("expected path %s in log output", tt.log.Path)
			}
		})
	}
}

// TestDataStoreOperation tests data store operation logging
func TestDataStoreOperation(t *testing.T) {
	var buf bytes.Buffer
	Logger = zerolog.New(&buf)

	tests := []struct {
		name       string
		operation  string
		entityType string
		entityID   string
		duration   time.Duration
		err        error
	}{
		{
			name:       "successful create operation",
			operation:  "create",
			entityType: "user",
			entityID:   "1",
			duration:   time.Millisecond * 5,
			err:        nil,
		},
		{
			name:       "failed update operation",
			operation:  "update",
			entityType: "task",
			entityID:   "2",
			duration:   time.Millisecond * 10,
			err:        errors.New("update failed"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf.Reset()
			DataStoreOperation(tt.operation, tt.entityType, tt.entityID, tt.duration, tt.err)

			output := buf.String()
			if !strings.Contains(output, tt.operation) {
				t.Errorf("expected operation %s in log output", tt.operation)
			}
		})
	}
}

// TestCacheOperation tests cache operation logging
func TestCacheOperation(t *testing.T) {
	var buf bytes.Buffer
	// CacheOperation uses Debug level, so we need to set global level to Debug
	originalLevel := zerolog.GlobalLevel()
	zerolog.SetGlobalLevel(zerolog.DebugLevel)
	Logger = zerolog.New(&buf).Level(zerolog.DebugLevel)
	defer zerolog.SetGlobalLevel(originalLevel)

	tests := []struct {
		name      string
		operation string
		key       string
		hit       bool
	}{
		{
			name:      "cache hit",
			operation: "get",
			key:       "users:all",
			hit:       true,
		},
		{
			name:      "cache miss",
			operation: "get",
			key:       "tasks:status:pending",
			hit:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf.Reset()
			CacheOperation(tt.operation, tt.key, tt.hit)

			output := buf.String()
			if !strings.Contains(output, tt.key) {
				t.Errorf("expected key %s in log output, got: %s", tt.key, output)
			}
		})
	}
}

// TestPersistenceOperation tests persistence operation logging
func TestPersistenceOperation(t *testing.T) {
	var buf bytes.Buffer
	Logger = zerolog.New(&buf)

	tests := []struct {
		name      string
		operation string
		duration  time.Duration
		err       error
	}{
		{
			name:      "successful save",
			operation: "save",
			duration:  time.Millisecond * 20,
			err:       nil,
		},
		{
			name:      "failed load",
			operation: "load",
			duration:  time.Millisecond * 5,
			err:       errors.New("file not found"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf.Reset()
			PersistenceOperation(tt.operation, tt.duration, tt.err)

			output := buf.String()
			if !strings.Contains(output, tt.operation) {
				t.Errorf("expected operation %s in log output", tt.operation)
			}
		})
	}
}

// TestValidationError tests validation error logging
func TestValidationError(t *testing.T) {
	var buf bytes.Buffer
	Logger = zerolog.New(&buf)

	ValidationError("user", "1", []string{"invalid email", "name too short"})

	output := buf.String()
	if !strings.Contains(output, "user") {
		t.Error("expected entity type in log output")
	}
}

// TestStartupShutdown tests startup and shutdown logging
func TestStartupShutdown(t *testing.T) {
	var buf bytes.Buffer
	Logger = zerolog.New(&buf)

	t.Run("Startup", func(t *testing.T) {
		buf.Reset()
		config := map[string]interface{}{
			"cache_ttl": "5m",
			"data_file": "data.json",
		}
		Startup("8080", config)

		output := buf.String()
		if !strings.Contains(output, "8080") {
			t.Error("expected port in startup log")
		}
	})

	t.Run("Shutdown", func(t *testing.T) {
		buf.Reset()
		Shutdown("SIGTERM received")

		output := buf.String()
		if !strings.Contains(output, "SIGTERM") {
			t.Error("expected reason in shutdown log")
		}
	})
}

// TestPanic tests panic logging
func TestPanic(t *testing.T) {
	var buf bytes.Buffer
	Logger = zerolog.New(&buf)

	Panic("test panic message")

	output := buf.String()
	if !strings.Contains(output, "panic") {
		t.Error("expected panic in log output")
	}
}

// TestResponseWriter tests the custom response writer
func TestResponseWriter(t *testing.T) {
	t.Run("WriteHeader", func(t *testing.T) {
		rec := httptest.NewRecorder()
		rw := &ResponseWriter{
			ResponseWriter: rec,
			StatusCode:     200,
		}

		rw.WriteHeader(404)

		if rw.StatusCode != 404 {
			t.Errorf("expected status code 404, got %d", rw.StatusCode)
		}
		if rec.Code != 404 {
			t.Errorf("expected underlying recorder code 404, got %d", rec.Code)
		}
	})

	t.Run("Write", func(t *testing.T) {
		rec := httptest.NewRecorder()
		rw := &ResponseWriter{
			ResponseWriter: rec,
			StatusCode:     200,
		}

		data := []byte("test response body")
		n, err := rw.Write(data)

		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if n != len(data) {
			t.Errorf("expected %d bytes written, got %d", len(data), n)
		}
		if rw.BytesWritten != len(data) {
			t.Errorf("expected BytesWritten %d, got %d", len(data), rw.BytesWritten)
		}
	})
}

// TestStructuredLoggingMiddleware tests the logging middleware
func TestStructuredLoggingMiddleware(t *testing.T) {
	var buf bytes.Buffer
	Logger = zerolog.New(&buf)

	handler := func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}

	wrappedHandler := StructuredLoggingMiddleware(handler)

	req := httptest.NewRequest("GET", "/api/users", nil)
	rec := httptest.NewRecorder()

	wrappedHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status code 200, got %d", rec.Code)
	}

	output := buf.String()
	if !strings.Contains(output, "GET") {
		t.Error("expected GET method in log output")
	}
	if !strings.Contains(output, "/api/users") {
		t.Error("expected path in log output")
	}
}

// TestContextFunctions tests context-based logger functions
func TestContextFunctions(t *testing.T) {
	Init("development")

	t.Run("WithContext", func(t *testing.T) {
		ctx := context.Background()
		newCtx := WithContext(ctx)

		if newCtx == nil {
			t.Error("WithContext should return a non-nil context")
		}
	})

	t.Run("FromContext", func(t *testing.T) {
		ctx := Logger.WithContext(context.Background())
		logger := FromContext(ctx)

		if logger == nil {
			t.Error("FromContext should return a non-nil logger")
		}
	})
}

// TestUserOperation tests user operation logging
func TestUserOperation(t *testing.T) {
	var buf bytes.Buffer
	Logger = zerolog.New(&buf)

	tests := []struct {
		name      string
		operation string
		userID    string
		email     string
		role      string
		err       error
	}{
		{
			name:      "successful user creation",
			operation: "create",
			userID:    "1",
			email:     "test@example.com",
			role:      "developer",
			err:       nil,
		},
		{
			name:      "failed user update",
			operation: "update",
			userID:    "2",
			email:     "fail@example.com",
			role:      "admin",
			err:       errors.New("user not found"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf.Reset()
			UserOperation(tt.operation, tt.userID, tt.email, tt.role, tt.err)

			output := buf.String()
			if !strings.Contains(output, tt.operation) {
				t.Errorf("expected operation %s in log output", tt.operation)
			}
			if !strings.Contains(output, tt.email) {
				t.Errorf("expected email %s in log output", tt.email)
			}
		})
	}
}

// TestTaskOperation tests task operation logging
func TestTaskOperation(t *testing.T) {
	var buf bytes.Buffer
	Logger = zerolog.New(&buf)

	tests := []struct {
		name      string
		operation string
		taskID    string
		userID    string
		status    string
		err       error
	}{
		{
			name:      "successful task creation",
			operation: "create",
			taskID:    "1",
			userID:    "1",
			status:    "pending",
			err:       nil,
		},
		{
			name:      "task status update",
			operation: "update",
			taskID:    "2",
			userID:    "1",
			status:    "completed",
			err:       nil,
		},
		{
			name:      "failed task deletion",
			operation: "delete",
			taskID:    "999",
			userID:    "1",
			status:    "",
			err:       errors.New("task not found"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf.Reset()
			TaskOperation(tt.operation, tt.taskID, tt.userID, tt.status, tt.err)

			output := buf.String()
			if !strings.Contains(output, tt.operation) {
				t.Errorf("expected operation %s in log output", tt.operation)
			}
			if !strings.Contains(output, tt.taskID) {
				t.Errorf("expected task ID %s in log output", tt.taskID)
			}
		})
	}
}
