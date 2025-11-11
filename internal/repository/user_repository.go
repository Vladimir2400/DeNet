package repository

import (
	"context"
	"errors"

	"github.com/jmoiron/sqlx"
	"github.com/username/user-rewards-api/internal/domain"
)

type UserRepositoryImpl struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) UserRepository {
	return &UserRepositoryImpl{db: db}
}

func (r *UserRepositoryImpl) GetByID(ctx context.Context, id int) (*domain.User, error) {
	var user domain.User
	err := r.db.GetContext(ctx, &user, `
		SELECT id, name, password, points, referrer_id, created_at
		FROM users WHERE id = $1
	`, id)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepositoryImpl) GetByName(ctx context.Context, name string) (*domain.User, error) {
	var user domain.User
	err := r.db.GetContext(ctx, &user, `
		SELECT id, name, password, points, referrer_id, created_at
		FROM users WHERE name = $1
	`, name)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepositoryImpl) Create(ctx context.Context, user *domain.User) (*domain.User, error) {
	var id int
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO users (name, password, points)
		VALUES ($1, $2, $3)
		RETURNING id
	`, user.Name, user.Password, user.Points).Scan(&id)
	if err != nil {
		return nil, err
	}
	user.ID = id
	return user, nil
}

func (r *UserRepositoryImpl) GetLeaderboard(ctx context.Context, limit int) ([]*domain.User, error) {
	var users []*domain.User
	err := r.db.SelectContext(ctx, &users, `
		SELECT id, name, password, points, referrer_id, created_at
		FROM users
		ORDER BY points DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	return users, nil
}

func (r *UserRepositoryImpl) UpdatePoints(ctx context.Context, userID int, points int) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE users SET points = points + $1 WHERE id = $2
	`, points, userID)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return errors.New("user not found")
	}
	return nil
}

func (r *UserRepositoryImpl) SetReferrer(ctx context.Context, userID int, referrerID int) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE users SET referrer_id = $1 WHERE id = $2
	`, referrerID, userID)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return errors.New("user not found")
	}
	return nil
}
