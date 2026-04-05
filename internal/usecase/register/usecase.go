package register

import (
	"context"
	"fmt"
	"net/mail"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/user"
)

type UseCase struct {
	userRepo UserRepository
}

func New(userRepo UserRepository) *UseCase {
	return &UseCase{userRepo: userRepo}
}

type Input struct {
	Email    string
	Password string
	Role     user.Role
}

// Execute регистрирует нового пользователя с bcrypt-хешем пароля.
func (uc *UseCase) Execute(ctx context.Context, in Input) (user.User, error) {
	if !in.Role.IsValid() {
		return user.User{}, fmt.Errorf("register: invalid role %q: %w", in.Role, domain.ErrInvalidRequest)
	}
	if in.Email == "" {
		return user.User{}, fmt.Errorf("register: email is required: %w", domain.ErrInvalidRequest)
	}
	if _, err := mail.ParseAddress(in.Email); err != nil {
		return user.User{}, fmt.Errorf("register: invalid email format: %w", domain.ErrInvalidRequest)
	}
	if err := user.ValidatePassword(in.Password); err != nil {
		return user.User{}, fmt.Errorf("register: %w", err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return user.User{}, fmt.Errorf("register: hash password: %w", err)
	}

	u := user.User{
		ID:        uuid.New(),
		Email:     in.Email,
		Password:  string(hash),
		Role:      in.Role,
		CreatedAt: time.Now().UTC(),
	}

	created, err := uc.userRepo.Create(ctx, u)
	if err != nil {
		return user.User{}, fmt.Errorf("register: %w", err)
	}

	return created, nil
}
