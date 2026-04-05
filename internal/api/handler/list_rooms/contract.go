package list_rooms

import (
	"context"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/room"
)

//go:generate mockgen -source=contract.go -destination=../../../mocks/handler/list_rooms/mock.go -package=mock_handler_list_rooms

type UseCase interface {
	Execute(ctx context.Context) ([]room.Room, error)
}
