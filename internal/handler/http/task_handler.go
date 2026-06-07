package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/houssam-mirrou/task-api/internal/domain"
	"github.com/houssam-mirrou/task-api/internal/service"
)

type TaskHandler struct {
	service *service.TaskService
}

func NewTaskHandler(service *service.TaskService) *TaskHandler {
	return &TaskHandler{
		service: service,
	}
}

func (h *TaskHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /tasks", h.CreateTask)
	mux.HandleFunc("GET /tasks", h.ListTasks)
}

func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateTaskRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		response := domain.TaskResponse{
			Success: false,
			Message: "Invalid JSON body",
		}

		writeJSON(w, http.StatusBadRequest, response)
		return
	}

	task, err := h.service.CreateTask(r.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidTaskTitle) {
			response := domain.TaskResponse{
				Success: false,
				Message: err.Error(),
			}

			writeJSON(w, http.StatusBadRequest, response)
			return
		}

		response := domain.TaskResponse{
			Success: false,
			Message: "Internal server error",
		}

		writeJSON(w, http.StatusInternalServerError, response)
		return
	}

	response := domain.TaskResponse{
		Success: true,
		Message: "Task created successfully",
		Task:    task,
	}

	writeJSON(w, http.StatusCreated, response)
}

func (h *TaskHandler) ListTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.service.ListTasks(r.Context())
	if err != nil {
		response := domain.TasksResponse{
			Success: false,
			Message: "Internal server error",
			Tasks:   []domain.Task{},
		}

		writeJSON(w, http.StatusInternalServerError, response)
		return
	}

	response := domain.TasksResponse{
		Success: true,
		Message: "Tasks fetched successfully",
		Tasks:   tasks,
	}

	writeJSON(w, http.StatusOK, response)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(data)
}
