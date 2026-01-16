// Package handlers provides HTTP request handlers for the API.
package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/Zmey56/go-task-manager/internal/cache"
	"github.com/Zmey56/go-task-manager/internal/logger"
	"github.com/Zmey56/go-task-manager/internal/models"
	"github.com/Zmey56/go-task-manager/internal/validation"
)

// ============================================================================
// DATA STORE INTERFACE
// ============================================================================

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
}

// ============================================================================
// HANDLERS STRUCT
// ============================================================================

// Handlers holds dependencies for HTTP handlers
type Handlers struct {
	store DataStore
	cache *cache.Cache
}

// New creates a new Handlers instance
func New(store DataStore, c *cache.Cache) *Handlers {
	return &Handlers{
		store: store,
		cache: c,
	}
}

// ============================================================================
// USER HANDLERS
// ============================================================================

// CreateUser handles POST /api/users - creates a new user
func (h *Handlers) CreateUser(w http.ResponseWriter, r *http.Request) {
	// Set CORS headers
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	// Only allow POST method
	if r.Method != http.MethodPost {
		WriteErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed", "METHOD_NOT_ALLOWED")
		return
	}

	// Parse request body
	var req models.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteErrorResponse(w, http.StatusBadRequest, "Invalid JSON format", "INVALID_JSON")
		return
	}

	// Sanitize input
	validation.SanitizeCreateUser(&req)

	// Validate request
	if err := validation.ValidateCreateUser(&req); err != nil {
		WriteErrorResponse(w, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR")
		return
	}

	// Check for duplicate email (business rule)
	if err := validation.ValidateUserUniqueness(req.Email, h.store); err != nil {
		WriteErrorResponse(w, http.StatusConflict, err.Error(), "DUPLICATE_EMAIL")
		return
	}

	// Convert request to user model
	user := req.ToUser()

	// Generate unique ID
	user.ID = h.store.GetNextUserID()

	// Apply business rules validation
	if err := validation.ValidateBusinessRules(user); err != nil {
		WriteErrorResponse(w, http.StatusBadRequest, err.Error(), "BUSINESS_RULE_ERROR")
		return
	}

	// Add user to data store
	createdUser, err := h.store.AddUser(user)
	if err != nil {
		log.Printf("Error creating user: %v", err)
		logger.Error(err, "Failed to create user")
		WriteErrorResponse(w, http.StatusInternalServerError, "Failed to create user", "INTERNAL_ERROR")
		return
	}

	// Log user creation
	logger.UserOperation("create", strconv.Itoa(createdUser.ID), createdUser.Email, createdUser.Role, nil)

	// Invalidate users cache
	h.cache.Invalidate(cache.KeyUsers)

	// Return created user with 201 status
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(createdUser); err != nil {
		log.Printf("Error encoding response: %v", err)
		logger.Error(err, "Failed to encode user response")
	}
}

// ============================================================================
// TASK HANDLERS
// ============================================================================

// CreateTask handles POST /api/tasks - creates a new task
func (h *Handlers) CreateTask(w http.ResponseWriter, r *http.Request) {
	// Set CORS headers
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	// Only allow POST method
	if r.Method != http.MethodPost {
		WriteErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed", "METHOD_NOT_ALLOWED")
		return
	}

	// Parse request body
	var req models.CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteErrorResponse(w, http.StatusBadRequest, "Invalid JSON format", "INVALID_JSON")
		return
	}

	// Sanitize input
	validation.SanitizeCreateTask(&req)

	// Validate request with data store context
	if err := validation.ValidateCreateTask(&req, h.store); err != nil {
		WriteErrorResponse(w, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR")
		return
	}

	// Convert request to task model
	task := req.ToTask()

	// Generate unique ID
	task.ID = h.store.GetNextTaskID()

	// Apply business rules validation
	if err := validation.ValidateTaskBusinessRules(task, h.store); err != nil {
		WriteErrorResponse(w, http.StatusBadRequest, err.Error(), "BUSINESS_RULE_ERROR")
		return
	}

	// Add task to data store
	createdTask, err := h.store.AddTask(task)
	if err != nil {
		log.Printf("Error creating task: %v", err)
		logger.Error(err, "Failed to create task")
		WriteErrorResponse(w, http.StatusInternalServerError, "Failed to create task", "INTERNAL_ERROR")
		return
	}

	// Log task creation
	logger.TaskOperation("create", strconv.Itoa(createdTask.ID), strconv.Itoa(createdTask.UserID), createdTask.Status, nil)

	// Invalidate tasks cache (all task-related cache entries)
	h.cache.InvalidatePattern(cache.KeyTasksPrefix)
	h.cache.Invalidate(cache.KeyStats)

	// Return created task with 201 status
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(createdTask); err != nil {
		log.Printf("Error encoding response: %v", err)
		logger.Error(err, "Failed to encode task response")
	}
}

