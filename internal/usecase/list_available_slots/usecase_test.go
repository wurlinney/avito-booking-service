package list_available_slots_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/room"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/schedule"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/slot"
	mocklas "github.com/wurlinney/test-backend-wurlinney/internal/mocks/usecase/list_available_slots"
	"github.com/wurlinney/test-backend-wurlinney/internal/usecase/list_available_slots"
)

func TestExecute_Success_FirstCall(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)
	roomID := uuid.New()
	date := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)

	roomRepo := mocklas.NewMockRoomRepository(ctrl)

	scheduleRepo := mocklas.NewMockScheduleRepository(ctrl)
	scheduleRepo.EXPECT().GetByRoomID(gomock.Any(), gomock.Any()).Return(schedule.Schedule{
		DaysOfWeek: []schedule.Weekday{schedule.Monday},
		StartTime:  "09:00",
		EndTime:    "10:00",
	}, nil)

	var upsertedSlots []slot.Slot
	slotRepo := mocklas.NewMockSlotRepository(ctrl)
	first := slotRepo.EXPECT().ListAvailable(gomock.Any(), gomock.Any(), gomock.Any()).Return([]slot.Slot{}, nil)
	slotRepo.EXPECT().BulkUpsert(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, slots []slot.Slot) error {
			upsertedSlots = slots
			return nil
		},
	).After(first)
	slotRepo.EXPECT().ListAvailable(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, _ uuid.UUID, _ time.Time) ([]slot.Slot, error) {
			return upsertedSlots, nil
		},
	).After(first)

	uc := list_available_slots.New(roomRepo, scheduleRepo, slotRepo)

	result, err := uc.Execute(ctx, roomID, date)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 2 {
		t.Fatalf("expected 2 slots, got %d", len(result))
	}
	if result[0].Start.Hour() != 9 || result[0].Start.Minute() != 0 {
		t.Errorf("first slot should start at 09:00, got %v", result[0].Start)
	}
	if result[1].Start.Hour() != 9 || result[1].Start.Minute() != 30 {
		t.Errorf("second slot should start at 09:30, got %v", result[1].Start)
	}
}

func TestExecute_SlotsAlreadyExist_SkipUpsert(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)
	roomID := uuid.New()
	date := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)

	roomRepo := mocklas.NewMockRoomRepository(ctrl)

	scheduleRepo := mocklas.NewMockScheduleRepository(ctrl)
	scheduleRepo.EXPECT().GetByRoomID(gomock.Any(), gomock.Any()).Return(schedule.Schedule{
		DaysOfWeek: []schedule.Weekday{schedule.Monday},
		StartTime:  "09:00",
		EndTime:    "10:00",
	}, nil)

	slotRepo := mocklas.NewMockSlotRepository(ctrl)
	slotRepo.EXPECT().ListAvailable(gomock.Any(), gomock.Any(), gomock.Any()).Return([]slot.Slot{
		{ID: uuid.New(), RoomID: roomID, Start: date.Add(9 * time.Hour), End: date.Add(9*time.Hour + 30*time.Minute)},
	}, nil)

	uc := list_available_slots.New(roomRepo, scheduleRepo, slotRepo)

	result, err := uc.Execute(ctx, roomID, date)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("expected 1 slot, got %d", len(result))
	}
}

func TestExecute_RoomNotFound(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)

	scheduleRepo := mocklas.NewMockScheduleRepository(ctrl)
	scheduleRepo.EXPECT().GetByRoomID(gomock.Any(), gomock.Any()).Return(schedule.Schedule{}, domain.ErrNotFound)

	roomRepo := mocklas.NewMockRoomRepository(ctrl)
	roomRepo.EXPECT().GetByID(gomock.Any(), gomock.Any()).Return(room.Room{}, domain.ErrNotFound)

	uc := list_available_slots.New(roomRepo, scheduleRepo, nil)

	_, err := uc.Execute(ctx, uuid.New(), time.Now().UTC())
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestExecute_NoSchedule_EmptyList(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)
	roomID := uuid.New()

	roomRepo := mocklas.NewMockRoomRepository(ctrl)
	roomRepo.EXPECT().GetByID(gomock.Any(), gomock.Any()).Return(room.Room{ID: roomID}, nil)

	scheduleRepo := mocklas.NewMockScheduleRepository(ctrl)
	scheduleRepo.EXPECT().GetByRoomID(gomock.Any(), gomock.Any()).Return(schedule.Schedule{}, domain.ErrNotFound)

	uc := list_available_slots.New(roomRepo, scheduleRepo, nil)

	result, err := uc.Execute(ctx, roomID, time.Now().UTC())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 0 {
		t.Errorf("expected empty list, got %d slots", len(result))
	}
}

func TestExecute_WrongDayOfWeek_EmptyList(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)
	roomID := uuid.New()
	date := time.Date(2026, 4, 7, 0, 0, 0, 0, time.UTC)

	roomRepo := mocklas.NewMockRoomRepository(ctrl)

	scheduleRepo := mocklas.NewMockScheduleRepository(ctrl)
	scheduleRepo.EXPECT().GetByRoomID(gomock.Any(), gomock.Any()).Return(schedule.Schedule{
		DaysOfWeek: []schedule.Weekday{schedule.Monday},
		StartTime:  "09:00",
		EndTime:    "18:00",
	}, nil)

	uc := list_available_slots.New(roomRepo, scheduleRepo, nil)

	result, err := uc.Execute(ctx, roomID, date)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 0 {
		t.Errorf("expected empty list for wrong day, got %d", len(result))
	}
}

func TestExecute_DeterministicSlotIDs(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)
	roomID := uuid.New()
	date := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)

	roomRepo := mocklas.NewMockRoomRepository(ctrl)

	scheduleRepo := mocklas.NewMockScheduleRepository(ctrl)
	scheduleRepo.EXPECT().GetByRoomID(gomock.Any(), gomock.Any()).Return(schedule.Schedule{
		DaysOfWeek: []schedule.Weekday{schedule.Monday},
		StartTime:  "09:00",
		EndTime:    "09:30",
	}, nil).Times(1)

	var firstIDs, secondIDs []uuid.UUID
	call := 0
	slotRepo := mocklas.NewMockSlotRepository(ctrl)
	slotRepo.EXPECT().ListAvailable(gomock.Any(), gomock.Any(), gomock.Any()).Return([]slot.Slot{}, nil).Times(4)
	slotRepo.EXPECT().BulkUpsert(gomock.Any(), gomock.Any()).Do(
		func(_ context.Context, slots []slot.Slot) {
			for _, s := range slots {
				if call == 0 {
					firstIDs = append(firstIDs, s.ID)
				} else {
					secondIDs = append(secondIDs, s.ID)
				}
			}
			call++
		},
	).Return(nil).Times(2)

	uc := list_available_slots.New(roomRepo, scheduleRepo, slotRepo)

	_, _ = uc.Execute(ctx, roomID, date)
	_, _ = uc.Execute(ctx, roomID, date)

	if len(firstIDs) != len(secondIDs) {
		t.Fatalf("different number of slots: %d vs %d", len(firstIDs), len(secondIDs))
	}
	for i := range firstIDs {
		if firstIDs[i] != secondIDs[i] {
			t.Errorf("slot %d: ID changed between calls: %v vs %v", i, firstIDs[i], secondIDs[i])
		}
	}
}
