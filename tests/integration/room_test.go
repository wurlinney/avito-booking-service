package integration

import (
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/room"
	roomRepo "github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/database/room"
)

func TestRoomRepository_CreateAndGetByID(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}
	ctx := t.Context()
	env, err := setupTestDB(ctx)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	defer env.teardown(ctx)

	repo := roomRepo.New(env.DB, env.CtxGetter, slog.Default())

	desc := "Test description"
	cap := 10
	r := room.Room{
		ID:          uuid.New(),
		Name:        "Room A",
		Description: &desc,
		Capacity:    &cap,
		CreatedAt:   time.Now().UTC(),
	}

	created, err := repo.Create(ctx, r)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.Name != r.Name {
		t.Errorf("name: got %q, want %q", created.Name, r.Name)
	}
	if *created.Capacity != cap {
		t.Errorf("capacity: got %d, want %d", *created.Capacity, cap)
	}

	got, err := repo.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("get by id: %v", err)
	}
	if got.ID != created.ID {
		t.Errorf("id mismatch: got %v, want %v", got.ID, created.ID)
	}
}

func TestRoomRepository_GetByID_NotFound(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}
	ctx := t.Context()
	env, err := setupTestDB(ctx)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	defer env.teardown(ctx)

	repo := roomRepo.New(env.DB, env.CtxGetter, slog.Default())

	_, err = repo.GetByID(ctx, uuid.New())
	if err == nil {
		t.Fatal("expected error for non-existent room")
	}
}

func TestRoomRepository_List(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}
	ctx := t.Context()
	env, err := setupTestDB(ctx)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	defer env.teardown(ctx)

	repo := roomRepo.New(env.DB, env.CtxGetter, slog.Default())

	for i := range 3 {
		_, err := repo.Create(ctx, room.Room{
			ID:        uuid.New(),
			Name:      "Room " + string(rune('A'+i)),
			CreatedAt: time.Now().UTC(),
		})
		if err != nil {
			t.Fatalf("create room %d: %v", i, err)
		}
	}

	rooms, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(rooms) < 3 {
		t.Errorf("expected at least 3 rooms, got %d", len(rooms))
	}
}

func TestRoomRepository_CreateNilOptionals(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}
	ctx := t.Context()
	env, err := setupTestDB(ctx)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	defer env.teardown(ctx)

	repo := roomRepo.New(env.DB, env.CtxGetter, slog.Default())

	r := room.Room{
		ID:        uuid.New(),
		Name:      "Minimal Room",
		CreatedAt: time.Now().UTC(),
	}
	created, err := repo.Create(ctx, r)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.Description != nil {
		t.Errorf("description should be nil, got %v", created.Description)
	}
	if created.Capacity != nil {
		t.Errorf("capacity should be nil, got %v", created.Capacity)
	}

	_ = domain.ErrNotFound // используем пакет domain
}
