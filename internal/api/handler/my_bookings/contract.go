package my_bookings

import (
	"context"

	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/booking"
)

//go:generate mockgen -source=contract.go -destination=../../../mocks/handler/my_bookings/mock.go -package=mock_handler_my_bookings

type UseCase interface {
	Execute(ctx context.Context, userID uuid.UUID) ([]booking.Booking, error)
}
