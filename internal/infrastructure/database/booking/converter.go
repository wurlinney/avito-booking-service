package booking

import domainBooking "github.com/wurlinney/test-backend-wurlinney/internal/domain/booking"

func toDomain(m bookingModel) domainBooking.Booking {
	return domainBooking.Booking{
		ID:             m.ID,
		SlotID:         m.SlotID,
		UserID:         m.UserID,
		Status:         domainBooking.Status(m.Status),
		ConferenceLink: m.ConferenceLink,
		CreatedAt:      m.CreatedAt,
	}
}

func toDomainList(models []bookingModel) []domainBooking.Booking {
	bookings := make([]domainBooking.Booking, len(models))
	for i, m := range models {
		bookings[i] = toDomain(m)
	}
	return bookings
}
