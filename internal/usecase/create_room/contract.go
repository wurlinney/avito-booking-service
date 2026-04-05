package create_room

import (
	"context"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/room"
)

//go:generate mockgen -source=contract.go -destination=../../mocks/usecase/create_room/mock.go -package=mock_create_room

// RoomRepository - интерфейс для создания переговорок.
type RoomRepository interface {
	Create(ctx context.Context, r room.Room) (room.Room, error)
}
