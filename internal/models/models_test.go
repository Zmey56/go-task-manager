package models

import (
	"testing"
)

func TestIsValidTaskStatus(t *testing.T) {
	tests := []struct {
		name   string
		status string
		want   bool
	}{
		{"pending", "pending", true},
		{"in-progress", "in-progress", true},
		{"completed", "completed", true},
		{"invalid", "invalid", false},
		{"empty", "", false},
		{"PENDING", "PENDING", false}, // Case sensitive
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidTaskStatus(tt.status); got != tt.want {
				t.Errorf("IsValidTaskStatus(%q) = %v, want %v", tt.status, got, tt.want)
			}
		})
	}
}

func TestIsValidUserRole(t *testing.T) {
	tests := []struct {
		name string
		role string
		want bool
	}{
		{"developer", "developer", true},
		{"designer", "designer", true},
		{"manager", "manager", true},
		{"admin", "admin", true},
		{"invalid", "invalid", false},
		{"empty", "", false},
		{"DEVELOPER", "DEVELOPER", false}, // Case sensitive
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidUserRole(tt.role); got != tt.want {
				t.Errorf("IsValidUserRole(%q) = %v, want %v", tt.role, got, tt.want)
			}
		})
	}
}

func TestCreateUserRequest_ToUser(t *testing.T) {
	req := CreateUserRequest{
		Name:  "Test User",
		Email: "test@example.com",
		Role:  "developer",
	}

	user := req.ToUser()

	if user.Name != req.Name {
		t.Errorf("ToUser() Name = %v, want %v", user.Name, req.Name)
	}
	if user.Email != req.Email {
		t.Errorf("ToUser() Email = %v, want %v", user.Email, req.Email)
	}
	if user.Role != req.Role {
		t.Errorf("ToUser() Role = %v, want %v", user.Role, req.Role)
	}
	if user.ID != 0 {
		t.Errorf("ToUser() ID = %v, want 0", user.ID)
	}
}

func TestCreateTaskRequest_ToTask(t *testing.T) {
	req := CreateTaskRequest{
		Title:  "Test Task",
		Status: "pending",
		UserID: 1,
	}

	task := req.ToTask()

	if task.Title != req.Title {
		t.Errorf("ToTask() Title = %v, want %v", task.Title, req.Title)
	}
	if task.Status != req.Status {
		t.Errorf("ToTask() Status = %v, want %v", task.Status, req.Status)
	}
	if task.UserID != req.UserID {
		t.Errorf("ToTask() UserID = %v, want %v", task.UserID, req.UserID)
	}
	if task.ID != 0 {
		t.Errorf("ToTask() ID = %v, want 0", task.ID)
	}
}

func TestUpdateTaskRequest_HasUpdates(t *testing.T) {
	title := "New Title"
	status := "completed"
	userID := 2

	tests := []struct {
		name string
		req  UpdateTaskRequest
		want bool
	}{
		{"no updates", UpdateTaskRequest{}, false},
		{"title only", UpdateTaskRequest{Title: &title}, true},
		{"status only", UpdateTaskRequest{Status: &status}, true},
		{"userID only", UpdateTaskRequest{UserID: &userID}, true},
		{"all fields", UpdateTaskRequest{Title: &title, Status: &status, UserID: &userID}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.req.HasUpdates(); got != tt.want {
				t.Errorf("HasUpdates() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUpdateTaskRequest_ApplyToTask(t *testing.T) {
	task := Task{
		ID:     1,
		Title:  "Original Title",
		Status: "pending",
		UserID: 1,
	}

	newTitle := "Updated Title"
	newStatus := "completed"
	newUserID := 2

	req := UpdateTaskRequest{
		Title:  &newTitle,
		Status: &newStatus,
		UserID: &newUserID,
	}

	req.ApplyToTask(&task)

	if task.Title != newTitle {
		t.Errorf("ApplyToTask() Title = %v, want %v", task.Title, newTitle)
	}
	if task.Status != newStatus {
		t.Errorf("ApplyToTask() Status = %v, want %v", task.Status, newStatus)
	}
	if task.UserID != newUserID {
		t.Errorf("ApplyToTask() UserID = %v, want %v", task.UserID, newUserID)
	}
	if task.ID != 1 {
		t.Errorf("ApplyToTask() should not change ID, got %v", task.ID)
	}
}

func TestUpdateTaskRequest_ApplyToTask_Partial(t *testing.T) {
	task := Task{
		ID:     1,
		Title:  "Original Title",
		Status: "pending",
		UserID: 1,
	}

	newTitle := "Updated Title"
	req := UpdateTaskRequest{
		Title: &newTitle,
	}

	req.ApplyToTask(&task)

	if task.Title != newTitle {
		t.Errorf("ApplyToTask() Title = %v, want %v", task.Title, newTitle)
	}
	if task.Status != "pending" {
		t.Errorf("ApplyToTask() Status should not change, got %v", task.Status)
	}
	if task.UserID != 1 {
		t.Errorf("ApplyToTask() UserID should not change, got %v", task.UserID)
	}
}
