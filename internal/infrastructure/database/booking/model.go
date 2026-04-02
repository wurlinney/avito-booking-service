package booking

import (
	"time"

	"github.com/google/uuid"
)

type bookingModel struct {
	ID             uuid.UUID `db:"id"`
	SlotID         uuid.UUID `db:"slot_id"`
	UserID         uuid.UUID `db:"user_id"`
	Status         string    `db:"status"`
	ConferenceLink *string   `db:"conference_link"`
	CreatedAt      time.Time `db:"created_at"`
}
