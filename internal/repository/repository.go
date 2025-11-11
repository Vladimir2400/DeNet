package repository

import (
	"context"

	"github.com/username/user-rewards-api/internal/domain"
)

// UserRepository — контракт для работы с пользователями
type UserRepository interface {
	GetByID(ctx context.Context, id int) (*domain.User, error)
	GetByName(ctx context.Context, name string) (*domain.User, error)
	Create(ctx context.Context, user *domain.User) (*domain.User, error)
	GetLeaderboard(ctx context.Context, limit int) ([]*domain.User, error)
	UpdatePoints(ctx context.Context, userID int, points int) error
	SetReferrer(ctx context.Context, userID int, referrerID int) error
}

// TaskRepository — контракт для работы с задачами
type TaskRepository interface {
	GetByID(ctx context.Context, id int) (*domain.Task, error)
	GetAll(ctx context.Context) ([]*domain.Task, error)
}

// UserTaskRepository — контракт для работы с выполненными задачами
type UserTaskRepository interface {
	Create(ctx context.Context, userTask *domain.UserTask) error
	IsCompleted(ctx context.Context, userID int, taskID int) (bool, error)
}
