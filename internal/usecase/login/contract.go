package login

import (
	"context"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/user"
)

//go:generate mockgen -source=contract.go -destination=../../mocks/usecase/login/mock.go -package=mock_login

// UserRepository - поиск пользователя по email.
type UserRepository interface {
	GetByEmail(ctx context.Context, email string) (user.User, error)
}
