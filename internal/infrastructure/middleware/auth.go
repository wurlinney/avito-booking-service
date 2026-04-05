package middleware

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/user"
	"github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/logger"
)

// Auth проверяет JWT из заголовка Authorization и извлекает user_id и role в контекст.
func Auth(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tokenString, ok := extractBearerToken(r)
			if !ok {
				writeJSON(w, http.StatusUnauthorized, `{"error":{"code":"UNAUTHORIZED","message":"missing or invalid authorization header"}}`)
				return
			}

			claims, err := parseToken(tokenString, secret)
			if err != nil {
				writeJSON(w, http.StatusUnauthorized, `{"error":{"code":"UNAUTHORIZED","message":"invalid token"}}`)
				return
			}

			if claims.Type != "" && claims.Type != "access" {
				writeJSON(w, http.StatusUnauthorized, `{"error":{"code":"UNAUTHORIZED","message":"invalid token type"}}`)
				return
			}

			ctx := WithUserID(r.Context(), claims.UserID)
			ctx = WithRole(ctx, claims.Role)

			ctx = logger.WithAttrs(ctx, slog.String("user_id", claims.UserID.String()))

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRole возвращает middleware, который проверяет, что роль из контекста совпадает с требуемой.
func RequireRole(role user.Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctxRole, ok := RoleFromContext(r.Context())
			if !ok || ctxRole != role {
				writeJSON(w, http.StatusForbidden, `{"error":{"code":"FORBIDDEN","message":"forbidden"}}`)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// tokenClaims - claims из JWT-токена.
type tokenClaims struct {
	jwt.RegisteredClaims
	UserID uuid.UUID `json:"user_id"`
	Role   user.Role `json:"role"`
	Type   string    `json:"type"`
}

func extractBearerToken(r *http.Request) (string, bool) {
	auth := r.Header.Get("Authorization")
	token, found := strings.CutPrefix(auth, "Bearer ")
	return token, found && token != ""
}

// parseToken валидирует JWT и проверяет алгоритм подписи (только HMAC).
func parseToken(tokenString, secret string) (*tokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &tokenClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*tokenClaims)
	if !ok || !token.Valid {
		return nil, jwt.ErrTokenInvalidClaims
	}

	return claims, nil
}
