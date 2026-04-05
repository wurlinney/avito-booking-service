package cancel_booking

import (
	"context"

	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/booking"
)

//go:generate mockgen -source=contract.go -destination=../../mocks/usecase/cancel_booking/mock.go -package=mock_cancel_booking

// TxManager - менеджер транзакций.
type TxManager interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

// BookingRepository - получение и отмена брони.
type BookingRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (booking.Booking, error)
	Cancel(ctx context.Context, id uuid.UUID) (booking.Booking, error)
}
