package create_booking

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/booking"
)

type UseCase struct {
	bookingRepo BookingRepository
	confService ConferenceService
	log         Logger
}

func New(bookingRepo BookingRepository, confService ConferenceService, log Logger) *UseCase {
	return &UseCase{bookingRepo: bookingRepo, confService: confService, log: log}
}

type Input struct {
	SlotID               uuid.UUID
	UserID               uuid.UUID
	CreateConferenceLink bool
}

// Execute создает бронь на слот.
func (uc *UseCase) Execute(ctx context.Context, in Input) (booking.Booking, error) {
	var confLink *string
	if in.CreateConferenceLink && uc.confService != nil {
		link, err := uc.confService.CreateLink(ctx)
		if err != nil {
			uc.log.WarnContext(ctx, "conference service unavailable, booking without link",
				"error", err,
				"slot_id", in.SlotID,
			)
		} else {
			confLink = &link
		}
	}

	b := booking.Booking{
		ID:             uuid.New(),
		SlotID:         in.SlotID,
		UserID:         in.UserID,
		Status:         booking.StatusActive,
		ConferenceLink: confLink,
		CreatedAt:      time.Now().UTC(),
	}

	created, err := uc.bookingRepo.CreateAtomic(ctx, b)
	if err != nil {
		return booking.Booking{}, fmt.Errorf("create booking: %w", err)
	}

	return created, nil
}
