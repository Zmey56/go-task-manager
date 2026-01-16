package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Example Go client for the Task Management API
// This demonstrates how to interact with the API using Go's http package

const baseURL = "http://localhost:8080"

// User represents a user in the system
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

// Task represents a task in the system
type Task struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
	UserID int    `json:"userId"`
}

// CreateUserRequest represents the request to create a user
type CreateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

// CreateTaskRequest represents the request to create a task
type CreateTaskRequest struct {
	Title  string `json:"title"`
	Status string `json:"status"`
	UserID int    `json:"userId"`
}

// UpdateTaskRequest represents the request to update a task
type UpdateTaskRequest struct {
	Title  *string `json:"title,omitempty"`
	Status *string `json:"status,omitempty"`
	UserID *int    `json:"userId,omitempty"`
}

// UsersResponse represents the response from GET /api/users
type UsersResponse struct {
	Users []User `json:"users"`
	Count int    `json:"count"`
}

// TasksResponse represents the response from GET /api/tasks
type TasksResponse struct {
	Tasks []Task `json:"tasks"`
	Count int    `json:"count"`
}

// StatsResponse represents the response from GET /api/stats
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

// APIClient provides methods to interact with the Task Management API
type APIClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewAPIClient creates a new API client
func NewAPIClient(baseURL string) *APIClient {
	return &APIClient{
		baseURL:    baseURL,
		httpClient: &http.Client{},
	}
}

// GetUsers retrieves all users
func (c *APIClient) GetUsers() ([]User, error) {
	resp, err := c.httpClient.Get(c.baseURL + "/api/users")
	if err != nil {
		return nil, fmt.Errorf("failed to get users: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var response UsersResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return response.Users, nil
}

// CreateUser creates a new user
func (c *APIClient) CreateUser(name, email, role string) (*User, error) {
	reqBody := CreateUserRequest{
		Name:  name,
		Email: email,
		Role:  role,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := c.httpClient.Post(
		c.baseURL+"/api/users",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var user User
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &user, nil
}

// GetTasks retrieves tasks with optional filtering
func (c *APIClient) GetTasks(status string, userID int) ([]Task, error) {
	url := c.baseURL + "/api/tasks"

	// Build query parameters
	params := ""
	if status != "" {
		params += "?status=" + status
	}
	if userID > 0 {
		if params == "" {
			params += "?"
		} else {
			params += "&"
		}
		params += fmt.Sprintf("userId=%d", userID)
	}

	resp, err := c.httpClient.Get(url + params)
	if err != nil {
		return nil, fmt.Errorf("failed to get tasks: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var response TasksResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return response.Tasks, nil
}

// CreateTask creates a new task
func (c *APIClient) CreateTask(title, status string, userID int) (*Task, error) {
	reqBody := CreateTaskRequest{
		Title:  title,
		Status: status,
		UserID: userID,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := c.httpClient.Post(
		c.baseURL+"/api/tasks",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create task: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var task Task
	if err := json.NewDecoder(resp.Body).Decode(&task); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &task, nil
}

// UpdateTask updates an existing task
func (c *APIClient) UpdateTask(taskID int, req UpdateTaskRequest) (*Task, error) {
	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequest(
		http.MethodPut,
		fmt.Sprintf("%s/api/tasks/%d", c.baseURL, taskID),
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to update task: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var task Task
	if err := json.NewDecoder(resp.Body).Decode(&task); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &task, nil
}

// GetStats retrieves statistics
func (c *APIClient) GetStats() (*StatsResponse, error) {
	resp, err := c.httpClient.Get(c.baseURL + "/api/stats")
	if err != nil {
		return nil, fmt.Errorf("failed to get stats: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var stats StatsResponse
	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &stats, nil
}

// Helper function to create a string pointer
func stringPtr(s string) *string {
	return &s
}

// Helper function to create an int pointer
func intPtr(i int) *int {
	return &i
}

func main() {
	fmt.Println("Task Management API Client Example")
	fmt.Println("===================================")

	// Create API client
	client := NewAPIClient(baseURL)

	// Example 1: Get all users
	fmt.Println("1. Getting all users...")
	users, err := client.GetUsers()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Found %d users\n", len(users))
		for _, user := range users {
			fmt.Printf("  - %s (%s) - %s\n", user.Name, user.Email, user.Role)
		}
	}
	fmt.Println()

	// Example 2: Create a new user
	fmt.Println("2. Creating a new user...")
	newUser, err := client.CreateUser("Emma Watson", "emma@example.com", "designer")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Created user: ID=%d, Name=%s\n", newUser.ID, newUser.Name)
	}
	fmt.Println()

	// Example 3: Get all tasks
	fmt.Println("3. Getting all tasks...")
	tasks, err := client.GetTasks("", 0)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Found %d tasks\n", len(tasks))
		for _, task := range tasks {
			fmt.Printf("  - [%s] %s (User %d)\n", task.Status, task.Title, task.UserID)
		}
	}
	fmt.Println()

	// Example 4: Filter tasks by status
	fmt.Println("4. Getting pending tasks...")
	pendingTasks, err := client.GetTasks("pending", 0)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Found %d pending tasks\n", len(pendingTasks))
	}
	fmt.Println()

	// Example 5: Create a new task
	fmt.Println("5. Creating a new task...")
	newTask, err := client.CreateTask("Implement caching layer", "in-progress", 1)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Created task: ID=%d, Title=%s\n", newTask.ID, newTask.Title)
	}
	fmt.Println()

	// Example 6: Update a task status
	fmt.Println("6. Updating task status...")
	if newTask != nil {
		updatedTask, err := client.UpdateTask(newTask.ID, UpdateTaskRequest{
			Status: stringPtr("completed"),
		})
		if err != nil {
			fmt.Printf("Error: %v\n", err)
		} else {
			fmt.Printf("Updated task %d: status=%s\n", updatedTask.ID, updatedTask.Status)
		}
	}
	fmt.Println()

	// Example 7: Get statistics
	fmt.Println("7. Getting statistics...")
	stats, err := client.GetStats()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Users: %d total\n", stats.Users.Total)
		fmt.Printf("Tasks: %d total (%d pending, %d in-progress, %d completed)\n",
			stats.Tasks.Total,
			stats.Tasks.Pending,
			stats.Tasks.InProgress,
			stats.Tasks.Completed,
		)
	}
	fmt.Println()

	fmt.Println("===================================")
	fmt.Println("Example completed!")
}
