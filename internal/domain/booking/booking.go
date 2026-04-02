package booking

import (
	"time"

	"github.com/google/uuid"
)

type Status string

const (
	StatusActive    Status = "active"
	StatusCancelled Status = "cancelled"
)

type Booking struct {
	ID             uuid.UUID
	SlotID         uuid.UUID
	UserID         uuid.UUID
	Status         Status
	ConferenceLink *string // nil, если ссылка не запрашивалась или внешний сервис недоступен
	CreatedAt      time.Time
}
