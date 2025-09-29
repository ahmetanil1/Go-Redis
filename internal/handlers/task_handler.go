package handlers

import (
	"encoding/json"
	"net/http"
	"task-manager/internal/models"
	"task-manager/internal/services"
)

// TaskHandler handles HTTP requests
type TaskHandler struct {
	Service *services.TaskService
}

// NewTaskHandler creates a new TaskHandler
func NewTaskHandler(service *services.TaskService) *TaskHandler {
	return &TaskHandler{
		Service: service,
	}
}

// TasksHandler handles GET and POST /tasks
func (h *TaskHandler) TasksHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		title := r.URL.Query().Get("title")
		if title == "" {
			// return all tasks
			tasks, err := h.Service.GetAllTasks()
			if err != nil {
				http.Error(w, err.Error(), http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(tasks)
			return
		}

		// return single task by title
		task, err := h.Service.GetTask(title)
		if err != nil {
			http.Error(w, "task not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(task)

	case http.MethodPost:
		var task models.Task
		if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := h.Service.CreateTask(&task); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusCreated)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(task)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
