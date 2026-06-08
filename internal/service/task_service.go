package service

import (
	"context"
	"errors"
	"strings"

	"github.com/houssam-mirrou/task-api/internal/domain"
	"github.com/houssam-mirrou/task-api/internal/repository"
)

var ErrInvalidTaskTitle = errors.New("task title is required")
var ErrTaskNotFound = errors.New("task not found")

type TaskService struct {
	repo repository.TaskRepository
}

func NewTaskService(repo repository.TaskRepository) *TaskService {
	return &TaskService{
		repo: repo,
	}
}

func (s *TaskService) CreateTask(ctx context.Context, req domain.CreateTaskRequest) (domain.Task, error) {
	req.Title = strings.TrimSpace(req.Title)

	if req.Title == "" {
		return domain.Task{}, ErrInvalidTaskTitle
	}

	return s.repo.Create(ctx, req)
}

func (s *TaskService) ListTasks(ctx context.Context) ([]domain.Task, error) {
	return s.repo.FindAll(ctx)
}

func (s *TaskService) Find(ctx context.Context, id int64) (domain.Task, error) {
	task, err := s.repo.Find(ctx, id)
	if err != nil {
		return domain.Task{}, err
	}

	return task, nil

}

func (s *TaskService) Delete(ctx context.Context, id int64) (bool, error) {
	return s.repo.Delete(ctx, id)
}

func (s *TaskService) Update(ctx context.Context, id int64, req domain.UpdateTaskRequest) (domain.Task, error) {
	req.Title = strings.TrimSpace(req.Title)

	if req.Title == "" {
		return domain.Task{}, ErrInvalidTaskTitle
	}

	return s.repo.Update(ctx, id, req)
}
