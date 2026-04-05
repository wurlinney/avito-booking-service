package list_bookings_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/wurlinney/test-backend-wurlinney/internal/api/handler/list_bookings"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/booking"
	mockListBookings "github.com/wurlinney/test-backend-wurlinney/internal/mocks/handler/list_bookings"
	ucListBookings "github.com/wurlinney/test-backend-wurlinney/internal/usecase/list_bookings"
)

func TestHandler_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mockListBookings.NewMockUseCase(ctrl)

	uc.EXPECT().Execute(gomock.Any(), 1, 20).Return(ucListBookings.Output{
		Bookings: []booking.Booking{
			{
				ID:        uuid.New(),
				SlotID:    uuid.New(),
				UserID:    uuid.New(),
				Status:    booking.StatusActive,
				CreatedAt: time.Now(),
			},
		},
		Page:     1,
		PageSize: 20,
		Total:    1,
	}, nil)

	h := list_bookings.New(uc)
	req := httptest.NewRequest(http.MethodGet, "/bookings/list?page=1&pageSize=20", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Bookings   []struct{ ID string } `json:"bookings"`
		Pagination struct {
			Page     int `json:"page"`
			PageSize int `json:"pageSize"`
			Total    int `json:"total"`
		} `json:"pagination"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(resp.Bookings) != 1 {
		t.Errorf("expected 1 booking, got %d", len(resp.Bookings))
	}
	if resp.Pagination.Total != 1 {
		t.Errorf("expected total 1, got %d", resp.Pagination.Total)
	}
}

func TestHandler_InternalError(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mockListBookings.NewMockUseCase(ctrl)
	uc.EXPECT().Execute(gomock.Any(), gomock.Any(), gomock.Any()).Return(ucListBookings.Output{}, errors.New("db error"))

	h := list_bookings.New(uc)
	req := httptest.NewRequest(http.MethodGet, "/bookings/list", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}
