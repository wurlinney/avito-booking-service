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
	cancelBookingUC "github.com/wurlinney/test-backend-wurlinney/internal/usecase/cancel_booking"
	createBookingUC "github.com/wurlinney/test-backend-wurlinney/internal/usecase/create_booking"
	listSlotsUC "github.com/wurlinney/test-backend-wurlinney/internal/usecase/list_available_slots"
)

// TestCancelBooking отмена брони + идемпотентность.
func TestCancelBooking(t *testing.T) {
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
		Email:     "cancel-test@example.com",
		Role:      user.RoleUser,
		CreatedAt: time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	testRoom, err := rooms.Create(ctx, room.Room{
		ID:        uuid.New(),
		Name:      "Cancel Test Room",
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
		t.Fatalf("list slots: %v", err)
	}
	if len(availableSlots) == 0 {
		t.Fatal("no available slots")
	}

	createBookingUseCase := createBookingUC.New(bookings, nil, log)
	createdBooking, err := createBookingUseCase.Execute(ctx, createBookingUC.Input{
		SlotID: availableSlots[0].ID,
		UserID: testUser.ID,
	})
	if err != nil {
		t.Fatalf("create booking: %v", err)
	}

	cancelUseCase := cancelBookingUC.New(env.TxManager, bookings)
	cancelled, err := cancelUseCase.Execute(ctx, createdBooking.ID, testUser.ID)
	if err != nil {
		t.Fatalf("cancel booking: %v", err)
	}
	if cancelled.Status != booking.StatusCancelled {
		t.Errorf("expected cancelled, got %v", cancelled.Status)
	}

	cancelledAgain, err := cancelUseCase.Execute(ctx, createdBooking.ID, testUser.ID)
	if err != nil {
		t.Fatalf("idempotent cancel should not error: %v", err)
	}
	if cancelledAgain.Status != booking.StatusCancelled {
		t.Errorf("expected cancelled on second call, got %v", cancelledAgain.Status)
	}

	availableAfterCancel, err := listSlotsUseCase.Execute(ctx, testRoom.ID, nextMonday)
	if err != nil {
		t.Fatalf("list slots after cancel: %v", err)
	}
	if len(availableAfterCancel) != len(availableSlots) {
		t.Errorf("expected %d slots after cancel, got %d", len(availableSlots), len(availableAfterCancel))
	}

	otherUser, err := users.Upsert(ctx, user.User{
		ID:        uuid.New(),
		Email:     "other@example.com",
		Role:      user.RoleUser,
		CreatedAt: time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("create other user: %v", err)
	}

	newBooking, err := createBookingUseCase.Execute(ctx, createBookingUC.Input{
		SlotID: availableSlots[1].ID,
		UserID: testUser.ID,
	})
	if err != nil {
		t.Fatalf("create second booking: %v", err)
	}

	_, err = cancelUseCase.Execute(ctx, newBooking.ID, otherUser.ID)
	if err == nil {
		t.Fatal("expected error when cancelling another user's booking")
	}
}
