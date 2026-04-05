package login

import (
	"context"
	"fmt"

	"golang.org/x/crypto/bcrypt"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain"
	"github.com/wurlinney/test-backend-wurlinney/internal/usecase/auth"
)

type UseCase struct {
	userRepo  UserRepository
	jwtSecret string
}

func New(userRepo UserRepository, jwtSecret string) *UseCase {
	return &UseCase{userRepo: userRepo, jwtSecret: jwtSecret}
}

// Execute проверяет email + пароль и возвращает пару JWT-токенов.
func (uc *UseCase) Execute(ctx context.Context, email, password string) (auth.TokenPair, error) {
	u, err := uc.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return auth.TokenPair{}, fmt.Errorf("login: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)); err != nil {
		return auth.TokenPair{}, fmt.Errorf("login: %w", domain.ErrUnauthorized)
	}

	pair, err := auth.GenerateTokenPair(u.ID, u.Role, uc.jwtSecret)
	if err != nil {
		return auth.TokenPair{}, fmt.Errorf("login: %w", err)
	}

	return pair, nil
}
