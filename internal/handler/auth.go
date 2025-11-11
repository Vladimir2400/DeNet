package handler

import (
	"encoding/json"
	"net/http"

	"github.com/username/user-rewards-api/internal/errors"
	"github.com/username/user-rewards-api/internal/middleware"
	"github.com/username/user-rewards-api/internal/service"
)

type AuthHandler struct {
	userService *service.UserService
	jwtManager  *middleware.JWTManager
}

func NewAuthHandler(userService *service.UserService, jwtManager *middleware.JWTManager) *AuthHandler {
	return &AuthHandler{
		userService: userService,
		jwtManager:  jwtManager,
	}
}

type RegisterRequest struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

type AuthResponse struct {
	UserID int    `json:"user_id"`
	Token  string `json:"token"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		appErr := errors.NewInternalServer(err)
		WriteError(w, appErr)
		return
	}

	user, err := h.userService.CreateUser(r.Context(), req.Name, req.Password)
	if err != nil {
		appErr, ok := err.(*errors.AppError)
		if !ok {
			appErr = errors.NewInternalServer(err)
		}
		WriteError(w, appErr)
		return
	}

	token, err := h.jwtManager.GenerateToken(user.ID)
	if err != nil {
		WriteError(w, errors.NewInternalServer(err))
		return
	}

	response := AuthResponse{
		UserID: user.ID,
		Token:  token,
	}

	WriteJSON(w, http.StatusCreated, response)
}
