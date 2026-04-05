package create_room

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/room"
)

type UseCase struct {
	roomRepo RoomRepository
}

func New(roomRepo RoomRepository) *UseCase {
	return &UseCase{roomRepo: roomRepo}
}

type Input struct {
	Name        string
	Description *string
	Capacity    *int
}

// Execute создаёт новую переговорку.
func (uc *UseCase) Execute(ctx context.Context, in Input) (room.Room, error) {
	if err := room.ValidateCapacity(in.Capacity); err != nil {
		return room.Room{}, fmt.Errorf("create room: %w", err)
	}

	r := room.Room{
		ID:          uuid.New(),
		Name:        in.Name,
		Description: in.Description,
		Capacity:    in.Capacity,
		CreatedAt:   time.Now().UTC(),
	}

	created, err := uc.roomRepo.Create(ctx, r)
	if err != nil {
		return room.Room{}, fmt.Errorf("create room: %w", err)
	}

	return created, nil
}
