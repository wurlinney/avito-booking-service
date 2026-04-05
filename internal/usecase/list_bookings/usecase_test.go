package list_bookings_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/booking"
	mocklb "github.com/wurlinney/test-backend-wurlinney/internal/mocks/usecase/list_bookings"
	"github.com/wurlinney/test-backend-wurlinney/internal/usecase/list_bookings"
)

func TestExecute_Success(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)

	repo := mocklb.NewMockBookingRepository(ctrl)
	repo.EXPECT().ListPaginated(gomock.Any(), gomock.Any(), gomock.Any()).Return(
		[]booking.Booking{{ID: uuid.New()}}, 1, nil,
	)

	uc := list_bookings.New(repo)

	out, err := uc.Execute(ctx, 1, 20)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Total != 1 {
		t.Errorf("expected total 1, got %d", out.Total)
	}
	if len(out.Bookings) != 1 {
		t.Errorf("expected 1 booking, got %d", len(out.Bookings))
	}
}

func TestExecute_DefaultPagination(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)

	var receivedPage, receivedPageSize int
	repo := mocklb.NewMockBookingRepository(ctrl)
	repo.EXPECT().ListPaginated(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, page, pageSize int) ([]booking.Booking, int, error) {
			receivedPage = page
			receivedPageSize = pageSize
			return []booking.Booking{}, 0, nil
		},
	)

	uc := list_bookings.New(repo)

	_, err := uc.Execute(ctx, 0, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if receivedPage != 1 {
		t.Errorf("expected page 1, got %d", receivedPage)
	}
	if receivedPageSize != 20 {
		t.Errorf("expected pageSize 20, got %d", receivedPageSize)
	}
}

func TestExecute_MaxPageSize(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)

	var receivedPageSize int
	repo := mocklb.NewMockBookingRepository(ctrl)
	repo.EXPECT().ListPaginated(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, _, pageSize int) ([]booking.Booking, int, error) {
			receivedPageSize = pageSize
			return []booking.Booking{}, 0, nil
		},
	)

	uc := list_bookings.New(repo)

	_, err := uc.Execute(ctx, 1, 500)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if receivedPageSize != 100 {
		t.Errorf("expected pageSize capped to 100, got %d", receivedPageSize)
	}
}
