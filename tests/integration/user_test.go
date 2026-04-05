package integration

import (
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/user"
	userRepo "github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/database/user"
	registerUC "github.com/wurlinney/test-backend-wurlinney/internal/usecase/register"
)

func TestUserRepository_UpsertAndGetByID(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}
	ctx := t.Context()
	env, err := setupTestDB(ctx)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	defer env.teardown(ctx)

	repo := userRepo.New(env.DB, env.CtxGetter, slog.Default())

	u := user.User{
		ID:        uuid.New(),
		Email:     "upsert@example.com",
		Role:      user.RoleAdmin,
		CreatedAt: time.Now().UTC(),
	}

	created, err := repo.Upsert(ctx, u)
	if err != nil {
		t.Fatalf("upsert: %v", err)
	}
	if created.Email != u.Email {
		t.Errorf("email: got %q, want %q", created.Email, u.Email)
	}

	got, err := repo.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("get by id: %v", err)
	}
	if got.Role != user.RoleAdmin {
		t.Errorf("role: got %q, want %q", got.Role, user.RoleAdmin)
	}
}

func TestUserRepository_GetByEmail(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}
	ctx := t.Context()
	env, err := setupTestDB(ctx)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	defer env.teardown(ctx)

	repo := userRepo.New(env.DB, env.CtxGetter, slog.Default())

	u := user.User{
		ID:        uuid.New(),
		Email:     "findme@example.com",
		Password:  "hashed",
		Role:      user.RoleUser,
		CreatedAt: time.Now().UTC(),
	}
	_, err = repo.Create(ctx, u)
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	got, err := repo.GetByEmail(ctx, "findme@example.com")
	if err != nil {
		t.Fatalf("get by email: %v", err)
	}
	if got.ID != u.ID {
		t.Errorf("id mismatch: got %v, want %v", got.ID, u.ID)
	}
}

func TestUserRepository_GetByEmail_NotFound(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}
	ctx := t.Context()
	env, err := setupTestDB(ctx)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	defer env.teardown(ctx)

	repo := userRepo.New(env.DB, env.CtxGetter, slog.Default())

	_, err = repo.GetByEmail(ctx, "nonexistent@example.com")
	if err == nil {
		t.Fatal("expected error for non-existent email")
	}
}

func TestRegister_DuplicateEmail(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}
	ctx := t.Context()
	env, err := setupTestDB(ctx)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	defer env.teardown(ctx)

	repo := userRepo.New(env.DB, env.CtxGetter, slog.Default())
	uc := registerUC.New(repo)

	input := registerUC.Input{
		Email:    "dup@example.com",
		Password: "password123",
		Role:     user.RoleUser,
	}

	_, err = uc.Execute(ctx, input)
	if err != nil {
		t.Fatalf("first register: %v", err)
	}

	_, err = uc.Execute(ctx, input)
	if err == nil {
		t.Fatal("expected error for duplicate email")
	}
	if !errors.Is(err, domain.ErrEmailTaken) {
		t.Errorf("expected ErrEmailTaken, got %v", err)
	}
}
