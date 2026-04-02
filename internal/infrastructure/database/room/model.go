package room

import (
	"time"

	"github.com/google/uuid"
)

// roomModel — представление переговорки в БД.
type roomModel struct {
	ID          uuid.UUID `db:"id"`
	Name        string    `db:"name"`
	Description *string   `db:"description"`
	Capacity    *int      `db:"capacity"`
	CreatedAt   time.Time `db:"created_at"`
}
