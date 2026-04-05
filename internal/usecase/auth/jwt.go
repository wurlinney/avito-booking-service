package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/user"
)

// TokenPair - пара access + refresh токенов.
type TokenPair struct {
	AccessToken  string
	RefreshToken string
}

// RefreshClaims - данные из refresh-токена.
type RefreshClaims struct {
	UserID uuid.UUID
	Role   user.Role
}

// ParseRefreshToken валидирует refresh-токен и возвращает claims.
func ParseRefreshToken(tokenString, secret string) (RefreshClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &jwt.MapClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(secret), nil
	})
	if err != nil {
		return RefreshClaims{}, fmt.Errorf("parse refresh token: %w", err)
	}

	claims, ok := token.Claims.(*jwt.MapClaims)
	if !ok || !token.Valid {
		return RefreshClaims{}, fmt.Errorf("parse refresh token: invalid claims")
	}

	mc := *claims
	tokenType, _ := mc["type"].(string)
	if tokenType != "refresh" {
		return RefreshClaims{}, fmt.Errorf("parse refresh token: not a refresh token")
	}

	userIDStr, _ := mc["user_id"].(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return RefreshClaims{}, fmt.Errorf("parse refresh token: invalid user_id")
	}

	roleStr, _ := mc["role"].(string)

	return RefreshClaims{UserID: userID, Role: user.Role(roleStr)}, nil
}

// GenerateTokenPair создает access-токен (15 мин) и refresh-токен (7 дней).
func GenerateTokenPair(userID uuid.UUID, role user.Role, secret string) (TokenPair, error) {
	now := time.Now().UTC()

	accessClaims := jwt.MapClaims{
		"user_id": userID.String(),
		"role":    string(role),
		"type":    "access",
		"exp":     now.Add(15 * time.Minute).Unix(),
		"iat":     now.Unix(),
	}
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	access, err := accessToken.SignedString([]byte(secret))
	if err != nil {
		return TokenPair{}, fmt.Errorf("sign access jwt: %w", err)
	}

	refreshClaims := jwt.MapClaims{
		"user_id": userID.String(),
		"role":    string(role),
		"type":    "refresh",
		"exp":     now.Add(7 * 24 * time.Hour).Unix(),
		"iat":     now.Unix(),
	}
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refresh, err := refreshToken.SignedString([]byte(secret))
	if err != nil {
		return TokenPair{}, fmt.Errorf("sign refresh jwt: %w", err)
	}

	return TokenPair{AccessToken: access, RefreshToken: refresh}, nil
}
