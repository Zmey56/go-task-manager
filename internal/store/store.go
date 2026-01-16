// Package store provides the data store for managing users and tasks.
package store

import (
	"fmt"
	"strconv"
	"sync"

	"github.com/Zmey56/go-task-manager/internal/models"
	"github.com/Zmey56/go-task-manager/internal/persistence"
)

// DataStore holds all application data
type DataStore struct {
	mu                 sync.RWMutex
	users              []models.User
	tasks              []models.Task
	nextUserID         int
	nextTaskID         int
	persistenceManager *persistence.Manager
}

// New creates a new DataStore with default data
func New() *DataStore {
	return &DataStore{
		users: []models.User{
			{ID: 1, Name: "John Doe", Email: "john@example.com", Role: "developer"},
			{ID: 2, Name: "Jane Smith", Email: "jane@example.com", Role: "designer"},
			{ID: 3, Name: "Bob Johnson", Email: "bob@example.com", Role: "manager"},
		},
		tasks: []models.Task{
			{ID: 1, Title: "Implement authentication", Status: "pending", UserID: 1},
			{ID: 2, Title: "Design user interface", Status: "in-progress", UserID: 2},
			{ID: 3, Title: "Review code changes", Status: "completed", UserID: 3},
		},
		nextUserID: 4, // Next available user ID
		nextTaskID: 4, // Next available task ID
	}
}

// InitializePersistence initializes the persistence manager for the data store
func (ds *DataStore) InitializePersistence(filePath string) {
	ds.persistenceManager = persistence.NewManager(ds, filePath)
}

// GetPersistenceManager returns the persistence manager
func (ds *DataStore) GetPersistenceManager() *persistence.Manager {
	return ds.persistenceManager
}

// LoadFromFile loads data from persistent storage
func (ds *DataStore) LoadFromFile() error {
	if ds.persistenceManager == nil {
		return fmt.Errorf("persistence manager not initialized")
	}
	return ds.persistenceManager.LoadFromFile()
}

// RequestSave requests an asynchronous save operation
func (ds *DataStore) RequestSave() {
	if ds.persistenceManager != nil {
		ds.persistenceManager.RequestSave()
	}
}

// GetUsers returns all users
func (ds *DataStore) GetUsers() []models.User {
	ds.mu.RLock()
	defer ds.mu.RUnlock()
	return ds.users
}

// GetUserByID returns a user by ID
func (ds *DataStore) GetUserByID(id int) *models.User {
	ds.mu.RLock()
	defer ds.mu.RUnlock()
	for i := range ds.users {
		if ds.users[i].ID == id {
			return &ds.users[i]
		}
	}
	return nil
}

// GetTasks returns tasks filtered by status and userID
func (ds *DataStore) GetTasks(status, userID string) []models.Task {
	ds.mu.RLock()
	defer ds.mu.RUnlock()

	var filtered []models.Task
	for _, task := range ds.tasks {
		matchStatus := status == "" || task.Status == status

		matchUserID := true
		if userID != "" {
			if id, err := strconv.Atoi(userID); err == nil {
				matchUserID = task.UserID == id
			} else {
				matchUserID = false
			}
		}

		if matchStatus && matchUserID {
			filtered = append(filtered, task)
		}
	}
	return filtered
}

// GetStats returns statistics about users and tasks
func (ds *DataStore) GetStats() models.StatsResponse {
	ds.mu.RLock()
	defer ds.mu.RUnlock()

	var stats models.StatsResponse
	stats.Users.Total = len(ds.users)
	stats.Tasks.Total = len(ds.tasks)

	for _, task := range ds.tasks {
		switch task.Status {
		case "pending":
			stats.Tasks.Pending++
		case "in-progress":
			stats.Tasks.InProgress++
		case "completed":
			stats.Tasks.Completed++
		}
	}

	return stats
}

// ============================================================================
// CRUD OPERATIONS
// ============================================================================

// GetNextUserID generates the next unique user ID
func (ds *DataStore) GetNextUserID() int {
	ds.mu.Lock()
	defer ds.mu.Unlock()

	id := ds.nextUserID
	ds.nextUserID++
	return id
}

// GetNextTaskID generates the next unique task ID
func (ds *DataStore) GetNextTaskID() int {
	ds.mu.Lock()
	defer ds.mu.Unlock()

	id := ds.nextTaskID
	ds.nextTaskID++
	return id
}

