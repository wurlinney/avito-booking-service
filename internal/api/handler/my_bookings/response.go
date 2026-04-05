package my_bookings

import "github.com/wurlinney/test-backend-wurlinney/internal/api/dto"

type response struct {
	Bookings []dto.BookingDTO `json:"bookings"`
}
