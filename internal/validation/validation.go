// Package validation provides request validation utilities.
package validation

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/Zmey56/go-task-manager/internal/models"
)

// ============================================================================
// EMAIL VALIDATION
// ============================================================================

// Email regex pattern for basic validation
var emailRegex = regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}$`)

// IsValidEmail performs basic email format validation
func IsValidEmail(email string) bool {
	if email == "" {
		return false
	}
	// Convert to lowercase for consistent validation
	return emailRegex.MatchString(strings.ToLower(email))
}

// ============================================================================
// USER STORE INTERFACE
// ============================================================================

// UserStore defines the interface for accessing user data for validation
type UserStore interface {
	GetUserByID(id int) *models.User
	GetUsers() []models.User
}

// ============================================================================
// REQUEST VALIDATION
// ============================================================================

// ValidateCreateUser validates CreateUserRequest fields
func ValidateCreateUser(r *models.CreateUserRequest) error {
	var errors []string

	// Name validation
	if strings.TrimSpace(r.Name) == "" {
		errors = append(errors, "name is required and cannot be empty")
	} else if len(strings.TrimSpace(r.Name)) < 2 {
		errors = append(errors, "name must be at least 2 characters long")
	} else if len(strings.TrimSpace(r.Name)) > 100 {
		errors = append(errors, "name cannot exceed 100 characters")
	}

	// Email validation
	if strings.TrimSpace(r.Email) == "" {
		errors = append(errors, "email is required and cannot be empty")
	} else if !IsValidEmail(r.Email) {
		errors = append(errors, "email format is invalid")
	}

	// Role validation
	if strings.TrimSpace(r.Role) == "" {
		errors = append(errors, "role is required and cannot be empty")
	} else if !models.IsValidUserRole(r.Role) {
		errors = append(errors, fmt.Sprintf("role must be one of: %v", models.ValidUserRoles))
	}

	if len(errors) > 0 {
		return fmt.Errorf("validation failed: %s", strings.Join(errors, "; "))
	}

	return nil
}

// ValidateCreateTask validates CreateTaskRequest with store context
func ValidateCreateTask(r *models.CreateTaskRequest, store UserStore) error {
	var errors []string

	// Title validation
	if strings.TrimSpace(r.Title) == "" {
		errors = append(errors, "title is required and cannot be empty")
	} else if len(strings.TrimSpace(r.Title)) < 3 {
		errors = append(errors, "title must be at least 3 characters long")
	} else if len(strings.TrimSpace(r.Title)) > 200 {
		errors = append(errors, "title cannot exceed 200 characters")
	}

	// Status validation
	if strings.TrimSpace(r.Status) == "" {
		errors = append(errors, "status is required and cannot be empty")
	} else if !models.IsValidTaskStatus(r.Status) {
		errors = append(errors, fmt.Sprintf("status must be one of: %v", models.ValidTaskStatuses))
	}

	// UserID validation
	if r.UserID <= 0 {
		errors = append(errors, "userId must be a positive integer")
	} else {
		// Check if user exists
		user := store.GetUserByID(r.UserID)
		if user == nil {
			errors = append(errors, fmt.Sprintf("user with ID %d does not exist", r.UserID))
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("validation failed: %s", strings.Join(errors, "; "))
	}

	return nil
}

// ValidateUpdateTask validates UpdateTaskRequest with store context
func ValidateUpdateTask(r *models.UpdateTaskRequest, store UserStore) error {
	var errors []string

	// Check if at least one field is provided
	if !r.HasUpdates() {
		return fmt.Errorf("validation failed: at least one field (title, status, userId) must be provided for update")
	}

	// Title validation (if provided)
	if r.Title != nil {
		title := strings.TrimSpace(*r.Title)
		if title == "" {
			errors = append(errors, "title cannot be empty if provided")
		} else if len(title) < 3 {
			errors = append(errors, "title must be at least 3 characters long")
		} else if len(title) > 200 {
			errors = append(errors, "title cannot exceed 200 characters")
		}
	}

	// Status validation (if provided)
	if r.Status != nil {
		status := strings.TrimSpace(*r.Status)
		if status == "" {
			errors = append(errors, "status cannot be empty if provided")
		} else if !models.IsValidTaskStatus(status) {
			errors = append(errors, fmt.Sprintf("status must be one of: %v", models.ValidTaskStatuses))
		}
	}

	// UserID validation (if provided)
	if r.UserID != nil {
		if *r.UserID <= 0 {
			errors = append(errors, "userId must be a positive integer")
		} else {
			// Check if user exists
			user := store.GetUserByID(*r.UserID)
			if user == nil {
				errors = append(errors, fmt.Sprintf("user with ID %d does not exist", *r.UserID))
			}
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("validation failed: %s", strings.Join(errors, "; "))
	}

	return nil
}

// ============================================================================
// INPUT SANITIZATION
// ============================================================================

// SanitizeInput trims whitespace and normalizes input
func SanitizeInput(input string) string {
	return strings.TrimSpace(input)
}

// SanitizeCreateUser sanitizes and normalizes user input fields
func SanitizeCreateUser(r *models.CreateUserRequest) {
	r.Name = SanitizeInput(r.Name)
	r.Email = SanitizeInput(strings.ToLower(r.Email))
	r.Role = SanitizeInput(strings.ToLower(r.Role))
}

// SanitizeCreateTask sanitizes and normalizes task input fields
func SanitizeCreateTask(r *models.CreateTaskRequest) {
	r.Title = SanitizeInput(r.Title)
	r.Status = SanitizeInput(strings.ToLower(r.Status))
}

// SanitizeUpdateTask sanitizes update request fields
func SanitizeUpdateTask(r *models.UpdateTaskRequest) {
	if r.Title != nil {
		sanitized := SanitizeInput(*r.Title)
		r.Title = &sanitized
	}
	if r.Status != nil {
		sanitized := SanitizeInput(strings.ToLower(*r.Status))
		r.Status = &sanitized
	}
}

// ============================================================================
// VALIDATION HELPERS
// ============================================================================

// ValidationError represents a field-specific validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
	Code    string `json:"code"`
}

// ValidationErrors is a collection of validation errors
type ValidationErrors []ValidationError

// Error implements the error interface
func (ve ValidationErrors) Error() string {
	if len(ve) == 0 {
		return "no validation errors"
	}

	var messages []string
	for _, err := range ve {
		messages = append(messages, fmt.Sprintf("%s: %s", err.Field, err.Message))
	}
	return strings.Join(messages, "; ")
}

// ToValidationErrorResponse converts ValidationErrors to API response format
func (ve ValidationErrors) ToValidationErrorResponse() models.ValidationErrorResponse {
	fields := make(map[string]string)
	for _, err := range ve {
		fields[err.Field] = err.Message
	}

	return models.ValidationErrorResponse{
		Error:  "Validation failed",
		Code:   "VALIDATION_ERROR",
		Fields: fields,
	}
}

// ============================================================================
// ADVANCED VALIDATION (for future use)
// ============================================================================

// ValidateUserUniqueness checks if user email is unique
func ValidateUserUniqueness(email string, store UserStore) error {
	users := store.GetUsers()
	for _, user := range users {
		if strings.EqualFold(user.Email, email) {
			return fmt.Errorf("user with email %s already exists", email)
		}
	}
	return nil
}

// ValidateBusinessRules applies business-specific validation rules
func ValidateBusinessRules(user models.User) error {
	// Example business rule: admin users must have specific email domain
	if user.Role == models.UserRoleAdmin && !strings.HasSuffix(user.Email, "@company.com") {
		return fmt.Errorf("admin users must have @company.com email domain")
	}

	// Example: developers must not have certain restricted names
	restrictedNames := []string{"system", "admin", "root"}
	for _, restricted := range restrictedNames {
		if strings.EqualFold(user.Name, restricted) {
			return fmt.Errorf("name '%s' is restricted and cannot be used", restricted)
		}
	}

	return nil
}

// ValidateTaskBusinessRules applies business-specific validation for tasks
func ValidateTaskBusinessRules(task models.Task, store UserStore) error {
	// Example rule: managers can only have completed or pending tasks
	user := store.GetUserByID(task.UserID)
	if user != nil && user.Role == models.UserRoleManager {
		if task.Status == models.TaskStatusInProgress {
			return fmt.Errorf("managers cannot have in-progress tasks")
		}
	}

	return nil
}

// ============================================================================
// VALIDATION CONFIGURATION
// ============================================================================

// Config holds validation settings
type Config struct {
	MinNameLength    int
	MaxNameLength    int
	MinTitleLength   int
	MaxTitleLength   int
	StrictEmailCheck bool
	BusinessRules    bool
}

// DefaultConfig returns default validation configuration
func DefaultConfig() Config {
	return Config{
		MinNameLength:    2,
		MaxNameLength:    100,
		MinTitleLength:   3,
		MaxTitleLength:   200,
		StrictEmailCheck: true,
		BusinessRules:    false, // Disable by default
	}
}
