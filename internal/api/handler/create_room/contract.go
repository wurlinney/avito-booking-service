package create_room

import (
	"context"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/room"
	ucCreateRoom "github.com/wurlinney/test-backend-wurlinney/internal/usecase/create_room"
)

//go:generate mockgen -source=contract.go -destination=../../../mocks/handler/create_room/mock.go -package=mock_handler_create_room

type UseCase interface {
	Execute(ctx context.Context, in ucCreateRoom.Input) (room.Room, error)
}
