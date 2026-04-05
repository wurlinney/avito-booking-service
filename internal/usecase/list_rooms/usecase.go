package list_rooms

import (
	"context"
	"fmt"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/room"
)

type UseCase struct {
	roomRepo RoomRepository
}

func New(roomRepo RoomRepository) *UseCase {
	return &UseCase{roomRepo: roomRepo}
}

// Execute возвращает список всех переговорок.
func (uc *UseCase) Execute(ctx context.Context) ([]room.Room, error) {
	rooms, err := uc.roomRepo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list rooms: %w", err)
	}
	return rooms, nil
}
