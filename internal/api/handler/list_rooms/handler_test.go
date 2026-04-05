package list_rooms_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/wurlinney/test-backend-wurlinney/internal/api/handler/list_rooms"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/room"
	mockListRooms "github.com/wurlinney/test-backend-wurlinney/internal/mocks/handler/list_rooms"
)

func TestHandler_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mockListRooms.NewMockUseCase(ctrl)

	desc := "Big room"
	cap := 10
	uc.EXPECT().Execute(gomock.Any()).Return([]room.Room{
		{
			ID:          uuid.New(),
			Name:        "Room A",
			Description: &desc,
			Capacity:    &cap,
			CreatedAt:   time.Now(),
		},
	}, nil)

	h := list_rooms.New(uc)
	req := httptest.NewRequest(http.MethodGet, "/rooms/list", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Rooms []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"rooms"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(resp.Rooms) != 1 {
		t.Errorf("expected 1 room, got %d", len(resp.Rooms))
	}
	if resp.Rooms[0].Name != "Room A" {
		t.Errorf("expected 'Room A', got %q", resp.Rooms[0].Name)
	}
}

func TestHandler_InternalError(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mockListRooms.NewMockUseCase(ctrl)
	uc.EXPECT().Execute(gomock.Any()).Return(nil, errors.New("db error"))

	h := list_rooms.New(uc)
	req := httptest.NewRequest(http.MethodGet, "/rooms/list", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}
