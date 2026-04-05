package dummy_login

import (
	"context"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/user"
	"github.com/wurlinney/test-backend-wurlinney/internal/usecase/auth"
)

//go:generate mockgen -source=contract.go -destination=../../../mocks/handler/dummy_login/mock.go -package=mock_handler_dummy_login

// UseCase - интерфейс бизнес-логики dummy login.
type UseCase interface {
	Execute(ctx context.Context, role user.Role) (auth.TokenPair, error)
}
