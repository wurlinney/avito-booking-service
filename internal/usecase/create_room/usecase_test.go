package create_room_test

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/room"
	mock_create_room "github.com/wurlinney/test-backend-wurlinney/internal/mocks/usecase/create_room"
	"github.com/wurlinney/test-backend-wurlinney/internal/usecase/create_room"
)

func TestExecute_Success(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)

	repo := mock_create_room.NewMockRoomRepository(ctrl)
	repo.EXPECT().Create(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, r room.Room) (room.Room, error) {
			return r, nil
		},
	)

	uc := create_room.New(repo)

	desc := "Nice room"
	cap := 10
	result, err := uc.Execute(ctx, create_room.Input{
		Name:        "Room A",
		Description: &desc,
		Capacity:    &cap,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Name != "Room A" {
		t.Errorf("expected name Room A, got %v", result.Name)
	}
	if result.Description == nil || *result.Description != "Nice room" {
		t.Error("expected description")
	}
	if result.Capacity == nil || *result.Capacity != 10 {
		t.Error("expected capacity 10")
	}
}

func TestExecute_RepoError(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)

	repo := mock_create_room.NewMockRoomRepository(ctrl)
	repo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(room.Room{}, errors.New("db error"))

	uc := create_room.New(repo)

	_, err := uc.Execute(ctx, create_room.Input{Name: "Room A"})
	if err == nil {
		t.Fatal("expected error")
	}
}
