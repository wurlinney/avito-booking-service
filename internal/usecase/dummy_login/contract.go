package dummy_login

import (
	"context"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/user"
)

//go:generate mockgen -source=contract.go -destination=../../mocks/usecase/dummy_login/mock.go -package=mock_dummy_login

// UserRepository - интерфейс для работы с пользователями.
type UserRepository interface {
	Upsert(ctx context.Context, u user.User) (user.User, error)
}
