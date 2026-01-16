// Package persistence handles saving and loading data from files.
package persistence

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/Zmey56/go-task-manager/internal/models"
)

// ============================================================================
// PERSISTENCE CONFIGURATION
// ============================================================================

const (
	// DataFileName is the default file name for persisting data
	DataFileName = "data.json"

	// BackupFileName is the backup file name
	BackupFileName = "data.backup.json"

	// FilePermissions are the file permissions for data files (rw-r--r--)
	FilePermissions = 0644

	// SaveDebounceTime is the minimum time between saves to prevent too frequent writes
	SaveDebounceTime = 500 * time.Millisecond
)

// ============================================================================
// PERSISTENCE DATA STRUCTURE
// ============================================================================

// PersistentData represents the data structure that gets saved to file
type PersistentData struct {
	Users      []models.User `json:"users"`
	Tasks      []models.Task `json:"tasks"`
	NextUserID int           `json:"nextUserId"`
	NextTaskID int           `json:"nextTaskId"`
	SavedAt    string        `json:"savedAt"`
}

// ============================================================================
// DATA STORE INTERFACE
// ============================================================================

// DataStore defines the interface for accessing data store
type DataStore interface {
	Lock()
	Unlock()
	RLock()
	RUnlock()
	GetUsersUnsafe() []models.User
	GetTasksUnsafe() []models.Task
	GetNextUserIDUnsafe() int
	GetNextTaskIDUnsafe() int
	SetUsersUnsafe(users []models.User)
	SetTasksUnsafe(tasks []models.Task)
	SetNextUserIDUnsafe(id int)
	SetNextTaskIDUnsafe(id int)
}

// ============================================================================
// PERSISTENCE MANAGER
// ============================================================================

// Manager handles saving and loading data from files
type Manager struct {
	dataStore      DataStore
	filePath       string
	backupPath     string
	saveQueue      chan struct{}
	lastSaveTime   time.Time
	lastSaveMutex  sync.Mutex
	shutdownSignal chan struct{}
}

// NewManager creates a new persistence manager
func NewManager(dataStore DataStore, filePath string) *Manager {
	if filePath == "" {
		filePath = DataFileName
	}

	backupPath := filePath + ".backup"

	pm := &Manager{
		dataStore:      dataStore,
		filePath:       filePath,
		backupPath:     backupPath,
		saveQueue:      make(chan struct{}, 100), // Buffer to prevent blocking
		shutdownSignal: make(chan struct{}),
	}

	// Start background save worker
	go pm.saveWorker()

	return pm
}

// ============================================================================
// LOADING FROM FILE
// ============================================================================

// LoadFromFile loads data from the JSON file
// Returns error if file cannot be read or parsed, but this is not fatal
func (pm *Manager) LoadFromFile() error {
	// Check if file exists
	if _, err := os.Stat(pm.filePath); os.IsNotExist(err) {
		log.Printf("Data file %s does not exist, using default data", pm.filePath)
		return nil // Not an error - file doesn't exist yet
	}

	// Read file
	data, err := os.ReadFile(pm.filePath)
	if err != nil {
		return fmt.Errorf("failed to read data file: %w", err)
	}

	// Parse JSON
	var persistentData PersistentData
	if err := json.Unmarshal(data, &persistentData); err != nil {
		// Try to load from backup
		log.Printf("Failed to parse data file: %v, trying backup...", err)
		return pm.loadFromBackup()
	}

	// Validate data
	if err := pm.validateLoadedData(&persistentData); err != nil {
		log.Printf("Loaded data is invalid: %v, trying backup...", err)
		return pm.loadFromBackup()
	}

	// Apply to datastore
	pm.applyLoadedData(&persistentData)

	log.Printf("Successfully loaded data from %s (Users: %d, Tasks: %d)",
		pm.filePath, len(persistentData.Users), len(persistentData.Tasks))

	return nil
}

