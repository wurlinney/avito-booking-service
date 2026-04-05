package dummy_login_test

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/user"
	mock_dummy_login "github.com/wurlinney/test-backend-wurlinney/internal/mocks/usecase/dummy_login"
	"github.com/wurlinney/test-backend-wurlinney/internal/usecase/dummy_login"
)

func TestExecute_Admin(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)

	repo := mock_dummy_login.NewMockUserRepository(ctrl)
	repo.EXPECT().Upsert(gomock.Any(), gomock.Any()).Return(user.User{}, nil).DoAndReturn(
		func(_ context.Context, u user.User) (user.User, error) {
			return u, nil
		},
	)

	uc := dummy_login.New(repo, "test-secret")

	pair, err := uc.Execute(ctx, user.RoleAdmin)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pair.AccessToken == "" {
		t.Error("expected non-empty access token")
	}
}

func TestExecute_User(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)

	repo := mock_dummy_login.NewMockUserRepository(ctrl)
	repo.EXPECT().Upsert(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, u user.User) (user.User, error) {
			return u, nil
		},
	)

	uc := dummy_login.New(repo, "test-secret")

	pair, err := uc.Execute(ctx, user.RoleUser)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pair.AccessToken == "" {
		t.Error("expected non-empty access token")
	}
}

func TestExecute_InvalidRole(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)

	repo := mock_dummy_login.NewMockUserRepository(ctrl)

	uc := dummy_login.New(repo, "test-secret")

	_, err := uc.Execute(ctx, user.Role("invalid"))
	if !errors.Is(err, domain.ErrInvalidRequest) {
		t.Fatalf("expected ErrInvalidRequest, got %v", err)
	}
}

func TestExecute_FixedUUIDs(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)

	var savedUsers []user.User
	repo := mock_dummy_login.NewMockUserRepository(ctrl)
	repo.EXPECT().Upsert(gomock.Any(), gomock.Any()).Times(2).DoAndReturn(
		func(_ context.Context, u user.User) (user.User, error) {
			savedUsers = append(savedUsers, u)
			return u, nil
		},
	)

	uc := dummy_login.New(repo, "test-secret")

	_, _ = uc.Execute(ctx, user.RoleAdmin)
	_, _ = uc.Execute(ctx, user.RoleAdmin)

	if len(savedUsers) != 2 {
		t.Fatalf("expected 2 upserts, got %d", len(savedUsers))
	}
	if savedUsers[0].ID != savedUsers[1].ID {
		t.Error("expected same UUID for same role")
	}
}
