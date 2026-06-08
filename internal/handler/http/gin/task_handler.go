package ginhandler

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/houssam-mirrou/task-api/internal/domain"
	"github.com/houssam-mirrou/task-api/internal/response"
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
	router.DELETE("/tasks/:id", h.Delete)
	router.PUT("/tasks/:id", h.Update)
}

func (h *TaskHandler) CreateTask(c *gin.Context) {
	var req domain.CreateTaskRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid JSON body")
		return
	}

	task, err := h.service.CreateTask(c.Request.Context(), req)
	if err != nil {
		handleTaskError(c, err)
		return
	}

	response.Created(c, "Task created successfully", task)
}

func (h *TaskHandler) ListTasks(c *gin.Context) {
	tasks, err := h.service.ListTasks(c.Request.Context())
	if err != nil {
		handleTaskError(c, err)
		return
	}

	response.OK(c, "Tasks fetched successfully", tasks)
}

func (h *TaskHandler) Find(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid task ID")
		return
	}

	task, err := h.service.Find(c.Request.Context(), id)
	if err != nil {
		handleTaskError(c, err)
		return
	}

	response.OK(c, "Task fetched successfully", task)
}

func (h *TaskHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid task ID")
		return
	}
	deleted, err := h.service.Delete(c.Request.Context(), id)
	if err != nil {
		handleTaskError(c, err)
		return
	}
	response.OK(c, "Deleted successfully", deleted)
}

func (h *TaskHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid task ID")
		return
	}
	var temp domain.UpdateTaskRequest
	if err := c.ShouldBindJSON(&temp); err != nil {
		response.BadRequest(c, "Invalid JSON body")
		return
	}
	task, err := h.service.Update(c.Request.Context(), id, temp)
	if err != nil {
		handleTaskError(c, err)
		return
	}
	response.OK(c, "Updated successfully", task)
}

func handleTaskError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrTaskNotFound):
		response.NotFound(c, "Task not found")

	case errors.Is(err, service.ErrInvalidTaskTitle):
		response.BadRequest(c, err.Error())
	default:
		response.InternalServerError(c, "Internal server error")
	}
}
