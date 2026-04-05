package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/slot"
)

type SlotDTO struct {
	ID     uuid.UUID `json:"id"`
	RoomID uuid.UUID `json:"roomId"`
	Start  time.Time `json:"start"`
	End    time.Time `json:"end"`
}

func SlotToDTO(s slot.Slot) SlotDTO {
	return SlotDTO{
		ID:     s.ID,
		RoomID: s.RoomID,
		Start:  s.Start,
		End:    s.End,
	}
}

func SlotsToDTO(slots []slot.Slot) []SlotDTO {
	if len(slots) == 0 {
		return []SlotDTO{}
	}
	dtos := make([]SlotDTO, len(slots))
	for i, s := range slots {
		dtos[i] = SlotToDTO(s)
	}
	return dtos
}
