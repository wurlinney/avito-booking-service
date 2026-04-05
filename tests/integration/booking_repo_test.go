package integration

import (
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/booking"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/room"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/slot"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/user"
	bookingRepo "github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/database/booking"
	roomRepo "github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/database/room"
	slotRepo "github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/database/slot"
	userRepo "github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/database/user"
)

// bookingTestEnv создаёт комнату, пользователя и слоты для тестов бронирования.
type bookingTestEnv struct {
	*testEnv
	bookings *bookingRepo.Repository
	user     user.User
	slots    []slot.Slot
}

func setupBookingEnv(t *testing.T) *bookingTestEnv {
	t.Helper()
	ctx := t.Context()
	env, err := setupTestDB(ctx)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	log := slog.Default()
	users := userRepo.New(env.DB, env.CtxGetter, log)
	rooms := roomRepo.New(env.DB, env.CtxGetter, log)
	slotsRepo := slotRepo.New(env.DB, env.CtxGetter, log)
	bookingsRepo := bookingRepo.New(env.DB, env.CtxGetter, log)

	testUser, err := users.Upsert(ctx, user.User{
		ID: uuid.New(), Email: "booking-repo@example.com", Role: user.RoleUser, CreatedAt: time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	testRoom, err := rooms.Create(ctx, room.Room{
		ID: uuid.New(), Name: "Booking Repo Room", CreatedAt: time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("create room: %v", err)
	}

	date := time.Date(2030, 6, 3, 0, 0, 0, 0, time.UTC) // далёкое будущее
	testSlots := make([]slot.Slot, 5)
	for i := range 5 {
		start := date.Add(time.Duration(9+i) * time.Hour)
		testSlots[i] = slot.Slot{
			ID: slot.GenerateID(testRoom.ID, start), RoomID: testRoom.ID,
			Start: start, End: start.Add(30 * time.Minute),
		}
	}
	err = slotsRepo.BulkUpsert(ctx, testSlots)
	if err != nil {
		t.Fatalf("bulk upsert slots: %v", err)
	}

	return &bookingTestEnv{
		testEnv:  env,
		bookings: bookingsRepo,
		user:     testUser,
		slots:    testSlots,
	}
}

func TestBookingRepository_CreateAtomicAndGetByID(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}
	ctx := t.Context()
	bEnv := setupBookingEnv(t)
	defer bEnv.teardown(ctx)

	b := booking.Booking{
		ID:        uuid.New(),
		SlotID:    bEnv.slots[0].ID,
		UserID:    bEnv.user.ID,
		Status:    booking.StatusActive,
		CreatedAt: time.Now().UTC(),
	}
	created, err := bEnv.bookings.CreateAtomic(ctx, b)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.Status != booking.StatusActive {
		t.Errorf("status: got %q, want %q", created.Status, booking.StatusActive)
	}

	got, err := bEnv.bookings.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("get by id: %v", err)
	}
	if got.SlotID != b.SlotID {
		t.Errorf("slot_id mismatch")
	}
}

func TestBookingRepository_DoubleBooking(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}
	ctx := t.Context()
	bEnv := setupBookingEnv(t)
	defer bEnv.teardown(ctx)

	b := booking.Booking{
		ID: uuid.New(), SlotID: bEnv.slots[0].ID, UserID: bEnv.user.ID,
		Status: booking.StatusActive, CreatedAt: time.Now().UTC(),
	}
	_, err := bEnv.bookings.CreateAtomic(ctx, b)
	if err != nil {
		t.Fatalf("first booking: %v", err)
	}

	b2 := booking.Booking{
		ID: uuid.New(), SlotID: bEnv.slots[0].ID, UserID: bEnv.user.ID,
		Status: booking.StatusActive, CreatedAt: time.Now().UTC(),
	}
	_, err = bEnv.bookings.CreateAtomic(ctx, b2)
	if err == nil {
		t.Fatal("expected error for double booking")
	}
	if !errors.Is(err, domain.ErrSlotAlreadyBooked) {
		t.Errorf("expected ErrSlotAlreadyBooked, got %v", err)
	}
}

