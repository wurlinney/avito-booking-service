package middleware

import (
	"context"

	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/user"
)

type contextKey string

const (
	userIDKey    contextKey = "user_id"
	roleKey      contextKey = "role"
	requestIDKey contextKey = "request_id"
)

// WithUserID кладёт user_id в контекст.
func WithUserID(ctx context.Context, id uuid.UUID) context.Context {
	return context.WithValue(ctx, userIDKey, id)
}

// UserIDFromContext извлекает user_id из контекста.
func UserIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(userIDKey).(uuid.UUID)
	return id, ok
}

// WithRole кладёт роль в контекст.
func WithRole(ctx context.Context, role user.Role) context.Context {
	return context.WithValue(ctx, roleKey, role)
}

// RoleFromContext извлекает роль из контекста.
func RoleFromContext(ctx context.Context) (user.Role, bool) {
	role, ok := ctx.Value(roleKey).(user.Role)
	return role, ok
}

// WithRequestID кладёт request_id в контекст.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey, id)
}

// RequestIDFromContext извлекает request_id из контекста.
func RequestIDFromContext(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey).(string)
	return id
}
