package integration

import (
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/room"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/slot"
	roomRepo "github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/database/room"
	slotRepo "github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/database/slot"
)

func TestSlotRepository_BulkUpsertAndListAvailable(t *testing.T) {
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
	slots := slotRepo.New(env.DB, env.CtxGetter, log)

	testRoom, err := rooms.Create(ctx, room.Room{
		ID: uuid.New(), Name: "Slot Room", CreatedAt: time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("create room: %v", err)
	}

	date := time.Date(2030, 1, 7, 0, 0, 0, 0, time.UTC) // понедельник
	generated := []slot.Slot{
		{ID: slot.GenerateID(testRoom.ID, date.Add(9*time.Hour)), RoomID: testRoom.ID, Start: date.Add(9 * time.Hour), End: date.Add(9*time.Hour + 30*time.Minute)},
		{ID: slot.GenerateID(testRoom.ID, date.Add(9*time.Hour+30*time.Minute)), RoomID: testRoom.ID, Start: date.Add(9*time.Hour + 30*time.Minute), End: date.Add(10 * time.Hour)},
		{ID: slot.GenerateID(testRoom.ID, date.Add(10*time.Hour)), RoomID: testRoom.ID, Start: date.Add(10 * time.Hour), End: date.Add(10*time.Hour + 30*time.Minute)},
	}

	err = slots.BulkUpsert(ctx, generated)
	if err != nil {
		t.Fatalf("bulk upsert: %v", err)
	}

	err = slots.BulkUpsert(ctx, generated)
	if err != nil {
		t.Fatalf("idempotent bulk upsert: %v", err)
	}

	available, err := slots.ListAvailable(ctx, testRoom.ID, date)
	if err != nil {
		t.Fatalf("list available: %v", err)
	}
	if len(available) != 3 {
		t.Fatalf("expected 3 available slots, got %d", len(available))
	}

	if !available[0].Start.Before(available[1].Start) {
		t.Error("slots should be ordered by start time")
	}
}

func TestSlotRepository_GetByID(t *testing.T) {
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
	slotsRepo := slotRepo.New(env.DB, env.CtxGetter, log)

	testRoom, err := rooms.Create(ctx, room.Room{
		ID: uuid.New(), Name: "GetByID Room", CreatedAt: time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("create room: %v", err)
	}

	date := time.Date(2030, 1, 7, 9, 0, 0, 0, time.UTC)
	s := slot.Slot{
		ID: slot.GenerateID(testRoom.ID, date), RoomID: testRoom.ID,
		Start: date, End: date.Add(30 * time.Minute),
	}
	err = slotsRepo.BulkUpsert(ctx, []slot.Slot{s})
	if err != nil {
		t.Fatalf("bulk upsert: %v", err)
	}

	got, err := slotsRepo.GetByID(ctx, s.ID)
	if err != nil {
		t.Fatalf("get by id: %v", err)
	}
	if got.ID != s.ID {
		t.Errorf("id mismatch: got %v, want %v", got.ID, s.ID)
	}
	if got.RoomID != testRoom.ID {
		t.Errorf("room_id mismatch: got %v, want %v", got.RoomID, testRoom.ID)
	}
}

func TestSlotRepository_GetByID_NotFound(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}
	ctx := t.Context()
	env, err := setupTestDB(ctx)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	defer env.teardown(ctx)

	slotsRepo := slotRepo.New(env.DB, env.CtxGetter, slog.Default())

	_, err = slotsRepo.GetByID(ctx, uuid.New())
	if err == nil {
		t.Fatal("expected error for non-existent slot")
	}
}

func TestSlotRepository_BulkUpsert_EmptySlice(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}
	ctx := t.Context()
	env, err := setupTestDB(ctx)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	defer env.teardown(ctx)

	slotsRepo := slotRepo.New(env.DB, env.CtxGetter, slog.Default())

	err = slotsRepo.BulkUpsert(ctx, []slot.Slot{})
	if err != nil {
		t.Fatalf("empty bulk upsert should not error: %v", err)
	}
}
