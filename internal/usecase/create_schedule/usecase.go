package create_schedule

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/schedule"
)

const timeLayout = "15:04"

type UseCase struct {
	txManager    TxManager
	roomRepo     RoomRepository
	scheduleRepo ScheduleRepository
}

func New(txManager TxManager, roomRepo RoomRepository, scheduleRepo ScheduleRepository) *UseCase {
	return &UseCase{txManager: txManager, roomRepo: roomRepo, scheduleRepo: scheduleRepo}
}

type Input struct {
	RoomID     uuid.UUID
	DaysOfWeek []schedule.Weekday
	StartTime  string // "HH:MM"
	EndTime    string // "HH:MM"
}

// Execute создает расписание для переговорки в транзакции.
func (uc *UseCase) Execute(ctx context.Context, in Input) (schedule.Schedule, error) {
	if len(in.DaysOfWeek) == 0 {
		return schedule.Schedule{}, fmt.Errorf("create schedule: days_of_week is required: %w", domain.ErrInvalidRequest)
	}
	for _, d := range in.DaysOfWeek {
		if !d.IsValid() {
			return schedule.Schedule{}, fmt.Errorf("create schedule: invalid day_of_week %d: %w", d, domain.ErrInvalidRequest)
		}
	}
	startTime, err := time.Parse(timeLayout, in.StartTime)
	if err != nil {
		return schedule.Schedule{}, fmt.Errorf("create schedule: invalid start_time format (expected HH:MM): %w", domain.ErrInvalidRequest)
	}
	endTime, err := time.Parse(timeLayout, in.EndTime)
	if err != nil {
		return schedule.Schedule{}, fmt.Errorf("create schedule: invalid end_time format (expected HH:MM): %w", domain.ErrInvalidRequest)
	}
	if !startTime.Before(endTime) {
		return schedule.Schedule{}, fmt.Errorf("create schedule: start_time must be before end_time: %w", domain.ErrInvalidRequest)
	}

	var created schedule.Schedule

	err = uc.txManager.Do(ctx, func(ctx context.Context) error {
		if _, err := uc.roomRepo.GetByID(ctx, in.RoomID); err != nil {
			return fmt.Errorf("get room: %w", err)
		}

		s := schedule.Schedule{
			ID:         uuid.New(),
			RoomID:     in.RoomID,
			DaysOfWeek: in.DaysOfWeek,
			StartTime:  in.StartTime,
			EndTime:    in.EndTime,
		}

		var err error
		created, err = uc.scheduleRepo.Create(ctx, s)
		if err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return schedule.Schedule{}, fmt.Errorf("create schedule: %w", err)
	}

	return created, nil
}
