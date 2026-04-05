package create_booking

import (
	"context"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/booking"
)

//go:generate mockgen -source=contract.go -destination=../../mocks/usecase/create_booking/mock.go -package=mock_create_booking

// BookingRepository - атомарное создание брони с проверкой слота.
type BookingRepository interface {
	CreateAtomic(ctx context.Context, b booking.Booking) (booking.Booking, error)
}

// ConferenceService - внешний сервис для создания ссылки на конференцию.
type ConferenceService interface {
	CreateLink(ctx context.Context) (string, error)
}

// Logger - только WarnContext, потому что usecase логирует единственный случай:
// conference service недоступен, но бронь создаётся без ссылки.
type Logger interface {
	WarnContext(ctx context.Context, msg string, args ...any)
}
