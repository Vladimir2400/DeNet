package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/username/user-rewards-api/internal/errors"
)

// UserIDKey - ключ для хранения ID пользователя в контексте.
const UserIDKey = "user_id"

// AuthMiddleware возвращает middleware для проверки JWT токена из заголовка Authorization.
// Ожидает формат "Bearer <token>" и добавляет ID пользователя в контекст запроса.
func AuthMiddleware(jwtManager *JWTManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Получаем токен из Authorization header
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				writeErrorJSON(w, errors.NewUnauthorized())
				return
			}

			// Ожидаем формат "Bearer <token>"
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || parts[0] != "Bearer" {
				writeErrorJSON(w, errors.NewUnauthorized())
				return
			}

			token := parts[1]

			// Проверяем токен
			userID, err := jwtManager.VerifyToken(token)
			if err != nil {
				writeErrorJSON(w, errors.NewInvalidToken())
				return
			}

			// Сохраняем userID в context
			ctx := context.WithValue(r.Context(), UserIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetUserIDFromContext извлекает ID пользователя из контекста.
// Возвращает 0, если ID не найден или имеет неверный тип.
func GetUserIDFromContext(ctx context.Context) int {
	userID, ok := ctx.Value(UserIDKey).(int)
	if !ok {
		return 0
	}
	return userID
}

// writeErrorJSON записывает ответ с ошибкой в формате JSON со стандартной структурой.
func writeErrorJSON(w http.ResponseWriter, appErr *errors.AppError) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(appErr.Code)

	response := map[string]interface{}{
		"success": false,
		"error":   appErr,
	}

	json.NewEncoder(w).Encode(response)
}
