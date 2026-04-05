package cancel_booking_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/wurlinney/test-backend-wurlinney/internal/api/handler/cancel_booking"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/booking"
	"github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/middleware"
	mockCancelBooking "github.com/wurlinney/test-backend-wurlinney/internal/mocks/handler/cancel_booking"
)

// withAuth добавляет user_id и role в контекст запроса.
func withAuth(r *http.Request, userID uuid.UUID) *http.Request {
	ctx := middleware.WithUserID(r.Context(), userID)
	ctx = middleware.WithRole(ctx, "user")
	return r.WithContext(ctx)
}

// withBookingID добавляет bookingId URL-параметр chi в контекст.
func withBookingID(r *http.Request, value string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("bookingId", value)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
}

func TestHandler_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	bookingID := uuid.New()
	userID := uuid.New()

	uc := mockCancelBooking.NewMockUseCase(ctrl)
	uc.EXPECT().Execute(gomock.Any(), gomock.Any(), gomock.Any()).Return(booking.Booking{
		ID:     bookingID,
		UserID: userID,
		Status: booking.StatusCancelled,
	}, nil)

	h := cancel_booking.New(uc)
	req := httptest.NewRequest(http.MethodPost, "/bookings/"+bookingID.String()+"/cancel", nil)
	req = withAuth(req, userID)
	req = withBookingID(req, bookingID.String())
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Booking struct {
			Status string `json:"status"`
		} `json:"booking"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Booking.Status != "cancelled" {
		t.Errorf("expected cancelled, got %v", resp.Booking.Status)
	}
}

func TestHandler_NoAuth(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mockCancelBooking.NewMockUseCase(ctrl)

	h := cancel_booking.New(uc)
	req := httptest.NewRequest(http.MethodPost, "/bookings/xxx/cancel", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestHandler_InvalidBookingID(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mockCancelBooking.NewMockUseCase(ctrl)

	h := cancel_booking.New(uc)
	req := httptest.NewRequest(http.MethodPost, "/bookings/not-uuid/cancel", nil)
	req = withAuth(req, uuid.New())
	req = withBookingID(req, "not-uuid")
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestHandler_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mockCancelBooking.NewMockUseCase(ctrl)
	uc.EXPECT().Execute(gomock.Any(), gomock.Any(), gomock.Any()).Return(booking.Booking{}, domain.ErrNotFound)

	bookingID := uuid.New()
	h := cancel_booking.New(uc)
	req := httptest.NewRequest(http.MethodPost, "/bookings/"+bookingID.String()+"/cancel", nil)
	req = withAuth(req, uuid.New())
	req = withBookingID(req, bookingID.String())
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestHandler_Forbidden(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mockCancelBooking.NewMockUseCase(ctrl)
	uc.EXPECT().Execute(gomock.Any(), gomock.Any(), gomock.Any()).Return(booking.Booking{}, domain.ErrForbidden)

	bookingID := uuid.New()
	h := cancel_booking.New(uc)
	req := httptest.NewRequest(http.MethodPost, "/bookings/"+bookingID.String()+"/cancel", nil)
	req = withAuth(req, uuid.New())
	req = withBookingID(req, bookingID.String())
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", rec.Code)
	}
}
