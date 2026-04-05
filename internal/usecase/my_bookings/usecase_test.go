package my_bookings_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/booking"
	mockmb "github.com/wurlinney/test-backend-wurlinney/internal/mocks/usecase/my_bookings"
	"github.com/wurlinney/test-backend-wurlinney/internal/usecase/my_bookings"
)

func TestExecute_Success(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)
	userID := uuid.New()

	repo := mockmb.NewMockBookingRepository(ctrl)
	repo.EXPECT().ListByUserFuture(gomock.Any(), gomock.Any()).Return(
		[]booking.Booking{
			{ID: uuid.New(), UserID: userID},
		}, nil,
	)

	uc := my_bookings.New(repo)

	result, err := uc.Execute(ctx, userID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("expected 1 booking, got %d", len(result))
	}
	if result[0].UserID != userID {
		t.Errorf("expected userID %v, got %v", userID, result[0].UserID)
	}
}

func TestExecute_Empty(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)

	repo := mockmb.NewMockBookingRepository(ctrl)
	repo.EXPECT().ListByUserFuture(gomock.Any(), gomock.Any()).Return([]booking.Booking{}, nil)

	uc := my_bookings.New(repo)

	result, err := uc.Execute(ctx, uuid.New())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 0 {
		t.Errorf("expected empty, got %d", len(result))
	}
}

func TestExecute_Error(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)

	repo := mockmb.NewMockBookingRepository(ctrl)
	repo.EXPECT().ListByUserFuture(gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))

	uc := my_bookings.New(repo)

	_, err := uc.Execute(ctx, uuid.New())
	if err == nil {
		t.Fatal("expected error")
	}
}