func TestBookingRepository_CancelAndRebook(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}
	ctx := t.Context()
	bEnv := setupBookingEnv(t)
	defer bEnv.teardown(ctx)

	b := booking.Booking{
		ID: uuid.New(), SlotID: bEnv.slots[1].ID, UserID: bEnv.user.ID,
		Status: booking.StatusActive, CreatedAt: time.Now().UTC(),
	}
	created, err := bEnv.bookings.CreateAtomic(ctx, b)
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	cancelled, err := bEnv.bookings.Cancel(ctx, created.ID)
	if err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if cancelled.Status != booking.StatusCancelled {
		t.Errorf("status: got %q, want %q", cancelled.Status, booking.StatusCancelled)
	}

	b3 := booking.Booking{
		ID: uuid.New(), SlotID: bEnv.slots[1].ID, UserID: bEnv.user.ID,
		Status: booking.StatusActive, CreatedAt: time.Now().UTC(),
	}
	rebooked, err := bEnv.bookings.CreateAtomic(ctx, b3)
	if err != nil {
		t.Fatalf("rebook after cancel: %v", err)
	}
	if rebooked.Status != booking.StatusActive {
		t.Errorf("rebooked status: got %q, want %q", rebooked.Status, booking.StatusActive)
	}
}

func TestBookingRepository_ListPaginated(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}
	ctx := t.Context()
	bEnv := setupBookingEnv(t)
	defer bEnv.teardown(ctx)

	for i := range 3 {
		b := booking.Booking{
			ID: uuid.New(), SlotID: bEnv.slots[i].ID, UserID: bEnv.user.ID,
			Status: booking.StatusActive, CreatedAt: time.Now().UTC(),
		}
		_, err := bEnv.bookings.CreateAtomic(ctx, b)
		if err != nil {
			t.Fatalf("create booking %d: %v", i, err)
		}
	}

	page1, total, err := bEnv.bookings.ListPaginated(ctx, 1, 2)
	if err != nil {
		t.Fatalf("list page 1: %v", err)
	}
	if total < 3 {
		t.Errorf("total: got %d, want >= 3", total)
	}
	if len(page1) != 2 {
		t.Errorf("page 1 size: got %d, want 2", len(page1))
	}

	page2, _, err := bEnv.bookings.ListPaginated(ctx, 2, 2)
	if err != nil {
		t.Fatalf("list page 2: %v", err)
	}
	if len(page2) < 1 {
		t.Errorf("page 2: expected at least 1 booking, got %d", len(page2))
	}
}

func TestBookingRepository_ListByUserFuture(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}
	ctx := t.Context()
	bEnv := setupBookingEnv(t)
	defer bEnv.teardown(ctx)

	b := booking.Booking{
		ID: uuid.New(), SlotID: bEnv.slots[0].ID, UserID: bEnv.user.ID,
		Status: booking.StatusActive, CreatedAt: time.Now().UTC(),
	}
	_, err := bEnv.bookings.CreateAtomic(ctx, b)
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	future, err := bEnv.bookings.ListByUserFuture(ctx, bEnv.user.ID)
	if err != nil {
		t.Fatalf("list by user future: %v", err)
	}
	if len(future) < 1 {
		t.Error("expected at least 1 future booking")
	}

	empty, err := bEnv.bookings.ListByUserFuture(ctx, uuid.New())
	if err != nil {
		t.Fatalf("list by unknown user: %v", err)
	}
	if len(empty) != 0 {
		t.Errorf("expected empty, got %d", len(empty))
	}
}

func TestBookingRepository_GetByID_NotFound(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}
	ctx := t.Context()
	bEnv := setupBookingEnv(t)
	defer bEnv.teardown(ctx)

	_, err := bEnv.bookings.GetByID(ctx, uuid.New())
	if err == nil {
		t.Fatal("expected error for non-existent booking")
	}
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}
