package list_rooms

import (
	"context"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/room"
)

//go:generate mockgen -source=contract.go -destination=../../mocks/usecase/list_rooms/mock.go -package=mock_list_rooms

// RoomRepository - интерфейс для получения списка переговорок.
type RoomRepository interface {
	List(ctx context.Context) ([]room.Room, error)
}
