package my_bookings

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/booking"
)

type UseCase struct {
	bookingRepo BookingRepository
}

func New(bookingRepo BookingRepository) *UseCase {
	return &UseCase{bookingRepo: bookingRepo}
}

// Execute возвращает будущие брони текущего пользователя.
func (uc *UseCase) Execute(ctx context.Context, userID uuid.UUID) ([]booking.Booking, error) {
	bookings, err := uc.bookingRepo.ListByUserFuture(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("my bookings: %w", err)
	}
	return bookings, nil
}
