package login

import (
	"context"

	"github.com/wurlinney/test-backend-wurlinney/internal/usecase/auth"
)

//go:generate mockgen -source=contract.go -destination=../../../mocks/handler/login/mock.go -package=mock_handler_login

// UseCase - интерфейс бизнес-логики авторизации.
type UseCase interface {
	Execute(ctx context.Context, email, password string) (auth.TokenPair, error)
}
