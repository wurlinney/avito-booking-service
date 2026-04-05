package create_room

import "github.com/wurlinney/test-backend-wurlinney/internal/api/dto"

type response struct {
	Room dto.RoomDTO `json:"room"`
}
