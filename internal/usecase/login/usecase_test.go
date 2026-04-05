package login_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
	"golang.org/x/crypto/bcrypt"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/user"
	mock_login "github.com/wurlinney/test-backend-wurlinney/internal/mocks/usecase/login"
	"github.com/wurlinney/test-backend-wurlinney/internal/usecase/login"
)

func TestExecute_Success(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)
	hash, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.MinCost)

	repo := mock_login.NewMockUserRepository(ctrl)
	repo.EXPECT().GetByEmail(gomock.Any(), gomock.Any()).Return(user.User{
		ID:       uuid.New(),
		Email:    "test@example.com",
		Password: string(hash),
		Role:     user.RoleUser,
	}, nil)

	uc := login.New(repo, "test-secret")

	pair, err := uc.Execute(ctx, "test@example.com", "password123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pair.AccessToken == "" {
		t.Error("expected non-empty access token")
	}
	if pair.RefreshToken == "" {
		t.Error("expected non-empty refresh token")
	}
}

func TestExecute_WrongPassword(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)
	hash, _ := bcrypt.GenerateFromPassword([]byte("correct"), bcrypt.MinCost)

	repo := mock_login.NewMockUserRepository(ctrl)
	repo.EXPECT().GetByEmail(gomock.Any(), gomock.Any()).Return(user.User{
		ID:       uuid.New(),
		Password: string(hash),
	}, nil)

	uc := login.New(repo, "test-secret")

	_, err := uc.Execute(ctx, "test@example.com", "wrong")
	if !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized, got %v", err)
	}
}

func TestExecute_UserNotFound(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)

	repo := mock_login.NewMockUserRepository(ctrl)
	repo.EXPECT().GetByEmail(gomock.Any(), gomock.Any()).Return(user.User{}, domain.ErrNotFound)

	uc := login.New(repo, "test-secret")

	_, err := uc.Execute(ctx, "unknown@example.com", "password")
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