// loadFromBackup attempts to load data from backup file
func (pm *Manager) loadFromBackup() error {
	if _, err := os.Stat(pm.backupPath); os.IsNotExist(err) {
		return fmt.Errorf("backup file does not exist")
	}

	data, err := os.ReadFile(pm.backupPath)
	if err != nil {
		return fmt.Errorf("failed to read backup file: %w", err)
	}

	var persistentData PersistentData
	if err := json.Unmarshal(data, &persistentData); err != nil {
		return fmt.Errorf("failed to parse backup file: %w", err)
	}

	if err := pm.validateLoadedData(&persistentData); err != nil {
		return fmt.Errorf("backup data is invalid: %w", err)
	}

	pm.applyLoadedData(&persistentData)

	log.Printf("Successfully loaded data from backup %s (Users: %d, Tasks: %d)",
		pm.backupPath, len(persistentData.Users), len(persistentData.Tasks))

	return nil
}

// validateLoadedData validates the loaded data structure
func (pm *Manager) validateLoadedData(data *PersistentData) error {
	if data.NextUserID < len(data.Users) {
		return fmt.Errorf("nextUserId (%d) is less than number of users (%d)", data.NextUserID, len(data.Users))
	}

	if data.NextTaskID < len(data.Tasks) {
		return fmt.Errorf("nextTaskId (%d) is less than number of tasks (%d)", data.NextTaskID, len(data.Tasks))
	}

	// Validate user IDs are unique
	userIDs := make(map[int]bool)
	for _, user := range data.Users {
		if userIDs[user.ID] {
			return fmt.Errorf("duplicate user ID: %d", user.ID)
		}
		userIDs[user.ID] = true
	}

	// Validate task IDs are unique and userIDs exist
	taskIDs := make(map[int]bool)
	for _, task := range data.Tasks {
		if taskIDs[task.ID] {
			return fmt.Errorf("duplicate task ID: %d", task.ID)
		}
		taskIDs[task.ID] = true

		if !userIDs[task.UserID] {
			return fmt.Errorf("task %d references non-existent user %d", task.ID, task.UserID)
		}
	}

	return nil
}

// applyLoadedData applies loaded data to the datastore
func (pm *Manager) applyLoadedData(data *PersistentData) {
	pm.dataStore.Lock()
	defer pm.dataStore.Unlock()

	// Apply loaded data
	pm.dataStore.SetUsersUnsafe(data.Users)
	pm.dataStore.SetTasksUnsafe(data.Tasks)
	pm.dataStore.SetNextUserIDUnsafe(data.NextUserID)
	pm.dataStore.SetNextTaskIDUnsafe(data.NextTaskID)
}

// ============================================================================
// SAVING TO FILE
// ============================================================================

// SaveToFile saves the current data to JSON file
// This is called asynchronously via RequestSave()
func (pm *Manager) SaveToFile() error {
	// Create backup of existing file
	if err := pm.createBackup(); err != nil {
		log.Printf("Warning: failed to create backup: %v", err)
	}

	// Get data from datastore
	data := pm.extractDataForSaving()

	// Marshal to JSON with pretty printing
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal data: %w", err)
	}

	// Write to temporary file first
	tempFile := pm.filePath + ".tmp"
	if err := os.WriteFile(tempFile, jsonData, FilePermissions); err != nil {
		return fmt.Errorf("failed to write temporary file: %w", err)
	}

	// Rename temporary file to actual file (atomic operation on most systems)
	if err := os.Rename(tempFile, pm.filePath); err != nil {
		os.Remove(tempFile) // Clean up temp file
		return fmt.Errorf("failed to rename temporary file: %w", err)
	}

	// Update last save time
	pm.lastSaveMutex.Lock()
	pm.lastSaveTime = time.Now()
	pm.lastSaveMutex.Unlock()

	log.Printf("Data saved to %s (Users: %d, Tasks: %d)",
		pm.filePath, len(data.Users), len(data.Tasks))

	return nil
}

