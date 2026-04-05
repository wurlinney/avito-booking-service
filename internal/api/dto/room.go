package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/room"
)

type RoomDTO struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	Description *string    `json:"description,omitempty"`
	Capacity    *int       `json:"capacity,omitempty"`
	CreatedAt   *time.Time `json:"createdAt,omitempty"`
}

// RoomToDTO конвертирует доменную переговорку в DTO.
func RoomToDTO(r room.Room) RoomDTO {
	return RoomDTO{
		ID:          r.ID,
		Name:        r.Name,
		Description: r.Description,
		Capacity:    r.Capacity,
		CreatedAt:   &r.CreatedAt,
	}
}

// RoomsToDTO конвертирует список доменных переговорок в DTO.
func RoomsToDTO(rooms []room.Room) []RoomDTO {
	if len(rooms) == 0 {
		return []RoomDTO{}
	}
	dtos := make([]RoomDTO, len(rooms))
	for i, r := range rooms {
		dtos[i] = RoomToDTO(r)
	}
	return dtos
}
