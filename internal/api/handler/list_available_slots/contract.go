package list_available_slots

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/slot"
)

//go:generate mockgen -source=contract.go -destination=../../../mocks/handler/list_available_slots/mock.go -package=mock_handler_list_available_slots

type UseCase interface {
	Execute(ctx context.Context, roomID uuid.UUID, date time.Time) ([]slot.Slot, error)
}
