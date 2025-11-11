package repository

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/username/user-rewards-api/internal/domain"
)

type TaskRepositoryImpl struct {
	db *sqlx.DB
}

func NewTaskRepository(db *sqlx.DB) TaskRepository {
	return &TaskRepositoryImpl{db: db}
}

func (r *TaskRepositoryImpl) GetByID(ctx context.Context, id int) (*domain.Task, error) {
	var task domain.Task
	err := r.db.GetContext(ctx, &task, `
		SELECT id, type, name, reward, created_at
		FROM tasks WHERE id = $1
	`, id)
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *TaskRepositoryImpl) GetAll(ctx context.Context) ([]*domain.Task, error) {
	var tasks []*domain.Task
	err := r.db.SelectContext(ctx, &tasks, `
		SELECT id, type, name, reward, created_at
		FROM tasks
	`)
	if err != nil {
		return nil, err
	}
	return tasks, nil
}
