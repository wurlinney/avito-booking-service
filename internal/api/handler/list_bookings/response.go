package list_bookings

import "github.com/wurlinney/test-backend-wurlinney/internal/api/dto"

type response struct {
	Bookings   []dto.BookingDTO `json:"bookings"`
	Pagination pagination       `json:"pagination"`
}

type pagination struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
	Total    int `json:"total"`
}
