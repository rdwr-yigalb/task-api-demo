package models

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// TaskStatus represents the current status of a task
type TaskStatus string

const (
	StatusPending   TaskStatus = "pending"
	StatusInProgress TaskStatus = "in_progress"
	StatusCompleted TaskStatus = "completed"
)

// Task represents a single task item
type Task struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      TaskStatus `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// CreateTaskRequest represents the request body for creating a task
type CreateTaskRequest struct {
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      TaskStatus `json:"status,omitempty"`
}

// UpdateTaskRequest represents the request body for updating a task
type UpdateTaskRequest struct {
	Title       *string     `json:"title,omitempty"`
	Description *string     `json:"description,omitempty"`
	Status      *TaskStatus `json:"status,omitempty"`
}

// Validate checks if a CreateTaskRequest is valid
func (req *CreateTaskRequest) Validate() error {
	if req.Title == "" {
		return errors.New("title is required")
	}
	if len(req.Title) > 200 {
		return errors.New("title must be 200 characters or less")
	}
	if len(req.Description) > 1000 {
		return errors.New("description must be 1000 characters or less")
	}
	
	// Validate status if provided
	if req.Status != "" {
		if !isValidStatus(req.Status) {
			return errors.New("invalid status: must be 'pending', 'in_progress', or 'completed'")
		}
	}
	
	return nil
}

// Validate checks if an UpdateTaskRequest has at least one field and valid values
func (req *UpdateTaskRequest) Validate() error {
	if req.Title == nil && req.Description == nil && req.Status == nil {
		return errors.New("at least one field must be provided for update")
	}
	
	if req.Title != nil && len(*req.Title) > 200 {
		return errors.New("title must be 200 characters or less")
	}
	
	if req.Description != nil && len(*req.Description) > 1000 {
		return errors.New("description must be 1000 characters or less")
	}
	
	if req.Status != nil && !isValidStatus(*req.Status) {
		return errors.New("invalid status: must be 'pending', 'in_progress', or 'completed'")
	}
	
	return nil
}

// isValidStatus checks if a TaskStatus is one of the allowed values
func isValidStatus(status TaskStatus) bool {
	switch status {
	case StatusPending, StatusInProgress, StatusCompleted:
		return true
	default:
		return false
	}
}

// NewTask creates a new Task from a CreateTaskRequest
func NewTask(req CreateTaskRequest) *Task {
	now := time.Now()
	status := req.Status
	if status == "" {
		status = StatusPending // Default status
	}
	
	return &Task{
		ID:          uuid.New().String(),
		Title:       req.Title,
		Description: req.Description,
		Status:      status,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// Update applies an UpdateTaskRequest to a Task
func (t *Task) Update(req UpdateTaskRequest) {
	if req.Title != nil {
		t.Title = *req.Title
	}
	if req.Description != nil {
		t.Description = *req.Description
	}
	if req.Status != nil {
		t.Status = *req.Status
	}
	t.UpdatedAt = time.Now()
}