// createBackup creates a backup of the current data file
func (pm *Manager) createBackup() error {
	// Check if current file exists
	if _, err := os.Stat(pm.filePath); os.IsNotExist(err) {
		return nil // Nothing to backup
	}

	// Read current file
	data, err := os.ReadFile(pm.filePath)
	if err != nil {
		return fmt.Errorf("failed to read file for backup: %w", err)
	}

	// Write backup
	if err := os.WriteFile(pm.backupPath, data, FilePermissions); err != nil {
		return fmt.Errorf("failed to write backup: %w", err)
	}

	return nil
}

// extractDataForSaving extracts current data from datastore for saving
func (pm *Manager) extractDataForSaving() *PersistentData {
	pm.dataStore.RLock()
	defer pm.dataStore.RUnlock()

	// Create copies of data
	users := make([]models.User, len(pm.dataStore.GetUsersUnsafe()))
	copy(users, pm.dataStore.GetUsersUnsafe())

	tasks := make([]models.Task, len(pm.dataStore.GetTasksUnsafe()))
	copy(tasks, pm.dataStore.GetTasksUnsafe())

	return &PersistentData{
		Users:      users,
		Tasks:      tasks,
		NextUserID: pm.dataStore.GetNextUserIDUnsafe(),
		NextTaskID: pm.dataStore.GetNextTaskIDUnsafe(),
		SavedAt:    time.Now().Format(time.RFC3339),
	}
}

// ============================================================================
// ASYNCHRONOUS SAVE
// ============================================================================

// RequestSave requests an asynchronous save operation
// This is non-blocking and uses debouncing to prevent too frequent saves
func (pm *Manager) RequestSave() {
	// Non-blocking send to save queue
	select {
	case pm.saveQueue <- struct{}{}:
		// Save request queued
	default:
		// Queue is full, save request will be picked up by next save
	}
}

// saveWorker is a background goroutine that processes save requests
func (pm *Manager) saveWorker() {
	ticker := time.NewTicker(SaveDebounceTime)
	defer ticker.Stop()

	pendingSave := false

	for {
		select {
		case <-pm.saveQueue:
			// Mark that we have a pending save request
			pendingSave = true

		case <-ticker.C:
			// Check if we have pending saves and enough time has passed
			if pendingSave {
				pm.lastSaveMutex.Lock()
				timeSinceLastSave := time.Since(pm.lastSaveTime)
				pm.lastSaveMutex.Unlock()

				if timeSinceLastSave >= SaveDebounceTime {
					if err := pm.SaveToFile(); err != nil {
						log.Printf("Error saving data: %v", err)
					}
					pendingSave = false
				}
			}

		case <-pm.shutdownSignal:
			// Final save before shutdown
			if pendingSave {
				if err := pm.SaveToFile(); err != nil {
					log.Printf("Error saving data on shutdown: %v", err)
				}
			}
			return
		}
	}
}

// Shutdown gracefully shuts down the persistence manager
func (pm *Manager) Shutdown() {
	close(pm.shutdownSignal)
	// Give it a moment to process final save
	time.Sleep(100 * time.Millisecond)
}

// ============================================================================
// MANUAL SAVE (for testing and debugging)
// ============================================================================

// ForceSave immediately saves data to file, bypassing debouncing
func (pm *Manager) ForceSave() error {
	return pm.SaveToFile()
}

// ============================================================================
// STATS AND MONITORING
// ============================================================================

// GetLastSaveTime returns the timestamp of the last successful save
func (pm *Manager) GetLastSaveTime() time.Time {
	pm.lastSaveMutex.Lock()
	defer pm.lastSaveMutex.Unlock()
	return pm.lastSaveTime
}

// GetFilePath returns the path to the data file
func (pm *Manager) GetFilePath() string {
	return pm.filePath
}

// FileExists returns true if the data file exists
func (pm *Manager) FileExists() bool {
	_, err := os.Stat(pm.filePath)
	return !os.IsNotExist(err)
}

// GetFileSize returns the size of the data file in bytes
func (pm *Manager) GetFileSize() (int64, error) {
	info, err := os.Stat(pm.filePath)
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}
