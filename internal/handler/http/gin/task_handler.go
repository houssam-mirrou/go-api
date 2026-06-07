package ginhandler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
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

func (h *TaskHandler) RegisterRoutes(router *gin.Engine) {
	router.POST("/tasks", h.CreateTask)
	router.GET("/tasks", h.ListTasks)
	router.GET("/tasks/:id", h.Find)
}

func (h *TaskHandler) CreateTask(c *gin.Context) {
	var req domain.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, domain.TaskResponse{
			Success: false,
			Message: "Invalid JSON",
		})
		return
	}

	task, err := h.service.CreateTask(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidTaskTitle) {
			c.JSON(http.StatusBadRequest, domain.TaskResponse{
				Success: false,
				Message: err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, domain.TaskResponse{
			Success: false,
			Message: "Internal server error",
		})
		return
	}
	c.JSON(http.StatusCreated, domain.TaskResponse{
		Success: true,
		Message: "Task created successfully",
		Task:    task,
	})
}

func (h *TaskHandler) ListTasks(c *gin.Context) {
	tasks, err := h.service.ListTasks(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, domain.TasksResponse{
			Success: false,
			Message: "Internal server error",
			Tasks:   []domain.Task{},
		})
		return
	}
	c.JSON(http.StatusOK, domain.TasksResponse{
		Success: true,
		Message: "Tasks fetched successfully",
		Tasks:   tasks,
	})
}

func (h *TaskHandler) Find(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.TaskResponse{
			Success: false,
			Message: "Invalid task ID",
			Task:    domain.Task{},
		})
		return
	}
	task, err := h.service.Find(c.Request.Context(), id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, domain.TaskResponse{
			Success: false,
			Message: "Coudn't find your Task",
			Task:    domain.Task{},
		})
		return
	}
	c.JSON(http.StatusOK, domain.TaskResponse{
		Success: true,
		Message: "Task fetched successfully",
		Task:    task,
	})
}
