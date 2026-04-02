package user

import (
	"time"

	"github.com/google/uuid"
)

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
