package my_bookings_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/wurlinney/test-backend-wurlinney/internal/api/handler/my_bookings"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/booking"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/user"
	"github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/middleware"
	mockMyBookings "github.com/wurlinney/test-backend-wurlinney/internal/mocks/handler/my_bookings"
)

func withAuth(r *http.Request, userID uuid.UUID) *http.Request {
	ctx := middleware.WithUserID(r.Context(), userID)
	ctx = middleware.WithRole(ctx, user.RoleUser)
	return r.WithContext(ctx)
}

func TestHandler_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	userID := uuid.New()

	uc := mockMyBookings.NewMockUseCase(ctrl)
	uc.EXPECT().Execute(gomock.Any(), userID).Return([]booking.Booking{
		{
			ID:        uuid.New(),
			SlotID:    uuid.New(),
			UserID:    userID,
			Status:    booking.StatusActive,
			CreatedAt: time.Now(),
		},
	}, nil)

	h := my_bookings.New(uc)
	req := httptest.NewRequest(http.MethodGet, "/bookings/my", nil)
	req = withAuth(req, userID)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Bookings []struct {
			ID string `json:"id"`
		} `json:"bookings"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(resp.Bookings) != 1 {
		t.Errorf("expected 1 booking, got %d", len(resp.Bookings))
	}
}

func TestHandler_NoAuth(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mockMyBookings.NewMockUseCase(ctrl)

	h := my_bookings.New(uc)
	req := httptest.NewRequest(http.MethodGet, "/bookings/my", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestHandler_InternalError(t *testing.T) {
	ctrl := gomock.NewController(t)
	userID := uuid.New()

	uc := mockMyBookings.NewMockUseCase(ctrl)
	uc.EXPECT().Execute(gomock.Any(), userID).Return(nil, errors.New("db error"))

	h := my_bookings.New(uc)
	req := httptest.NewRequest(http.MethodGet, "/bookings/my", nil)
	req = withAuth(req, userID)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}