// AddUser adds a new user to the data store
func (ds *DataStore) AddUser(user models.User) (*models.User, error) {
	ds.mu.Lock()
	defer ds.mu.Unlock()

	// Check for duplicate ID (safety check)
	for _, existingUser := range ds.users {
		if existingUser.ID == user.ID {
			return nil, fmt.Errorf("user with ID %d already exists", user.ID)
		}
	}

	// Add user to slice
	ds.users = append(ds.users, user)

	// Return pointer to the added user
	addedUser := ds.users[len(ds.users)-1]

	// Request asynchronous save
	go ds.RequestSave()

	return &addedUser, nil
}

// AddTask adds a new task to the data store
func (ds *DataStore) AddTask(task models.Task) (*models.Task, error) {
	ds.mu.Lock()
	defer ds.mu.Unlock()

	// Check for duplicate ID (safety check)
	for _, existingTask := range ds.tasks {
		if existingTask.ID == task.ID {
			return nil, fmt.Errorf("task with ID %d already exists", task.ID)
		}
	}

	// Add task to slice
	ds.tasks = append(ds.tasks, task)

	// Return pointer to the added task
	addedTask := ds.tasks[len(ds.tasks)-1]

	// Request asynchronous save
	go ds.RequestSave()

	return &addedTask, nil
}

// GetTaskByID retrieves a task by its ID
func (ds *DataStore) GetTaskByID(id int) *models.Task {
	ds.mu.RLock()
	defer ds.mu.RUnlock()

	for i := range ds.tasks {
		if ds.tasks[i].ID == id {
			return &ds.tasks[i]
		}
	}
	return nil
}

// UpdateTask updates an existing task with the provided changes
func (ds *DataStore) UpdateTask(id int, updateReq models.UpdateTaskRequest) (*models.Task, error) {
	ds.mu.Lock()
	defer ds.mu.Unlock()

	// Find task by ID
	for i := range ds.tasks {
		if ds.tasks[i].ID == id {
			// Apply updates
			updateReq.ApplyToTask(&ds.tasks[i])

			// Request asynchronous save
			go ds.RequestSave()

			// Return pointer to updated task
			return &ds.tasks[i], nil
		}
	}

	return nil, fmt.Errorf("task with ID %d not found", id)
}

// ============================================================================
// PERSISTENCE INTERFACE METHODS (used by persistence.Manager)
// ============================================================================

// Lock locks the data store for writing
func (ds *DataStore) Lock() {
	ds.mu.Lock()
}

// Unlock unlocks the data store
func (ds *DataStore) Unlock() {
	ds.mu.Unlock()
}

// RLock locks the data store for reading
func (ds *DataStore) RLock() {
	ds.mu.RLock()
}

// RUnlock unlocks the data store for reading
func (ds *DataStore) RUnlock() {
	ds.mu.RUnlock()
}

// GetUsersUnsafe returns users without locking (caller must hold lock)
func (ds *DataStore) GetUsersUnsafe() []models.User {
	return ds.users
}

// GetTasksUnsafe returns tasks without locking (caller must hold lock)
func (ds *DataStore) GetTasksUnsafe() []models.Task {
	return ds.tasks
}

// GetNextUserIDUnsafe returns next user ID without locking
func (ds *DataStore) GetNextUserIDUnsafe() int {
	return ds.nextUserID
}

// GetNextTaskIDUnsafe returns next task ID without locking
func (ds *DataStore) GetNextTaskIDUnsafe() int {
	return ds.nextTaskID
}

// SetUsersUnsafe sets users without locking (caller must hold lock)
func (ds *DataStore) SetUsersUnsafe(users []models.User) {
	ds.users = users
}

// SetTasksUnsafe sets tasks without locking (caller must hold lock)
func (ds *DataStore) SetTasksUnsafe(tasks []models.Task) {
	ds.tasks = tasks
}

// SetNextUserIDUnsafe sets next user ID without locking
func (ds *DataStore) SetNextUserIDUnsafe(id int) {
	ds.nextUserID = id
}

// SetNextTaskIDUnsafe sets next task ID without locking
func (ds *DataStore) SetNextTaskIDUnsafe(id int) {
	ds.nextTaskID = id
}
