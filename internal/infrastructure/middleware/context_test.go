package middleware

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/user"
)

func TestUserIDContext(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()

	ctx = WithUserID(ctx, id)
	got, ok := UserIDFromContext(ctx)
	if !ok {
		t.Fatal("UserIDFromContext returned false")
	}
	if got != id {
		t.Errorf("UserIDFromContext: got %v, want %v", got, id)
	}
}

func TestUserIDFromContext_Missing(t *testing.T) {
	ctx := context.Background()
	_, ok := UserIDFromContext(ctx)
	if ok {
		t.Fatal("UserIDFromContext should return false for empty context")
	}
}

func TestRoleContext(t *testing.T) {
	ctx := context.Background()
	ctx = WithRole(ctx, user.RoleAdmin)

	got, ok := RoleFromContext(ctx)
	if !ok {
		t.Fatal("RoleFromContext returned false")
	}
	if got != user.RoleAdmin {
		t.Errorf("RoleFromContext: got %v, want %v", got, user.RoleAdmin)
	}
}

func TestRoleFromContext_Missing(t *testing.T) {
	ctx := context.Background()
	_, ok := RoleFromContext(ctx)
	if ok {
		t.Fatal("RoleFromContext should return false for empty context")
	}
}

func TestRequestIDContext(t *testing.T) {
	ctx := context.Background()
	ctx = WithRequestID(ctx, "req-123")

	got := RequestIDFromContext(ctx)
	if got != "req-123" {
		t.Errorf("RequestIDFromContext: got %v, want req-123", got)
	}
}

func TestRequestIDFromContext_Missing(t *testing.T) {
	ctx := context.Background()
	got := RequestIDFromContext(ctx)
	if got != "" {
		t.Errorf("RequestIDFromContext: got %v, want empty string", got)
	}
}
