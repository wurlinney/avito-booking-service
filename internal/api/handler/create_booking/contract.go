package create_booking

import (
	"context"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/booking"
	ucCreateBooking "github.com/wurlinney/test-backend-wurlinney/internal/usecase/create_booking"
)

//go:generate mockgen -source=contract.go -destination=../../../mocks/handler/create_booking/mock.go -package=mock_handler_create_booking

type UseCase interface {
	Execute(ctx context.Context, in ucCreateBooking.Input) (booking.Booking, error)
}
