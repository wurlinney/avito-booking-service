package list_bookings

import (
	"context"

	ucListBookings "github.com/wurlinney/test-backend-wurlinney/internal/usecase/list_bookings"
)

//go:generate mockgen -source=contract.go -destination=../../../mocks/handler/list_bookings/mock.go -package=mock_handler_list_bookings

type UseCase interface {
	Execute(ctx context.Context, page, pageSize int) (ucListBookings.Output, error)
}
