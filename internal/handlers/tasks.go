package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/rdwr-yigalb/task-api-demo/internal/models"
	"github.com/rdwr-yigalb/task-api-demo/internal/storage"
)

// TaskHandler handles task-related HTTP requests
type TaskHandler struct {
	storage *storage.MemoryStorage
}

// NewTaskHandler creates a new TaskHandler
func NewTaskHandler(storage *storage.MemoryStorage) *TaskHandler {
	return &TaskHandler{
		storage: storage,
	}
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error"`
}

// sendError sends an error response
func sendError(w http.ResponseWriter, message string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(ErrorResponse{Error: message})
}

// sendJSON sends a JSON response
func sendJSON(w http.ResponseWriter, data interface{}, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(data)
}

// ListTasks handles GET /api/tasks
func (h *TaskHandler) ListTasks(w http.ResponseWriter, r *http.Request) {
	// Check for status query parameter
	statusParam := r.URL.Query().Get("status")
	
	var tasks []*models.Task
	var err error
	
	if statusParam != "" {
		// Validate status parameter
		status := models.TaskStatus(statusParam)
		if status != models.StatusPending && status != models.StatusInProgress && status != models.StatusCompleted {
			sendError(w, "invalid status: must be 'pending', 'in_progress', or 'completed'", http.StatusBadRequest)
			return
		}
		
		// Filter by status
		tasks, err = h.storage.GetByStatus(status)
	} else {
		// No filter - return all tasks
		tasks, err = h.storage.GetAll()
	}
	
	if err != nil {
		sendError(w, "Failed to retrieve tasks", http.StatusInternalServerError)
		return
	}

	sendJSON(w, tasks, http.StatusOK)
}

// GetTask handles GET /api/tasks/{id}
func (h *TaskHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	task, err := h.storage.GetByID(id)
	if err == storage.ErrTaskNotFound {
		sendError(w, "Task not found", http.StatusNotFound)
		return
	}
	if err != nil {
		sendError(w, "Failed to retrieve task", http.StatusInternalServerError)
		return
	}

	sendJSON(w, task, http.StatusOK)
}

// CreateTask handles POST /api/tasks
func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var req models.CreateTaskRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := req.Validate(); err != nil {
		sendError(w, err.Error(), http.StatusBadRequest)
		return
	}

	task := models.NewTask(req)

	if err := h.storage.Create(task); err != nil {
		sendError(w, "Failed to create task", http.StatusInternalServerError)
		return
	}

	sendJSON(w, task, http.StatusCreated)
}

// UpdateTask handles PUT /api/tasks/{id}
func (h *TaskHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var req models.UpdateTaskRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := req.Validate(); err != nil {
		sendError(w, err.Error(), http.StatusBadRequest)
		return
	}

	task, err := h.storage.Update(id, req)
	if err == storage.ErrTaskNotFound {
		sendError(w, "Task not found", http.StatusNotFound)
		return
	}
	if err != nil {
		sendError(w, "Failed to update task", http.StatusInternalServerError)
		return
	}

	sendJSON(w, task, http.StatusOK)
}

// DeleteTask handles DELETE /api/tasks/{id}
func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	err := h.storage.Delete(id)
	if err == storage.ErrTaskNotFound {
		sendError(w, "Task not found", http.StatusNotFound)
		return
	}
	if err != nil {
		sendError(w, "Failed to delete task", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
