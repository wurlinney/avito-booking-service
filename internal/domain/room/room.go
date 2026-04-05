package room

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain"
)

const MaxCapacity = 10000

type Room struct {
	ID          uuid.UUID
	Name        string
	Description *string
	Capacity    *int
	CreatedAt   time.Time
}

// ValidateCapacity проверяет, что вместимость положительна и в разумных пределах.
func ValidateCapacity(capacity *int) error {
	if capacity == nil {
		return nil
	}
	if *capacity < 1 || *capacity > MaxCapacity {
		return fmt.Errorf("capacity must be between 1 and %d: %w", MaxCapacity, domain.ErrInvalidRequest)
	}
	return nil
}
