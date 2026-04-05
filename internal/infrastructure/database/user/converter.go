package user

import domainUser "github.com/wurlinney/test-backend-wurlinney/internal/domain/user"

func toDomain(m userModel) domainUser.User {
	return domainUser.User{
		ID:        m.ID,
		Email:     m.Email,
		Password:  m.Password,
		Role:      domainUser.Role(m.Role),
		CreatedAt: m.CreatedAt,
	}
}
