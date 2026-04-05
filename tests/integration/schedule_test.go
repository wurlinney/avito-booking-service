package integration

import (
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/room"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/schedule"
	roomRepo "github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/database/room"
	scheduleRepo "github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/database/schedule"
	createScheduleUC "github.com/wurlinney/test-backend-wurlinney/internal/usecase/create_schedule"
)

func TestScheduleRepository_CreateAndGetByRoomID(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}
	ctx := t.Context()
	env, err := setupTestDB(ctx)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	defer env.teardown(ctx)

	log := slog.Default()
	rooms := roomRepo.New(env.DB, env.CtxGetter, log)
	schedules := scheduleRepo.New(env.DB, env.CtxGetter, log)

	testRoom, err := rooms.Create(ctx, room.Room{
		ID: uuid.New(), Name: "Schedule Room", CreatedAt: time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("create room: %v", err)
	}

	s := schedule.Schedule{
		ID:         uuid.New(),
		RoomID:     testRoom.ID,
		DaysOfWeek: []schedule.Weekday{schedule.Monday, schedule.Wednesday, schedule.Friday},
		StartTime:  "10:00",
		EndTime:    "16:00",
	}
	created, err := schedules.Create(ctx, s)
	if err != nil {
		t.Fatalf("create schedule: %v", err)
	}
	if created.RoomID != testRoom.ID {
		t.Errorf("room_id: got %v, want %v", created.RoomID, testRoom.ID)
	}
	if len(created.DaysOfWeek) != 3 {
		t.Errorf("days_of_week: got %d, want 3", len(created.DaysOfWeek))
	}

	got, err := schedules.GetByRoomID(ctx, testRoom.ID)
	if err != nil {
		t.Fatalf("get by room id: %v", err)
	}
	if got.StartTime != "10:00" {
		t.Errorf("start_time: got %q, want %q", got.StartTime, "10:00")
	}
	if got.EndTime != "16:00" {
		t.Errorf("end_time: got %q, want %q", got.EndTime, "16:00")
	}
}

func TestScheduleRepository_GetByRoomID_NotFound(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}
	ctx := t.Context()
	env, err := setupTestDB(ctx)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	defer env.teardown(ctx)

	schedules := scheduleRepo.New(env.DB, env.CtxGetter, slog.Default())

	_, err = schedules.GetByRoomID(ctx, uuid.New())
	if err == nil {
		t.Fatal("expected error for non-existent schedule")
	}
}

func TestSchedule_CannotCreateTwice(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}
	ctx := t.Context()
	env, err := setupTestDB(ctx)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	defer env.teardown(ctx)

	log := slog.Default()
	rooms := roomRepo.New(env.DB, env.CtxGetter, log)
	schedules := scheduleRepo.New(env.DB, env.CtxGetter, log)

	testRoom, err := rooms.Create(ctx, room.Room{
		ID: uuid.New(), Name: "Dup Schedule Room", CreatedAt: time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("create room: %v", err)
	}

	uc := createScheduleUC.New(env.TxManager, rooms, schedules)

	_, err = uc.Execute(ctx, createScheduleUC.Input{
		RoomID:     testRoom.ID,
		DaysOfWeek: []schedule.Weekday{schedule.Monday},
		StartTime:  "09:00",
		EndTime:    "18:00",
	})
	if err != nil {
		t.Fatalf("first create: %v", err)
	}

	_, err = uc.Execute(ctx, createScheduleUC.Input{
		RoomID:     testRoom.ID,
		DaysOfWeek: []schedule.Weekday{schedule.Tuesday},
		StartTime:  "10:00",
		EndTime:    "17:00",
	})
	if err == nil {
		t.Fatal("expected error when creating second schedule for same room")
	}

	_ = domain.ErrScheduleExists
}
