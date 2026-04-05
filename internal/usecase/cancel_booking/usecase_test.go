package cancel_booking_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/booking"
	mockcb "github.com/wurlinney/test-backend-wurlinney/internal/mocks/usecase/cancel_booking"
	"github.com/wurlinney/test-backend-wurlinney/internal/usecase/cancel_booking"
)

func TestExecute_Success(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)
	bookingID := uuid.New()
	userID := uuid.New()

	txMgr := mockcb.NewMockTxManager(ctrl)
	txMgr.EXPECT().Do(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) },
	)

	repo := mockcb.NewMockBookingRepository(ctrl)
	repo.EXPECT().GetByID(gomock.Any(), gomock.Any()).Return(booking.Booking{
		ID:     bookingID,
		UserID: userID,
		Status: booking.StatusActive,
	}, nil)
	repo.EXPECT().Cancel(gomock.Any(), gomock.Any()).Return(booking.Booking{
		ID:     bookingID,
		UserID: userID,
		Status: booking.StatusCancelled,
	}, nil)

	uc := cancel_booking.New(txMgr, repo)

	result, err := uc.Execute(ctx, bookingID, userID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != booking.StatusCancelled {
		t.Errorf("expected cancelled, got %v", result.Status)
	}
}

func TestExecute_Idempotent(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)
	bookingID := uuid.New()
	userID := uuid.New()

	txMgr := mockcb.NewMockTxManager(ctrl)
	txMgr.EXPECT().Do(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) },
	)

	repo := mockcb.NewMockBookingRepository(ctrl)
	repo.EXPECT().GetByID(gomock.Any(), gomock.Any()).Return(booking.Booking{
		ID:     bookingID,
		UserID: userID,
		Status: booking.StatusCancelled,
	}, nil)
	repo.EXPECT().Cancel(gomock.Any(), gomock.Any()).Times(0)

	uc := cancel_booking.New(txMgr, repo)

	result, err := uc.Execute(ctx, bookingID, userID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != booking.StatusCancelled {
		t.Errorf("expected cancelled, got %v", result.Status)
	}
}

func TestExecute_NotFound(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)

	txMgr := mockcb.NewMockTxManager(ctrl)
	txMgr.EXPECT().Do(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) },
	)

	repo := mockcb.NewMockBookingRepository(ctrl)
	repo.EXPECT().GetByID(gomock.Any(), gomock.Any()).Return(booking.Booking{}, domain.ErrNotFound)

	uc := cancel_booking.New(txMgr, repo)

	_, err := uc.Execute(ctx, uuid.New(), uuid.New())
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestExecute_Forbidden_NotOwner(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)
	bookingID := uuid.New()
	ownerID := uuid.New()
	otherUserID := uuid.New()

	txMgr := mockcb.NewMockTxManager(ctrl)
	txMgr.EXPECT().Do(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) },
	)

	repo := mockcb.NewMockBookingRepository(ctrl)
	repo.EXPECT().GetByID(gomock.Any(), gomock.Any()).Return(booking.Booking{
		ID:     bookingID,
		UserID: ownerID,
		Status: booking.StatusActive,
	}, nil)

	uc := cancel_booking.New(txMgr, repo)

	_, err := uc.Execute(ctx, bookingID, otherUserID)
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}
