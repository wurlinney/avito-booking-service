package create_schedule

import (
	"context"

	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/room"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/schedule"
)

//go:generate mockgen -source=contract.go -destination=../../mocks/usecase/create_schedule/mock.go -package=mock_create_schedule

// TxManager - менеджер транзакций.
type TxManager interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

// RoomRepository - проверка существования переговорки.
type RoomRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (room.Room, error)
}

// ScheduleRepository - создание расписания.
type ScheduleRepository interface {
	Create(ctx context.Context, s schedule.Schedule) (schedule.Schedule, error)
}
