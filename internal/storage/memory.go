package storage

import (
	"errors"
	"sync"

	"github.com/rdwr-yigalb/task-api-demo/internal/models"
)

var (
	ErrTaskNotFound = errors.New("task not found")
)

// MemoryStorage implements in-memory storage for tasks
type MemoryStorage struct {
	tasks map[string]*models.Task
	mu    sync.RWMutex
}

// NewMemoryStorage creates a new MemoryStorage instance
func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		tasks: make(map[string]*models.Task),
	}
}

// Create adds a new task to storage
func (s *MemoryStorage) Create(task *models.Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.tasks[task.ID] = task
	return nil
}

// GetAll returns all tasks
func (s *MemoryStorage) GetAll() ([]*models.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tasks := make([]*models.Task, 0, len(s.tasks))
	for _, task := range s.tasks {
		tasks = append(tasks, task)
	}

	return tasks, nil
}

// GetByStatus returns tasks filtered by status
func (s *MemoryStorage) GetByStatus(status models.TaskStatus) ([]*models.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tasks := make([]*models.Task, 0)
	for _, task := range s.tasks {
		if task.Status == status {
			tasks = append(tasks, task)
		}
	}

	return tasks, nil
}

// GetByID returns a task by ID
func (s *MemoryStorage) GetByID(id string) (*models.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, exists := s.tasks[id]
	if !exists {
		return nil, ErrTaskNotFound
	}

	return task, nil
}

// Update updates an existing task
func (s *MemoryStorage) Update(id string, req models.UpdateTaskRequest) (*models.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, exists := s.tasks[id]
	if !exists {
		return nil, ErrTaskNotFound
	}

	task.Update(req)
	return task, nil
}

// Delete removes a task by ID
func (s *MemoryStorage) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.tasks[id]; !exists {
		return ErrTaskNotFound
	}

	delete(s.tasks, id)
	return nil
}
