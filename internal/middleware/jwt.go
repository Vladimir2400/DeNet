package middleware

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// JWTManager управляет созданием и проверкой JWT токенов.
type JWTManager struct {
	secretKey string
	duration  time.Duration
}

// Claims содержит пользовательские claims для JWT токена.
type Claims struct {
	UserID int `json:"user_id`
	jwt.RegisteredClaims
}

// NewJWTManager создает новый экземпляр JWTManager с указанным секретным ключом и временем жизни токена.
func NewJWTManager(secretKey string, duration time.Duration) *JWTManager {
	return &JWTManager{
		secretKey: secretKey,
		duration:  duration,
	}
}

// GenerateToken генерирует JWT токен для указанного ID пользователя.
func (m *JWTManager) GenerateToken(userID int) (string, error) {
	claims := Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(m.duration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(m.secretKey))
}

// VerifyToken проверяет JWT токен и возвращает ID пользователя.
// Возвращает ошибку, если токен невалиден или истек.
func (m *JWTManager) VerifyToken(tokenString string) (int, error) {
	claims := &Claims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(m.secretKey), nil
	})

	if err != nil {
		return 0, err
	}

	if !token.Valid {
		return 0, errors.New("invalid token")
	}

	return claims.UserID, nil
}
