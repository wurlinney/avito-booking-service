package register_test

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/user"
	mock_register "github.com/wurlinney/test-backend-wurlinney/internal/mocks/usecase/register"
	"github.com/wurlinney/test-backend-wurlinney/internal/usecase/register"
)

func TestExecute_Success(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)

	repo := mock_register.NewMockUserRepository(ctrl)
	repo.EXPECT().Create(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, u user.User) (user.User, error) {
			return u, nil
		},
	)

	uc := register.New(repo)

	u, err := uc.Execute(ctx, register.Input{
		Email:    "test@example.com",
		Password: "password123",
		Role:     user.RoleUser,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if u.Email != "test@example.com" {
		t.Errorf("expected email test@example.com, got %v", u.Email)
	}
	if u.Password == "password123" {
		t.Error("password should be hashed, not plaintext")
	}
	if u.Role != user.RoleUser {
		t.Errorf("expected role user, got %v", u.Role)
	}
}

func TestExecute_EmailTaken(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)

	repo := mock_register.NewMockUserRepository(ctrl)
	repo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(user.User{}, domain.ErrEmailTaken)

	uc := register.New(repo)

	_, err := uc.Execute(ctx, register.Input{
		Email:    "taken@example.com",
		Password: "password123",
		Role:     user.RoleUser,
	})
	if !errors.Is(err, domain.ErrEmailTaken) {
		t.Fatalf("expected ErrEmailTaken, got %v", err)
	}
}

func TestExecute_InvalidRole(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)

	repo := mock_register.NewMockUserRepository(ctrl)

	uc := register.New(repo)

	_, err := uc.Execute(ctx, register.Input{
		Email:    "test@example.com",
		Password: "password123",
		Role:     user.Role("superadmin"),
	})
	if !errors.Is(err, domain.ErrInvalidRequest) {
		t.Fatalf("expected ErrInvalidRequest, got %v", err)
	}
}

func TestExecute_EmptyEmail(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)

	repo := mock_register.NewMockUserRepository(ctrl)

	uc := register.New(repo)

	_, err := uc.Execute(ctx, register.Input{
		Email:    "",
		Password: "password123",
		Role:     user.RoleUser,
	})
	if !errors.Is(err, domain.ErrInvalidRequest) {
		t.Fatalf("expected ErrInvalidRequest, got %v", err)
	}
}

func TestExecute_EmptyPassword(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)

	repo := mock_register.NewMockUserRepository(ctrl)

	uc := register.New(repo)

	_, err := uc.Execute(ctx, register.Input{
		Email:    "test@example.com",
		Password: "",
		Role:     user.RoleUser,
	})
	if !errors.Is(err, domain.ErrInvalidRequest) {
		t.Fatalf("expected ErrInvalidRequest, got %v", err)
	}
}
