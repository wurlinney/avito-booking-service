package user

import (
	"testing"
	"time"

	"github.com/google/uuid"

	domainUser "github.com/wurlinney/test-backend-wurlinney/internal/domain/user"
)

func TestToDomain(t *testing.T) {
	id := uuid.New()
	now := time.Now().UTC()

	m := userModel{
		ID:        id,
		Email:     "test@example.com",
		Password:  "hashed_password",
		Role:      "admin",
		CreatedAt: now,
	}

	got := toDomain(m)

	if got.ID != id {
		t.Errorf("ID: got %v, want %v", got.ID, id)
	}
	if got.Email != "test@example.com" {
		t.Errorf("Email: got %v, want test@example.com", got.Email)
	}
	if got.Password != "hashed_password" {
		t.Errorf("Password: got %v, want hashed_password", got.Password)
	}
	if got.Role != domainUser.RoleAdmin {
		t.Errorf("Role: got %v, want %v", got.Role, domainUser.RoleAdmin)
	}
	if !got.CreatedAt.Equal(now) {
		t.Errorf("CreatedAt: got %v, want %v", got.CreatedAt, now)
	}
}

func TestToDomain_UserRole(t *testing.T) {
	m := userModel{
		ID:        uuid.New(),
		Email:     "user@example.com",
		Password:  "",
		Role:      "user",
		CreatedAt: time.Now().UTC(),
	}

	got := toDomain(m)

	if got.Role != domainUser.RoleUser {
		t.Errorf("Role: got %v, want %v", got.Role, domainUser.RoleUser)
	}
	if got.Password != "" {
		t.Errorf("Password: got %v, want empty string", got.Password)
	}
}
