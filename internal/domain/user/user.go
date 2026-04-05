package user

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain"
)

const MinPasswordLength = 8

type Role string

const (
	RoleAdmin Role = "admin"
	RoleUser  Role = "user"
)

func (r Role) IsValid() bool {
	return r == RoleAdmin || r == RoleUser
}

type User struct {
	ID        uuid.UUID
	Email     string
	Password  string // bcrypt-хеш; пустая строка для пользователей из dummyLogin
	Role      Role
	CreatedAt time.Time
}

// ValidatePassword проверяет, что пароль соответствует бизнес-требованиям.
func ValidatePassword(password string) error {
	if len(password) < MinPasswordLength {
		return fmt.Errorf("password must be at least %d characters: %w", MinPasswordLength, domain.ErrInvalidRequest)
	}
	return nil
}
