package list_available_slots

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/room"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/schedule"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/slot"
)

//go:generate mockgen -source=contract.go -destination=../../mocks/usecase/list_available_slots/mock.go -package=mock_list_available_slots

// RoomRepository - проверка существования переговорки.
type RoomRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (room.Room, error)
}

// ScheduleRepository - получение расписания переговорки.
type ScheduleRepository interface {
	GetByRoomID(ctx context.Context, roomID uuid.UUID) (schedule.Schedule, error)
}

// SlotRepository - создание и получение слотов.
type SlotRepository interface {
	BulkUpsert(ctx context.Context, slots []slot.Slot) error
	ListAvailable(ctx context.Context, roomID uuid.UUID, date time.Time) ([]slot.Slot, error)
}
