package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/username/user-rewards-api/internal/errors"
	"github.com/username/user-rewards-api/internal/service"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

type GetUserStatusResponse struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Points     int    `json:"points"`
	ReferrerID *int   `json:"referrer_id"`
	CreatedAt  string `json:"created_at"`
}

// GetUserStatus - GET /users/{id}/status
func (h *UserHandler) GetUserStatus(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		WriteError(w, errors.NewError("invalid_user_id", "Invalid user ID"))
		return
	}

	user, err := h.userService.GetUser(r.Context(), userID)
	if err != nil {
		appErr, ok := err.(*errors.AppError)
		if !ok {
			appErr = errors.NewInternalServer(err)
		}
		WriteError(w, appErr)
		return
	}

	response := GetUserStatusResponse{
		ID:         user.ID,
		Name:       user.Name,
		Points:     user.Points,
		ReferrerID: user.ReferrerID,
		CreatedAt:  user.CreatedAt.String(),
	}

	WriteSuccess(w, http.StatusOK, response)
}

type LeaderboardUser struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Points int    `json:"points"`
}

// GetLeaderboard - GET /users/leaderboard
func (h *UserHandler) GetLeaderboard(w http.ResponseWriter, r *http.Request) {
	limit := 10
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	users, err := h.userService.GetLeaderboard(r.Context(), limit)
	if err != nil {
		WriteError(w, errors.NewInternalServer(err))
		return
	}

	response := make([]LeaderboardUser, 0, len(users))
	for _, user := range users {
		response = append(response, LeaderboardUser{
			ID:     user.ID,
			Name:   user.Name,
			Points: user.Points,
		})
	}

	WriteSuccess(w, http.StatusOK, response)
}

type CompleteTaskRequest struct {
	TaskID int `json:"task_id"`
}

// CompleteTask - POST /users/{id}/task/complete
func (h *UserHandler) CompleteTask(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		WriteError(w, errors.NewError("invalid_user_id", "Invalid user ID"))
		return
	}

	var req CompleteTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, errors.NewError("invalid_request", "Invalid request body"))
		return
	}

	err = h.userService.CompleteTask(r.Context(), userID, req.TaskID)
	if err != nil {
		appErr, ok := err.(*errors.AppError)
		if !ok {
			appErr = errors.NewInternalServer(err)
		}
		WriteError(w, appErr)
		return
	}

	WriteSuccess(w, http.StatusOK, map[string]string{
		"message": "task completed successfully",
	})
}

type ApplyReferralRequest struct {
	ReferrerID int `json:"referrer_id"`
}

// ApplyReferral - POST /users/{id}/referrer
func (h *UserHandler) ApplyReferral(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		WriteError(w, errors.NewError("invalid_user_id", "Invalid user ID"))
		return
	}

	var req ApplyReferralRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, errors.NewError("invalid_request", "Invalid request body"))
		return
	}

	err = h.userService.ApplyReferral(r.Context(), userID, req.ReferrerID)
	if err != nil {
		appErr, ok := err.(*errors.AppError)
		if !ok {
			appErr = errors.NewInternalServer(err)
		}
		WriteError(w, appErr)
		return
	}

	WriteSuccess(w, http.StatusOK, map[string]string{
		"message": "referral applied successfully",
	})
}
