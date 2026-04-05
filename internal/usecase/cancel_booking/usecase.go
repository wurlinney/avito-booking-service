package cancel_booking

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/booking"
)

type UseCase struct {
	txManager   TxManager
	bookingRepo BookingRepository
}

func New(txManager TxManager, bookingRepo BookingRepository) *UseCase {
	return &UseCase{txManager: txManager, bookingRepo: bookingRepo}
}

// Execute отменяет бронь в транзакции.
func (uc *UseCase) Execute(ctx context.Context, bookingID, userID uuid.UUID) (booking.Booking, error) {
	var result booking.Booking

	err := uc.txManager.Do(ctx, func(ctx context.Context) error {
		b, err := uc.bookingRepo.GetByID(ctx, bookingID)
		if err != nil {
			return fmt.Errorf("cancel booking: %w", err)
		}

		if b.UserID != userID {
			return fmt.Errorf("cancel booking: %w", domain.ErrForbidden)
		}

		if b.Status == booking.StatusCancelled {
			result = b
			return nil
		}

		result, err = uc.bookingRepo.Cancel(ctx, bookingID)
		if err != nil {
			return fmt.Errorf("cancel booking: %w", err)
		}
		return nil
	})
	if err != nil {
		return booking.Booking{}, err
	}

	return result, nil
}
