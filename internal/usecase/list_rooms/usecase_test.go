package list_rooms_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/room"
	mock_list_rooms "github.com/wurlinney/test-backend-wurlinney/internal/mocks/usecase/list_rooms"
	"github.com/wurlinney/test-backend-wurlinney/internal/usecase/list_rooms"
)

func TestExecute_Success(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)

	repo := mock_list_rooms.NewMockRoomRepository(ctrl)
	repo.EXPECT().List(gomock.Any()).Return([]room.Room{
		{ID: uuid.New(), Name: "Room A"},
		{ID: uuid.New(), Name: "Room B"},
	}, nil)

	uc := list_rooms.New(repo)

	result, err := uc.Execute(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 2 {
		t.Fatalf("expected 2 rooms, got %d", len(result))
	}
	if result[0].Name != "Room A" {
		t.Errorf("expected first room Room A, got %v", result[0].Name)
	}
	if result[1].Name != "Room B" {
		t.Errorf("expected second room Room B, got %v", result[1].Name)
	}
}

func TestExecute_Empty(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)

	repo := mock_list_rooms.NewMockRoomRepository(ctrl)
	repo.EXPECT().List(gomock.Any()).Return([]room.Room{}, nil)

	uc := list_rooms.New(repo)

	result, err := uc.Execute(ctx)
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

	repo := mock_list_rooms.NewMockRoomRepository(ctrl)
	repo.EXPECT().List(gomock.Any()).Return(nil, errors.New("db error"))

	uc := list_rooms.New(repo)

	_, err := uc.Execute(ctx)
	if err == nil {
		t.Fatal("expected error")
	}
}
