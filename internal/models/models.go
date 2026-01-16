// Package models defines all data models, request/response structures, and constants
// used throughout the application.
package models

import (
	"time"
)

// ============================================================================
// CORE DATA MODELS
// ============================================================================

// User represents a user in the system with unique ID, contact information, and role.
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

// Task represents a task in the system with status tracking and user assignment.
// Status must be one of: "pending", "in-progress", or "completed".
type Task struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"` // Must be a valid task status
	UserID int    `json:"userId"` // Must reference an existing user
}

// ============================================================================
// REQUEST MODELS (for incoming API requests)
// ============================================================================

// CreateUserRequest represents the request body for creating a new user.
// All fields are required and will be validated.
type CreateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

// ToUser converts CreateUserRequest to User model.
// The returned User will not have an ID assigned yet.
func (r *CreateUserRequest) ToUser() User {
	return User{
		Name:  r.Name,
		Email: r.Email,
		Role:  r.Role,
	}
}

// CreateTaskRequest represents the request body for creating a new task.
// All fields are required and will be validated against the data store.
type CreateTaskRequest struct {
	Title  string `json:"title"`
	Status string `json:"status"`
	UserID int    `json:"userId"`
}

// ToTask converts CreateTaskRequest to Task model.
// The returned Task will not have an ID assigned yet.
func (r *CreateTaskRequest) ToTask() Task {
	return Task{
		Title:  r.Title,
		Status: r.Status,
		UserID: r.UserID,
	}
}

// UpdateTaskRequest represents the request body for updating a task.
// All fields are optional (partial updates supported). At least one field must be provided.
type UpdateTaskRequest struct {
	Title  *string `json:"title,omitempty"`
	Status *string `json:"status,omitempty"`
	UserID *int    `json:"userId,omitempty"`
}

// HasUpdates checks if the request contains any fields to update.
// Returns true if at least one field (Title, Status, or UserID) is provided.
func (r *UpdateTaskRequest) HasUpdates() bool {
	return r.Title != nil || r.Status != nil || r.UserID != nil
}

// ApplyToTask applies the update request to an existing task.
// Only non-nil fields in the request will be applied to the task.
func (r *UpdateTaskRequest) ApplyToTask(task *Task) {
	if r.Title != nil {
		task.Title = *r.Title
	}
	if r.Status != nil {
		task.Status = *r.Status
	}
	if r.UserID != nil {
		task.UserID = *r.UserID
	}
}

// ============================================================================
// RESPONSE MODELS (for API responses)
// ============================================================================

// UsersResponse represents the response for GET /api/users endpoint.
type UsersResponse struct {
	Users []User `json:"users"`
	Count int    `json:"count"`
}

// TasksResponse represents the response for GET /api/tasks endpoint.
type TasksResponse struct {
	Tasks []Task `json:"tasks"`
	Count int    `json:"count"`
}

// StatsResponse represents the response for GET /api/stats endpoint with user and task statistics.
type StatsResponse struct {
	Users struct {
		Total int `json:"total"`
	} `json:"users"`
	Tasks struct {
		Total      int `json:"total"`
		Pending    int `json:"pending"`
		InProgress int `json:"inProgress"`
		Completed  int `json:"completed"`
	} `json:"tasks"`
}

// HealthResponse represents the response for GET /health endpoint.
type HealthResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

// EnhancedHealthResponse represents detailed health status with system metrics.
// This is available for future use.
type EnhancedHealthResponse struct {
	Status     string            `json:"status"`
	Message    string            `json:"message"`
	Version    string            `json:"version"`
	Uptime     string            `json:"uptime"`
	Timestamp  time.Time         `json:"timestamp"`
	Checks     map[string]string `json:"checks"`
	Statistics HealthStats       `json:"statistics"`
}

// HealthStats represents health and performance statistics for monitoring.
type HealthStats struct {
	TotalUsers    int     `json:"totalUsers"`
	TotalTasks    int     `json:"totalTasks"`
	RequestCount  int64   `json:"requestCount"`
	ErrorCount    int64   `json:"errorCount"`
	AverageUptime float64 `json:"averageResponseTime"`
}

// ============================================================================
// ERROR MODELS
// ============================================================================

// ErrorResponse represents a standardized error response for API errors.
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    string `json:"code,omitempty"`
	Details string `json:"details,omitempty"`
	Path    string `json:"path,omitempty"`
}

// ValidationErrorResponse represents validation errors with field-specific details.
// Each field contains the specific validation error message.
type ValidationErrorResponse struct {
	Error  string            `json:"error"`
	Code   string            `json:"code"`
	Fields map[string]string `json:"fields"`
}

// ============================================================================
// CONSTANTS
// ============================================================================

// Task status constants define valid task statuses.
const (
	TaskStatusPending    = "pending"     // Task is pending and not yet started
	TaskStatusInProgress = "in-progress" // Task is currently being worked on
	TaskStatusCompleted  = "completed"   // Task is completed
)

// ValidTaskStatuses is a list of all valid task statuses
var ValidTaskStatuses = []string{
	TaskStatusPending,
	TaskStatusInProgress,
	TaskStatusCompleted,
}

// User role constants define valid user roles in the system.
const (
	UserRoleDeveloper = "developer" // Software developer role
	UserRoleDesigner  = "designer"  // UI/UX designer role
	UserRoleManager   = "manager"   // Project manager role
	UserRoleAdmin     = "admin"     // System administrator role
)

// ValidUserRoles is a list of all valid user roles
var ValidUserRoles = []string{
	UserRoleDeveloper,
	UserRoleDesigner,
	UserRoleManager,
	UserRoleAdmin,
}

// ============================================================================
// UTILITY FUNCTIONS
// ============================================================================

// IsValidTaskStatus checks if the given status is a valid task status.
// Valid statuses are: "pending", "in-progress", "completed".
func IsValidTaskStatus(status string) bool {
	for _, validStatus := range ValidTaskStatuses {
		if status == validStatus {
			return true
		}
	}
	return false
}

// IsValidUserRole checks if the given role is a valid user role.
// Valid roles are: "developer", "designer", "manager", "admin".
func IsValidUserRole(role string) bool {
	for _, validRole := range ValidUserRoles {
		if role == validRole {
			return true
		}
	}
	return false
}

// ============================================================================
// REQUEST FILTERS
// ============================================================================

// TaskFilter represents filtering options for tasks (for future use).
type TaskFilter struct {
	Status string `json:"status,omitempty"`
	UserID *int   `json:"userId,omitempty"`
}

// UserFilter represents filtering options for users (for future use).
type UserFilter struct {
	Role string `json:"role,omitempty"`
}

// ============================================================================
// CACHE MODELS
// ============================================================================

// CacheStatsResponse represents cache statistics for GET /api/cache/stats endpoint.
type CacheStatsResponse struct {
	Entries       int     `json:"entries"`
	Hits          int64   `json:"hits"`
	Misses        int64   `json:"misses"`
	HitRate       float64 `json:"hitRate"`
	Sets          int64   `json:"sets"`
	Invalidations int64   `json:"invalidations"`
	Evictions     int64   `json:"evictions"`
	TTL           string  `json:"ttl"`
}
