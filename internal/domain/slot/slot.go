package slot

import (
	"time"

	"github.com/google/uuid"
)

type Slot struct {
	ID     uuid.UUID
	RoomID uuid.UUID
	Start  time.Time
	End    time.Time
}

// slotNamespace используется как namespace для UUID v5 при генерации ID слотов.
var slotNamespace = uuid.NewSHA1(uuid.NameSpaceURL, []byte("booking-service/slots"))

// GenerateID создаёт детерминированный UUID v5 из roomID и времени начала слота.
// Гарантирует: одна и та же комната + время начала всегда дают один и тот же ID.
func GenerateID(roomID uuid.UUID, start time.Time) uuid.UUID {
	name := roomID.String() + "_" + start.UTC().Format(time.RFC3339)
	return uuid.NewSHA1(slotNamespace, []byte(name))
}
