package dummy_login

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/user"
	"github.com/wurlinney/test-backend-wurlinney/internal/usecase/auth"
)

// Фиксированные UUID для dummyLogin - одинаковые для всех запросов с одной ролью.
var (
	adminUID = uuid.MustParse("00000000-0000-0000-0000-000000000001")
	userUID  = uuid.MustParse("00000000-0000-0000-0000-000000000002")
)

type UseCase struct {
	userRepo  UserRepository
	jwtSecret string
}

func New(userRepo UserRepository, jwtSecret string) *UseCase {
	return &UseCase{userRepo: userRepo, jwtSecret: jwtSecret}
}

// Execute создает (или находит) dummy-пользователя и возвращает пару JWT-токенов.
func (uc *UseCase) Execute(ctx context.Context, role user.Role) (auth.TokenPair, error) {
	if !role.IsValid() {
		return auth.TokenPair{}, fmt.Errorf("dummy login: invalid role %q: %w", role, domain.ErrInvalidRequest)
	}

	uid := userUID
	email := "user@dummy.local"
	if role == user.RoleAdmin {
		uid = adminUID
		email = "admin@dummy.local"
	}

	_, err := uc.userRepo.Upsert(ctx, user.User{
		ID:        uid,
		Email:     email,
		Role:      role,
		CreatedAt: time.Now().UTC(),
	})
	if err != nil {
		return auth.TokenPair{}, fmt.Errorf("dummy login: upsert user: %w", err)
	}

	pair, err := auth.GenerateTokenPair(uid, role, uc.jwtSecret)
	if err != nil {
		return auth.TokenPair{}, fmt.Errorf("dummy login: %w", err)
	}

	return pair, nil
}
