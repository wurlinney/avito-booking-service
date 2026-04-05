package create_schedule_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/room"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/schedule"
	mock_create_schedule "github.com/wurlinney/test-backend-wurlinney/internal/mocks/usecase/create_schedule"
	"github.com/wurlinney/test-backend-wurlinney/internal/usecase/create_schedule"
)

func TestExecute_Success(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)
	roomID := uuid.New()

	txMgr := mock_create_schedule.NewMockTxManager(ctrl)
	txMgr.EXPECT().Do(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		},
	)

	roomRepo := mock_create_schedule.NewMockRoomRepository(ctrl)
	roomRepo.EXPECT().GetByID(gomock.Any(), gomock.Any()).Return(room.Room{ID: roomID}, nil)

	scheduleRepo := mock_create_schedule.NewMockScheduleRepository(ctrl)
	scheduleRepo.EXPECT().Create(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, s schedule.Schedule) (schedule.Schedule, error) {
			return s, nil
		},
	)

	uc := create_schedule.New(txMgr, roomRepo, scheduleRepo)

	result, err := uc.Execute(ctx, create_schedule.Input{
		RoomID:     roomID,
		DaysOfWeek: []schedule.Weekday{schedule.Monday, schedule.Friday},
		StartTime:  "09:00",
		EndTime:    "18:00",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.RoomID != roomID {
		t.Errorf("expected roomID %v, got %v", roomID, result.RoomID)
	}
}

func TestExecute_RoomNotFound(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)

	txMgr := mock_create_schedule.NewMockTxManager(ctrl)
	txMgr.EXPECT().Do(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		},
	)

	roomRepo := mock_create_schedule.NewMockRoomRepository(ctrl)
	roomRepo.EXPECT().GetByID(gomock.Any(), gomock.Any()).Return(room.Room{}, domain.ErrNotFound)

	scheduleRepo := mock_create_schedule.NewMockScheduleRepository(ctrl)

	uc := create_schedule.New(txMgr, roomRepo, scheduleRepo)

	_, err := uc.Execute(ctx, create_schedule.Input{
		RoomID:     uuid.New(),
		DaysOfWeek: []schedule.Weekday{schedule.Monday},
		StartTime:  "09:00",
		EndTime:    "18:00",
	})
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestExecute_ScheduleAlreadyExists(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)

	txMgr := mock_create_schedule.NewMockTxManager(ctrl)
	txMgr.EXPECT().Do(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		},
	)

	roomRepo := mock_create_schedule.NewMockRoomRepository(ctrl)
	roomRepo.EXPECT().GetByID(gomock.Any(), gomock.Any()).Return(room.Room{ID: uuid.New()}, nil)

	scheduleRepo := mock_create_schedule.NewMockScheduleRepository(ctrl)
	scheduleRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(schedule.Schedule{}, domain.ErrScheduleExists)

	uc := create_schedule.New(txMgr, roomRepo, scheduleRepo)

	_, err := uc.Execute(ctx, create_schedule.Input{
		RoomID:     uuid.New(),
		DaysOfWeek: []schedule.Weekday{schedule.Monday},
		StartTime:  "09:00",
		EndTime:    "18:00",
	})
	if !errors.Is(err, domain.ErrScheduleExists) {
		t.Fatalf("expected ErrScheduleExists, got %v", err)
	}
}

func TestExecute_InvalidDaysOfWeek(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)

	txMgr := mock_create_schedule.NewMockTxManager(ctrl)
	roomRepo := mock_create_schedule.NewMockRoomRepository(ctrl)
	scheduleRepo := mock_create_schedule.NewMockScheduleRepository(ctrl)

	uc := create_schedule.New(txMgr, roomRepo, scheduleRepo)

	_, err := uc.Execute(ctx, create_schedule.Input{
		RoomID:     uuid.New(),
		DaysOfWeek: []schedule.Weekday{schedule.Weekday(8)},
		StartTime:  "09:00",
		EndTime:    "18:00",
	})
	if !errors.Is(err, domain.ErrInvalidRequest) {
		t.Fatalf("expected ErrInvalidRequest, got %v", err)
	}
}

func TestExecute_EmptyDays(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)

	txMgr := mock_create_schedule.NewMockTxManager(ctrl)
	roomRepo := mock_create_schedule.NewMockRoomRepository(ctrl)
	scheduleRepo := mock_create_schedule.NewMockScheduleRepository(ctrl)

	uc := create_schedule.New(txMgr, roomRepo, scheduleRepo)

	_, err := uc.Execute(ctx, create_schedule.Input{
		RoomID:     uuid.New(),
		DaysOfWeek: []schedule.Weekday{},
		StartTime:  "09:00",
		EndTime:    "18:00",
	})
	if !errors.Is(err, domain.ErrInvalidRequest) {
		t.Fatalf("expected ErrInvalidRequest, got %v", err)
	}
}

func TestExecute_StartAfterEnd(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)

	txMgr := mock_create_schedule.NewMockTxManager(ctrl)
	roomRepo := mock_create_schedule.NewMockRoomRepository(ctrl)
	scheduleRepo := mock_create_schedule.NewMockScheduleRepository(ctrl)

	uc := create_schedule.New(txMgr, roomRepo, scheduleRepo)

	_, err := uc.Execute(ctx, create_schedule.Input{
		RoomID:     uuid.New(),
		DaysOfWeek: []schedule.Weekday{schedule.Monday},
		StartTime:  "18:00",
		EndTime:    "09:00",
	})
	if !errors.Is(err, domain.ErrInvalidRequest) {
		t.Fatalf("expected ErrInvalidRequest, got %v", err)
	}
}