// UpdateTask handles PUT /api/tasks/:id - updates an existing task
func (h *Handlers) UpdateTask(w http.ResponseWriter, r *http.Request) {
	// Set CORS headers
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	// Only allow PUT method
	if r.Method != http.MethodPut {
		WriteErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed", "METHOD_NOT_ALLOWED")
		return
	}

	// Extract task ID from URL path
	taskID, err := ExtractTaskIDFromPath(r.URL.Path)
	if err != nil {
		WriteErrorResponse(w, http.StatusBadRequest, "Invalid task ID", "INVALID_TASK_ID")
		return
	}

	// Check if task exists
	existingTask := h.store.GetTaskByID(taskID)
	if existingTask == nil {
		WriteErrorResponse(w, http.StatusNotFound, "Task not found", "TASK_NOT_FOUND")
		return
	}

	// Parse request body
	var req models.UpdateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteErrorResponse(w, http.StatusBadRequest, "Invalid JSON format", "INVALID_JSON")
		return
	}

	// Sanitize input
	validation.SanitizeUpdateTask(&req)

	// Validate request with data store context
	if err := validation.ValidateUpdateTask(&req, h.store); err != nil {
		WriteErrorResponse(w, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR")
		return
	}

	// Create updated task copy for business rules validation
	updatedTask := *existingTask
	req.ApplyToTask(&updatedTask)

	// Apply business rules validation
	if err := validation.ValidateTaskBusinessRules(updatedTask, h.store); err != nil {
		WriteErrorResponse(w, http.StatusBadRequest, err.Error(), "BUSINESS_RULE_ERROR")
		return
	}

	// Update task in data store
	finalTask, err := h.store.UpdateTask(taskID, req)
	if err != nil {
		log.Printf("Error updating task: %v", err)
		logger.Error(err, "Failed to update task")
		WriteErrorResponse(w, http.StatusInternalServerError, "Failed to update task", "INTERNAL_ERROR")
		return
	}

	// Log task update
	logger.TaskOperation("update", strconv.Itoa(finalTask.ID), strconv.Itoa(finalTask.UserID), finalTask.Status, nil)

	// Invalidate tasks cache (all task-related cache entries)
	h.cache.InvalidatePattern(cache.KeyTasksPrefix)
	h.cache.Invalidate(cache.KeyStats)

	// Return updated task with 200 status
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(finalTask); err != nil {
		log.Printf("Error encoding response: %v", err)
		logger.Error(err, "Failed to encode task response")
	}
}

// ============================================================================
// HELPER FUNCTIONS
// ============================================================================

// ExtractTaskIDFromPath extracts task ID from URL path like /api/tasks/123
func ExtractTaskIDFromPath(path string) (int, error) {
	// Expected path: /api/tasks/{id}
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) != 3 || parts[0] != "api" || parts[1] != "tasks" {
		return 0, fmt.Errorf("invalid path format")
	}

	taskID, err := strconv.Atoi(parts[2])
	if err != nil {
		return 0, fmt.Errorf("invalid task ID format")
	}

	if taskID <= 0 {
		return 0, fmt.Errorf("task ID must be positive")
	}

	return taskID, nil
}

// WriteErrorResponse writes a standardized error response
func WriteErrorResponse(w http.ResponseWriter, statusCode int, message, code string) {
	w.WriteHeader(statusCode)

	errorResponse := models.ErrorResponse{
		Error: message,
		Code:  code,
	}

	if err := json.NewEncoder(w).Encode(errorResponse); err != nil {
		log.Printf("Error encoding error response: %v", err)
		logger.Error(err, "Failed to encode error response")
	}
}

// WriteValidationErrorResponse writes a validation error response with field details
func WriteValidationErrorResponse(w http.ResponseWriter, statusCode int, validationErrors validation.ValidationErrors) {
	w.WriteHeader(statusCode)

	response := validationErrors.ToValidationErrorResponse()

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding validation error response: %v", err)
		logger.Error(err, "Failed to encode validation error response")
	}
}

// ============================================================================
// RESPONSE HELPERS
// ============================================================================

// WriteJSONResponse writes a JSON response with given status code
func WriteJSONResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Error encoding JSON response: %v", err)
		logger.Error(err, "Failed to encode JSON response")
		WriteErrorResponse(w, http.StatusInternalServerError, "Failed to encode response", "ENCODING_ERROR")
	}
}

// WriteSuccessResponse writes a standardized success response
func WriteSuccessResponse(w http.ResponseWriter, statusCode int, message string, data interface{}) {
	response := map[string]interface{}{
		"success": true,
		"message": message,
		"data":    data,
	}

	WriteJSONResponse(w, statusCode, response)
}

// ============================================================================
// REQUEST PARSING HELPERS
// ============================================================================

// ParseJSONRequest parses JSON request body into the provided struct
func ParseJSONRequest(r *http.Request, dest interface{}) error {
	if r.Body == nil {
		return fmt.Errorf("empty request body")
	}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields() // Strict JSON parsing

	if err := decoder.Decode(dest); err != nil {
		return fmt.Errorf("invalid JSON format: %w", err)
	}

	return nil
}

// ValidateContentType ensures request has correct Content-Type header
func ValidateContentType(r *http.Request) error {
	contentType := r.Header.Get("Content-Type")
	if contentType != "" && !strings.HasPrefix(contentType, "application/json") {
		return fmt.Errorf("unsupported content type: %s", contentType)
	}
	return nil
}
