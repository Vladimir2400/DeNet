package service

import (
	"context"

	"golang.org/x/crypto/bcrypt"

	"github.com/username/user-rewards-api/internal/domain"
	"github.com/username/user-rewards-api/internal/errors"
	"github.com/username/user-rewards-api/internal/repository"
)

// UserService предоставляет бизнес-логику для работы с пользователями, задачами и реферальной системой.
type UserService struct {
	userRepo     repository.UserRepository
	taskRepo     repository.TaskRepository
	userTaskRepo repository.UserTaskRepository
}

// NewUserService создает новый экземпляр UserService с указанными репозиториями.
func NewUserService(
	userRepo repository.UserRepository,
	taskRepo repository.TaskRepository,
	userTaskRepo repository.UserTaskRepository,
) *UserService {
	return &UserService{
		userRepo:     userRepo,
		taskRepo:     taskRepo,
		userTaskRepo: userTaskRepo,
	}
}

// CreateUser создает нового пользователя с указанным именем и паролем.
// Проверяет уникальность имени и хеширует пароль с помощью bcrypt.
func (s *UserService) CreateUser(ctx context.Context, name, password string) (*domain.User, error) {
	// Проверяем, что пользователь уже не существует
	existing, _ := s.userRepo.GetByName(ctx, name)
	if existing != nil {
		return nil, errors.NewUserExists()
	}

	// Хешируем пароль с bcrypt
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.NewInternalServer(err)
	}

	// Создаём пользователя
	user := &domain.User{
		Name:     name,
		Password: string(hashedPassword),
		Points:   0,
	}

	return s.userRepo.Create(ctx, user)
}

// GetUser получает пользователя по ID.
func (s *UserService) GetUser(ctx context.Context, userID int) (*domain.User, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, errors.NewUserNotFound(userID)
	}
	return user, nil
}

// GetLeaderboard получает топ пользователей по количеству очков.
func (s *UserService) GetLeaderboard(ctx context.Context, limit int) ([]*domain.User, error) {
	return s.userRepo.GetLeaderboard(ctx, limit)
}

// CompleteTask отмечает задачу как выполненную и начисляет очки пользователю.
// Также начисляет бонус рефереру, если он есть.
func (s *UserService) CompleteTask(ctx context.Context, userID int, taskID int) error {
	// 1. Проверяем, что пользователь существует
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return errors.NewUserNotFound(userID)
	}

	// 2. Проверяем, что задача существует
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return errors.NewTaskNotFound(taskID)
	}

	// 3. Проверяем, что задача уже не выполнена
	completed, err := s.userTaskRepo.IsCompleted(ctx, userID, taskID)
	if err != nil {
		return errors.NewInternalServer(err)
	}
	if completed {
		return errors.NewTaskAlreadyCompleted(taskID)
	}

	// 4. Сохраняем запись о выполнении задачи
	userTask := &domain.UserTask{
		UserID: userID,
		TaskID: taskID,
	}
	if err := s.userTaskRepo.Create(ctx, userTask); err != nil {
		return errors.NewInternalServer(err)
	}

	// 5. Добавляем поинты пользователю
	if err := s.userRepo.UpdatePoints(ctx, userID, task.Reward); err != nil {
		return errors.NewInternalServer(err)
	}

	// 6. Если есть реферер, даём ему тоже поинты (бонус за приглашение активного пользователя)
	if user.ReferrerID != nil {
		referralBonus := task.Reward / 2 // 50% от награды за задачу
		_ = s.userRepo.UpdatePoints(ctx, *user.ReferrerID, referralBonus)
	}

	return nil
}

// ApplyReferral устанавливает реферера для пользователя и начисляет бонусы обоим.
// Проверяет, что пользователь еще не имеет реферера и не пытается установить самого себя.
func (s *UserService) ApplyReferral(ctx context.Context, userID int, referrerID int) error {
	// 1. Проверяем, что текущий пользователь существует
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return errors.NewUserNotFound(userID)
	}

	// 2. Проверяем, что у пользователя уже есть реферер
	if user.ReferrerID != nil {
		return errors.NewError("referral_already_set", "User already has a referrer")
	}

	// 3. Проверяем, что реферер существует
	_, err = s.userRepo.GetByID(ctx, referrerID)
	if err != nil {
		return errors.NewInvalidReferrer(referrerID)
	}

	// 4. Проверяем, что не пытаемся установить самого себя в рефереры
	if userID == referrerID {
		return errors.NewError("invalid_referrer", "Cannot refer yourself")
	}

	// 5. Устанавливаем реферера
	if err := s.userRepo.SetReferrer(ctx, userID, referrerID); err != nil {
		return errors.NewInternalServer(err)
	}

	// 6. Даём бонус за регистрацию по реферальной ссылке
	referralBonus := 50 // поинты за реферальную регистрацию
	if err := s.userRepo.UpdatePoints(ctx, userID, referralBonus); err != nil {
		return errors.NewInternalServer(err)
	}

	// 7. Даём бонус реферу за приглашение нового пользователя
	referrerBonus := 25
	if err := s.userRepo.UpdatePoints(ctx, referrerID, referrerBonus); err != nil {
		return errors.NewInternalServer(err)
	}

	return nil
}
