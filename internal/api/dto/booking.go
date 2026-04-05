package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/booking"
)

type BookingDTO struct {
	ID             uuid.UUID  `json:"id"`
	SlotID         uuid.UUID  `json:"slotId"`
	UserID         uuid.UUID  `json:"userId"`
	Status         string     `json:"status"`
	ConferenceLink *string    `json:"conferenceLink,omitempty"`
	CreatedAt      *time.Time `json:"createdAt,omitempty"`
}

// BookingToDTO конвертирует доменную бронь в DTO.
func BookingToDTO(b booking.Booking) BookingDTO {
	return BookingDTO{
		ID:             b.ID,
		SlotID:         b.SlotID,
		UserID:         b.UserID,
		Status:         string(b.Status),
		ConferenceLink: b.ConferenceLink,
		CreatedAt:      &b.CreatedAt,
	}
}

// BookingsToDTO конвертирует список доменных броней в DTO.
func BookingsToDTO(bookings []booking.Booking) []BookingDTO {
	if len(bookings) == 0 {
		return []BookingDTO{}
	}
	dtos := make([]BookingDTO, len(bookings))
	for i, b := range bookings {
		dtos[i] = BookingToDTO(b)
	}
	return dtos
}
