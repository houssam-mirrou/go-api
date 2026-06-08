package domain

import (
	"time"
)

type Task struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

type UpdateTaskRequest struct {
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

type CreateTaskRequest struct {
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

type TaskResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Task    Task   `json:"task,omitempty"`
}

type TasksResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Tasks   []Task `json:"tasks"`
}
