package repository

import (
	"context"

	"github.com/houssam-mirrou/task-api/internal/domain"
)

type TaskRepository interface {
	Create(ctx context.Context, task domain.CreateTaskRequest) (domain.Task, error)
	FindAll(ctx context.Context) ([]domain.Task, error)
	Find(ctx context.Context, id int64) (domain.Task, error)
	Delete(ctx context.Context, id int64) (bool, error)
	Update(ctx context.Context, id int64, task domain.UpdateTaskRequest) (domain.Task, error)
}
