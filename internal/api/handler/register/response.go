package register

import "github.com/wurlinney/test-backend-wurlinney/internal/api/dto"

type response struct {
	User dto.UserDTO `json:"user"`
}
