package create_schedule_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/wurlinney/test-backend-wurlinney/internal/api/handler/create_schedule"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/schedule"
	mockCreateSchedule "github.com/wurlinney/test-backend-wurlinney/internal/mocks/handler/create_schedule"
)

func withRoomID(r *http.Request, value string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("roomId", value)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
}

func jsonBody(t *testing.T, v any) *bytes.Buffer {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return bytes.NewBuffer(b)
}

func TestHandler_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	roomID := uuid.New()

	uc := mockCreateSchedule.NewMockUseCase(ctrl)
	uc.EXPECT().Execute(gomock.Any(), gomock.Any()).Return(schedule.Schedule{
		ID:         uuid.New(),
		RoomID:     roomID,
		DaysOfWeek: []schedule.Weekday{schedule.Monday, schedule.Wednesday},
		StartTime:  "09:00",
		EndTime:    "18:00",
	}, nil)

	body := jsonBody(t, map[string]any{
		"daysOfWeek": []int{1, 3},
		"startTime":  "09:00",
		"endTime":    "18:00",
	})

	h := create_schedule.New(uc)
	req := httptest.NewRequest(http.MethodPost, "/rooms/"+roomID.String()+"/schedule/create", body)
	req = withRoomID(req, roomID.String())
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d, body: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Schedule struct {
			ID string `json:"id"`
		} `json:"schedule"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Schedule.ID == "" {
		t.Error("expected schedule id in response")
	}
}

func TestHandler_InvalidRoomID(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mockCreateSchedule.NewMockUseCase(ctrl)

	body := jsonBody(t, map[string]any{
		"daysOfWeek": []int{1},
		"startTime":  "09:00",
		"endTime":    "18:00",
	})

	h := create_schedule.New(uc)
	req := httptest.NewRequest(http.MethodPost, "/rooms/not-uuid/schedule/create", body)
	req = withRoomID(req, "not-uuid")
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestHandler_InvalidBody(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mockCreateSchedule.NewMockUseCase(ctrl)

	roomID := uuid.New()
	h := create_schedule.New(uc)
	req := httptest.NewRequest(http.MethodPost, "/rooms/"+roomID.String()+"/schedule/create",
		bytes.NewBufferString("{invalid"))
	req = withRoomID(req, roomID.String())
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestHandler_RoomNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mockCreateSchedule.NewMockUseCase(ctrl)
	uc.EXPECT().Execute(gomock.Any(), gomock.Any()).Return(schedule.Schedule{}, domain.ErrNotFound)

	roomID := uuid.New()
	body := jsonBody(t, map[string]any{
		"daysOfWeek": []int{1},
		"startTime":  "09:00",
		"endTime":    "18:00",
	})

	h := create_schedule.New(uc)
	req := httptest.NewRequest(http.MethodPost, "/rooms/"+roomID.String()+"/schedule/create", body)
	req = withRoomID(req, roomID.String())
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d, body: %s", rec.Code, rec.Body.String())
	}
}

func TestHandler_ScheduleAlreadyExists(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mockCreateSchedule.NewMockUseCase(ctrl)
	uc.EXPECT().Execute(gomock.Any(), gomock.Any()).Return(schedule.Schedule{}, domain.ErrScheduleExists)

	roomID := uuid.New()
	body := jsonBody(t, map[string]any{
		"daysOfWeek": []int{1},
		"startTime":  "09:00",
		"endTime":    "18:00",
	})

	h := create_schedule.New(uc)
	req := httptest.NewRequest(http.MethodPost, "/rooms/"+roomID.String()+"/schedule/create", body)
	req = withRoomID(req, roomID.String())
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d, body: %s", rec.Code, rec.Body.String())
	}
}
