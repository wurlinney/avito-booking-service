package create_room_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/wurlinney/test-backend-wurlinney/internal/api/handler/create_room"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/room"
	mockCreateRoom "github.com/wurlinney/test-backend-wurlinney/internal/mocks/handler/create_room"
)

func TestHandler_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	roomID := uuid.New()
	uc := mockCreateRoom.NewMockUseCase(ctrl)
	uc.EXPECT().Execute(gomock.Any(), gomock.Any()).Return(room.Room{
		ID:        roomID,
		Name:      "Test Room",
		CreatedAt: time.Now().UTC(),
	}, nil)

	h := create_room.New(uc)
	body := strings.NewReader(`{"name":"Test Room"}`)
	req := httptest.NewRequest(http.MethodPost, "/rooms/create", body)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}

	var resp struct {
		Room struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"room"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Room.Name != "Test Room" {
		t.Errorf("expected name Test Room, got %v", resp.Room.Name)
	}
}

func TestHandler_EmptyName(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mockCreateRoom.NewMockUseCase(ctrl)

	h := create_room.New(uc)
	body := strings.NewReader(`{"name":""}`)
	req := httptest.NewRequest(http.MethodPost, "/rooms/create", body)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestHandler_InvalidBody(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mockCreateRoom.NewMockUseCase(ctrl)

	h := create_room.New(uc)
	body := strings.NewReader(`{bad json`)
	req := httptest.NewRequest(http.MethodPost, "/rooms/create", body)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}
