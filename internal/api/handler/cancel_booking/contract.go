package cancel_booking

import (
	"context"

	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/booking"
)

//go:generate mockgen -source=contract.go -destination=../../../mocks/handler/cancel_booking/mock.go -package=mock_handler_cancel_booking

type UseCase interface {
	Execute(ctx context.Context, bookingID, userID uuid.UUID) (booking.Booking, error)
}
