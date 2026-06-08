package postgres

import (
	"context"
	"errors"

	"github.com/houssam-mirrou/task-api/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TaskRepository struct {
	db *pgxpool.Pool
}

func NewTaskRepository(db *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{
		db: db,
	}
}

func (r *TaskRepository) Create(ctx context.Context, task domain.CreateTaskRequest) (domain.Task, error) {
	query := `
		INSERT INTO tasks (title, done)
		VALUES ($1, $2)
		RETURNING id, title, done, created_at
	`

	var createdTask domain.Task

	err := r.db.QueryRow(ctx, query, task.Title, task.Done).Scan(
		&createdTask.ID,
		&createdTask.Title,
		&createdTask.Done,
		&createdTask.CreatedAt,
	)

	if err != nil {
		return domain.Task{}, err
	}

	return createdTask, nil
}

func (r *TaskRepository) FindAll(ctx context.Context) ([]domain.Task, error) {
	query := `
		SELECT id, title, done, created_at
		FROM tasks
		ORDER BY id DESC
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []domain.Task

	for rows.Next() {
		var task domain.Task

		err := rows.Scan(
			&task.ID,
			&task.Title,
			&task.Done,
			&task.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

func (r *TaskRepository) Find(ctx context.Context, id int64) (domain.Task, error) {
	query := `
		SELECT id, title, done, created_at
		FROM tasks
		WHERE id = $1
	`
	var task domain.Task
	err := r.db.QueryRow(ctx, query, id).Scan(
		&task.ID,
		&task.Title,
		&task.Done,
		&task.CreatedAt,
	)
	if err != nil {
		return domain.Task{}, err
	}
	return task, nil
}

func (r *TaskRepository) Delete(ctx context.Context, id int64) (bool, error) {
	query := `
		DELETE 
		FROM tasks 
		WHERE id = $1
	`
	commandTag, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return false, err
	}
	if commandTag.RowsAffected() == 0 {
		return false, domain.ErrTaskNotFound
	}
	return true, err
}

func (r *TaskRepository) Update(ctx context.Context, id int64, req domain.UpdateTaskRequest) (domain.Task, error) {
	query := `
		UPDATE tasks
		SET title = $1, done = $2
		WHERE id = $3
		RETURNING id, title, done, created_at
	`

	var task domain.Task

	err := r.db.QueryRow(ctx, query, req.Title, req.Done, id).Scan(
		&task.ID,
		&task.Title,
		&task.Done,
		&task.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Task{}, domain.ErrTaskNotFound
		}

		return domain.Task{}, err
	}

	return task, nil
}
