package create_booking_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/booking"
	mockcb "github.com/wurlinney/test-backend-wurlinney/internal/mocks/usecase/create_booking"
	"github.com/wurlinney/test-backend-wurlinney/internal/usecase/create_booking"
)

func TestExecute_Success(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)
	slotID := uuid.New()
	userID := uuid.New()

	repo := mockcb.NewMockBookingRepository(ctrl)
	repo.EXPECT().CreateAtomic(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, b booking.Booking) (booking.Booking, error) {
			return b, nil
		},
	)

	logger := mockcb.NewMockLogger(ctrl)

	uc := create_booking.New(repo, nil, logger)

	result, err := uc.Execute(ctx, create_booking.Input{
		SlotID: slotID,
		UserID: userID,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.SlotID != slotID {
		t.Errorf("expected slotID %v, got %v", slotID, result.SlotID)
	}
	if result.UserID != userID {
		t.Errorf("expected userID %v, got %v", userID, result.UserID)
	}
	if result.Status != booking.StatusActive {
		t.Errorf("expected status active, got %v", result.Status)
	}
}

func TestExecute_SlotNotFound(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)

	repo := mockcb.NewMockBookingRepository(ctrl)
	repo.EXPECT().CreateAtomic(gomock.Any(), gomock.Any()).Return(booking.Booking{}, domain.ErrNotFound)

	logger := mockcb.NewMockLogger(ctrl)

	uc := create_booking.New(repo, nil, logger)

	_, err := uc.Execute(ctx, create_booking.Input{
		SlotID: uuid.New(),
		UserID: uuid.New(),
	})
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestExecute_SlotAlreadyBooked(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)

	repo := mockcb.NewMockBookingRepository(ctrl)
	repo.EXPECT().CreateAtomic(gomock.Any(), gomock.Any()).Return(booking.Booking{}, domain.ErrSlotAlreadyBooked)

	logger := mockcb.NewMockLogger(ctrl)

	uc := create_booking.New(repo, nil, logger)

	_, err := uc.Execute(ctx, create_booking.Input{
		SlotID: uuid.New(),
		UserID: uuid.New(),
	})
	if !errors.Is(err, domain.ErrSlotAlreadyBooked) {
		t.Fatalf("expected ErrSlotAlreadyBooked, got %v", err)
	}
}

func TestExecute_SlotInPast(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)

	repo := mockcb.NewMockBookingRepository(ctrl)
	repo.EXPECT().CreateAtomic(gomock.Any(), gomock.Any()).Return(booking.Booking{}, domain.ErrSlotInPast)

	logger := mockcb.NewMockLogger(ctrl)

	uc := create_booking.New(repo, nil, logger)

	_, err := uc.Execute(ctx, create_booking.Input{
		SlotID: uuid.New(),
		UserID: uuid.New(),
	})
	if !errors.Is(err, domain.ErrSlotInPast) {
		t.Fatalf("expected ErrSlotInPast, got %v", err)
	}
}

func TestExecute_WithConferenceLink(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)

	repo := mockcb.NewMockBookingRepository(ctrl)
	repo.EXPECT().CreateAtomic(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, b booking.Booking) (booking.Booking, error) {
			return b, nil
		},
	)

	confSvc := mockcb.NewMockConferenceService(ctrl)
	confSvc.EXPECT().CreateLink(gomock.Any()).Return("https://meet.example.com/test", nil)

	logger := mockcb.NewMockLogger(ctrl)

	uc := create_booking.New(repo, confSvc, logger)

	result, err := uc.Execute(ctx, create_booking.Input{
		SlotID:               uuid.New(),
		UserID:               uuid.New(),
		CreateConferenceLink: true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ConferenceLink == nil || *result.ConferenceLink != "https://meet.example.com/test" {
		t.Errorf("expected conference link, got %v", result.ConferenceLink)
	}
}

func TestExecute_ConferenceServiceFails_BookingStillCreated(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)

	repo := mockcb.NewMockBookingRepository(ctrl)
	repo.EXPECT().CreateAtomic(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, b booking.Booking) (booking.Booking, error) {
			return b, nil
		},
	)

	confSvc := mockcb.NewMockConferenceService(ctrl)
	confSvc.EXPECT().CreateLink(gomock.Any()).Return("", errors.New("service unavailable"))

	logger := mockcb.NewMockLogger(ctrl)
	logger.EXPECT().WarnContext(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()

	uc := create_booking.New(repo, confSvc, logger)

	result, err := uc.Execute(ctx, create_booking.Input{
		SlotID:               uuid.New(),
		UserID:               uuid.New(),
		CreateConferenceLink: true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ConferenceLink != nil {
		t.Errorf("expected nil conference link, got %v", *result.ConferenceLink)
	}
}
