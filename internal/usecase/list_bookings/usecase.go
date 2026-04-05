package list_bookings

import (
	"context"
	"fmt"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/booking"
)

type UseCase struct {
	bookingRepo BookingRepository
}

func New(bookingRepo BookingRepository) *UseCase {
	return &UseCase{bookingRepo: bookingRepo}
}

type Output struct {
	Bookings []booking.Booking
	Total    int
	Page     int
	PageSize int
}

const maxPageSize = 100

// Execute возвращает все брони с пагинацией (для админа).
func (uc *UseCase) Execute(ctx context.Context, page, pageSize int) (Output, error) {
	page = max(page, 1)
	if pageSize < 1 {
		pageSize = 20
	}
	pageSize = min(pageSize, maxPageSize)

	bookings, total, err := uc.bookingRepo.ListPaginated(ctx, page, pageSize)
	if err != nil {
		return Output{}, fmt.Errorf("list bookings: %w", err)
	}

	return Output{
		Bookings: bookings,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}
