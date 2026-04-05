package my_bookings

import (
	"context"

	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/booking"
)

//go:generate mockgen -source=contract.go -destination=../../mocks/usecase/my_bookings/mock.go -package=mock_my_bookings

// BookingRepository - получение будущих броней пользователя.
type BookingRepository interface {
	ListByUserFuture(ctx context.Context, userID uuid.UUID) ([]booking.Booking, error)
}
