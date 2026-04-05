package integration

import (
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/booking"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/room"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/schedule"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/user"
	bookingRepo "github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/database/booking"
	roomRepo "github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/database/room"
	scheduleRepo "github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/database/schedule"
	slotRepo "github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/database/slot"
	userRepo "github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/database/user"
	createBookingUC "github.com/wurlinney/test-backend-wurlinney/internal/usecase/create_booking"
	listSlotsUC "github.com/wurlinney/test-backend-wurlinney/internal/usecase/list_available_slots"
)

// TestBookingFlow создание переговорки -> расписание -> слоты -> бронь.
func TestBookingFlow(t *testing.T) {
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
	users := userRepo.New(env.DB, env.CtxGetter, log)
	rooms := roomRepo.New(env.DB, env.CtxGetter, log)
	schedules := scheduleRepo.New(env.DB, env.CtxGetter, log)
	slots := slotRepo.New(env.DB, env.CtxGetter, log)
	bookings := bookingRepo.New(env.DB, env.CtxGetter, log)

	testUser, err := users.Upsert(ctx, user.User{
		ID:        uuid.New(),
		Email:     "test-user@example.com",
		Role:      user.RoleUser,
		CreatedAt: time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	testRoom, err := rooms.Create(ctx, room.Room{
		ID:        uuid.New(),
		Name:      "Test Room",
		CreatedAt: time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("create room: %v", err)
	}

	_, err = schedules.Create(ctx, schedule.Schedule{
		ID:         uuid.New(),
		RoomID:     testRoom.ID,
		DaysOfWeek: []schedule.Weekday{schedule.Monday, schedule.Tuesday, schedule.Wednesday, schedule.Thursday, schedule.Friday},
		StartTime:  "09:00",
		EndTime:    "18:00",
	})
	if err != nil {
		t.Fatalf("create schedule: %v", err)
	}

	nextMonday := findNextWeekday(time.Monday)

	listSlotsUseCase := listSlotsUC.New(rooms, schedules, slots)
	availableSlots, err := listSlotsUseCase.Execute(ctx, testRoom.ID, nextMonday)
	if err != nil {
		t.Fatalf("list available slots: %v", err)
	}

	if len(availableSlots) != 18 {
		t.Fatalf("expected 18 available slots, got %d", len(availableSlots))
	}

	createBookingUseCase := createBookingUC.New(bookings, nil, log)
	createdBooking, err := createBookingUseCase.Execute(ctx, createBookingUC.Input{
		SlotID: availableSlots[0].ID,
		UserID: testUser.ID,
	})
	if err != nil {
		t.Fatalf("create booking: %v", err)
	}
	if createdBooking.Status != booking.StatusActive {
		t.Errorf("expected active status, got %v", createdBooking.Status)
	}
	if createdBooking.SlotID != availableSlots[0].ID {
		t.Errorf("expected slotID %v, got %v", availableSlots[0].ID, createdBooking.SlotID)
	}

	availableAfter, err := listSlotsUseCase.Execute(ctx, testRoom.ID, nextMonday)
	if err != nil {
		t.Fatalf("list slots after booking: %v", err)
	}
	if len(availableAfter) != 17 {
		t.Fatalf("expected 17 available slots after booking, got %d", len(availableAfter))
	}

	_, err = createBookingUseCase.Execute(ctx, createBookingUC.Input{
		SlotID: availableSlots[0].ID,
		UserID: testUser.ID,
	})
	if err == nil {
		t.Fatal("expected error when booking same slot twice")
	}
}

// findNextWeekday возвращает ближайшую дату с указанным днем недели.
func findNextWeekday(target time.Weekday) time.Time {
	now := time.Now().UTC()
	daysUntil := (int(target) - int(now.Weekday()) + 7) % 7
	if daysUntil == 0 {
		daysUntil = 7
	}
	next := now.AddDate(0, 0, daysUntil)
	return time.Date(next.Year(), next.Month(), next.Day(), 0, 0, 0, 0, time.UTC)
}
