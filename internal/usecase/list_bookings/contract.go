package list_bookings

import (
	"context"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/booking"
)

//go:generate mockgen -source=contract.go -destination=../../mocks/usecase/list_bookings/mock.go -package=mock_list_bookings

// BookingRepository - получение всех броней с пагинацией.
type BookingRepository interface {
	ListPaginated(ctx context.Context, page, pageSize int) ([]booking.Booking, int, error)
}
