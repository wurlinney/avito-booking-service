package list_available_slots

import "github.com/wurlinney/test-backend-wurlinney/internal/api/dto"

type response struct {
	Slots []dto.SlotDTO `json:"slots"`
}
