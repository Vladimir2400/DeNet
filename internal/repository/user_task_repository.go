package repository

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/username/user-rewards-api/internal/domain"
)

type UserTaskRepositoryImpl struct {
	db *sqlx.DB
}

func NewUserTaskRepository(db *sqlx.DB) UserTaskRepository {
	return &UserTaskRepositoryImpl{db: db}
}

func (r *UserTaskRepositoryImpl) Create(ctx context.Context, userTask *domain.UserTask) error {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO user_tasks (user_id, task_id)
		VALUES ($1, $2)
		RETURNING id
	`, userTask.UserID, userTask.TaskID).Scan(&userTask.ID)
	if err != nil {
		return err
	}
	return nil
}

func (r *UserTaskRepositoryImpl) IsCompleted(ctx context.Context, userID int, taskID int) (bool, error) {
	var count int
	err := r.db.GetContext(ctx, &count, `
		SELECT COUNT(*) FROM user_tasks
		WHERE user_id = $1 AND task_id = $2
	`, userID, taskID)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
