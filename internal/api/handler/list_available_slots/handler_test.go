package list_available_slots_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/wurlinney/test-backend-wurlinney/internal/api/handler/list_available_slots"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/slot"
	mockListSlots "github.com/wurlinney/test-backend-wurlinney/internal/mocks/handler/list_available_slots"
)

func withRoomID(r *http.Request, value string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("roomId", value)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
}

func TestHandler_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	roomID := uuid.New()

	uc := mockListSlots.NewMockUseCase(ctrl)
	uc.EXPECT().Execute(gomock.Any(), roomID, gomock.Any()).Return([]slot.Slot{
		{
			ID:     uuid.New(),
			RoomID: roomID,
			Start:  time.Date(2026, 4, 7, 9, 0, 0, 0, time.UTC),
			End:    time.Date(2026, 4, 7, 9, 30, 0, 0, time.UTC),
		},
	}, nil)

	h := list_available_slots.New(uc)
	req := httptest.NewRequest(http.MethodGet, "/rooms/"+roomID.String()+"/slots/list?date=2026-04-07", nil)
	req = withRoomID(req, roomID.String())
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Slots []struct {
			ID string `json:"id"`
		} `json:"slots"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(resp.Slots) != 1 {
		t.Errorf("expected 1 slot, got %d", len(resp.Slots))
	}
}

func TestHandler_InvalidRoomID(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mockListSlots.NewMockUseCase(ctrl)

	h := list_available_slots.New(uc)
	req := httptest.NewRequest(http.MethodGet, "/rooms/not-uuid/slots/list?date=2026-04-07", nil)
	req = withRoomID(req, "not-uuid")
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestHandler_MissingDate(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mockListSlots.NewMockUseCase(ctrl)

	roomID := uuid.New()
	h := list_available_slots.New(uc)
	req := httptest.NewRequest(http.MethodGet, "/rooms/"+roomID.String()+"/slots/list", nil)
	req = withRoomID(req, roomID.String())
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestHandler_InvalidDateFormat(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mockListSlots.NewMockUseCase(ctrl)

	roomID := uuid.New()
	h := list_available_slots.New(uc)
	req := httptest.NewRequest(http.MethodGet, "/rooms/"+roomID.String()+"/slots/list?date=07-04-2026", nil)
	req = withRoomID(req, roomID.String())
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestHandler_RoomNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mockListSlots.NewMockUseCase(ctrl)
	uc.EXPECT().Execute(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, domain.ErrNotFound)

	roomID := uuid.New()
	h := list_available_slots.New(uc)
	req := httptest.NewRequest(http.MethodGet, "/rooms/"+roomID.String()+"/slots/list?date=2026-04-07", nil)
	req = withRoomID(req, roomID.String())
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d, body: %s", rec.Code, rec.Body.String())
	}
}
