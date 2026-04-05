package create_booking_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/wurlinney/test-backend-wurlinney/internal/api/handler/create_booking"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/booking"
	"github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/middleware"
	mockCreateBooking "github.com/wurlinney/test-backend-wurlinney/internal/mocks/handler/create_booking"
)

func withAuth(r *http.Request, userID uuid.UUID) *http.Request {
	ctx := middleware.WithUserID(r.Context(), userID)
	ctx = middleware.WithRole(ctx, "user")
	return r.WithContext(ctx)
}

func TestHandler_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	slotID := uuid.New()
	userID := uuid.New()

	uc := mockCreateBooking.NewMockUseCase(ctrl)
	uc.EXPECT().Execute(gomock.Any(), gomock.Any()).Return(booking.Booking{
		ID:     uuid.New(),
		SlotID: slotID,
		UserID: userID,
		Status: booking.StatusActive,
	}, nil)

	h := create_booking.New(uc)
	body := strings.NewReader(`{"slotId":"` + slotID.String() + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/bookings/create", body)
	req = withAuth(req, userID)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d, body: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Booking struct {
			Status string `json:"status"`
			SlotID string `json:"slotId"`
		} `json:"booking"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Booking.Status != "active" {
		t.Errorf("expected active, got %v", resp.Booking.Status)
	}
}

func TestHandler_NoAuth(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mockCreateBooking.NewMockUseCase(ctrl)

	h := create_booking.New(uc)
	body := strings.NewReader(`{"slotId":"` + uuid.New().String() + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/bookings/create", body)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestHandler_InvalidSlotID(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mockCreateBooking.NewMockUseCase(ctrl)

	h := create_booking.New(uc)
	body := strings.NewReader(`{"slotId":"not-uuid"}`)
	req := httptest.NewRequest(http.MethodPost, "/bookings/create", body)
	req = withAuth(req, uuid.New())
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestHandler_SlotAlreadyBooked(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mockCreateBooking.NewMockUseCase(ctrl)
	uc.EXPECT().Execute(gomock.Any(), gomock.Any()).Return(booking.Booking{}, domain.ErrSlotAlreadyBooked)

	h := create_booking.New(uc)
	body := strings.NewReader(`{"slotId":"` + uuid.New().String() + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/bookings/create", body)
	req = withAuth(req, uuid.New())
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", rec.Code)
	}
}

func TestHandler_SlotNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mockCreateBooking.NewMockUseCase(ctrl)
	uc.EXPECT().Execute(gomock.Any(), gomock.Any()).Return(booking.Booking{}, domain.ErrNotFound)

	h := create_booking.New(uc)
	body := strings.NewReader(`{"slotId":"` + uuid.New().String() + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/bookings/create", body)
	req = withAuth(req, uuid.New())
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}
