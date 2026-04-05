package list_rooms

import "github.com/wurlinney/test-backend-wurlinney/internal/api/dto"

type response struct {
	Rooms []dto.RoomDTO `json:"rooms"`
}
