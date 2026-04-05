package create_booking

import "github.com/wurlinney/test-backend-wurlinney/internal/api/dto"

type response struct {
	Booking dto.BookingDTO `json:"booking"`
}
