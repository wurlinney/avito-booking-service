package register

import (
	"context"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/user"
	ucRegister "github.com/wurlinney/test-backend-wurlinney/internal/usecase/register"
)

//go:generate mockgen -source=contract.go -destination=../../../mocks/handler/register/mock.go -package=mock_handler_register

// UseCase - интерфейс бизнес-логики регистрации.
type UseCase interface {
	Execute(ctx context.Context, in ucRegister.Input) (user.User, error)
}
