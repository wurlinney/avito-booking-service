package register

import (
	"context"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/user"
)

//go:generate mockgen -source=contract.go -destination=../../mocks/usecase/register/mock.go -package=mock_register

// UserRepository - создание пользователя.
type UserRepository interface {
	Create(ctx context.Context, u user.User) (user.User, error)
}
