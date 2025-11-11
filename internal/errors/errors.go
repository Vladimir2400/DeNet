package errors

import "fmt"

type ErrorType string

const (
	ErrUserNotFound    ErrorType = "user_not_found"
	ErrInvalidPassword ErrorType = "invalid_password"
	ErrUserExists      ErrorType = "user_exists"
	ErrInvalidToken    ErrorType = "invalid_token"
	ErrTaskNotFound    ErrorType = "task_not_found"
	ErrTaskCompleted   ErrorType = "task_already_completed"
	ErrInvalidReferrer ErrorType = "invalid_referrer"
	ErrUnauthorized    ErrorType = "unauthorized"
	ErrInternalServer  ErrorType = "internal_server_error"
)

type AppError struct {
	Type    ErrorType `json:"type"`
	Message string    `json:"message"`
	Code    int       `json:"code"`
}

func (e *AppError) Error() string {
	return fmt.Sprintf("[%s] %s", e.Type, e.Message)
}

func NewUserNotFound(userID int) *AppError {
	return &AppError{
		Type:    ErrUserNotFound,
		Message: fmt.Sprintf("user %d not found", userID),
		Code:    404,
	}
}

func NewInvalidPassword() *AppError {
	return &AppError{
		Type:    ErrInvalidPassword,
		Message: "invalid username or password",
		Code:    401,
	}
}

func NewUserExists() *AppError {
	return &AppError{
		Type:    ErrUserExists,
		Message: "user already exists",
		Code:    409,
	}
}

func NewUnauthorized() *AppError {
	return &AppError{
		Type:    ErrUnauthorized,
		Message: "unauthorized",
		Code:    401,
	}
}

func NewTaskAlreadyCompleted(taskID int) *AppError {
	return &AppError{
		Type:    ErrTaskCompleted,
		Message: fmt.Sprintf("task %d already completed", taskID),
		Code:    400,
	}
}

func NewInvalidReferrer(referrerID int) *AppError {
	return &AppError{
		Type:    ErrInvalidReferrer,
		Message: fmt.Sprintf("referrer %d not found", referrerID),
		Code:    400,
	}
}

func NewInternalServer(err error) *AppError {
	return &AppError{
		Type:    ErrInternalServer,
		Message: "internal server error",
		Code:    500,
	}
}

func NewTaskNotFound(taskID int) *AppError {
	return &AppError{
		Type:    ErrTaskNotFound,
		Message: fmt.Sprintf("task %d not found", taskID),
		Code:    404,
	}
}

func NewError(errType string, message string) *AppError {
	return &AppError{
		Type:    ErrorType(errType),
		Message: message,
		Code:    400,
	}
}

func NewInvalidToken() *AppError {
	return &AppError{
		Type:    ErrInvalidToken,
		Message: "invalid or expired token",
		Code:    401,
	}
}
