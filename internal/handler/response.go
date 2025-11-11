package handler

import (
	"encoding/json"
	"net/http"

	"github.com/username/user-rewards-api/internal/errors"
)

type Response struct {
	Success bool             `json:"success"`
	Data    interface{}      `json:"data, omiempty"`
	Error   *errors.AppError `json:"error, omiempty"`
}

func WriteJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

func WriteError(w http.ResponseWriter, appErr *errors.AppError) {
	response := Response{
		Success: false,
		Error:   appErr,
	}

	WriteJSON(w, appErr.Code, response)
}
func WriteSuccess(w http.ResponseWriter, statusCode int, data interface{}) {
	response := Response{
		Success: true,
		Data:    data,
	}

	WriteJSON(w, statusCode, response)
}
