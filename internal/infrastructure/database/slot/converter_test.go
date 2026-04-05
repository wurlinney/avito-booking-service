package slot

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestToDomain(t *testing.T) {
	id := uuid.New()
	roomID := uuid.New()
	start := time.Date(2026, 4, 5, 9, 0, 0, 0, time.UTC)
	end := time.Date(2026, 4, 5, 9, 30, 0, 0, time.UTC)

	m := slotModel{
		ID:        id,
		RoomID:    roomID,
		StartTime: start,
		EndTime:   end,
	}

	got := toDomain(m)

	if got.ID != id {
		t.Errorf("ID: got %v, want %v", got.ID, id)
	}
	if got.RoomID != roomID {
		t.Errorf("RoomID: got %v, want %v", got.RoomID, roomID)
	}
	if !got.Start.Equal(start) {
		t.Errorf("Start: got %v, want %v", got.Start, start)
	}
	if !got.End.Equal(end) {
		t.Errorf("End: got %v, want %v", got.End, end)
	}
}

func TestToDomainList(t *testing.T) {
	models := []slotModel{
		{ID: uuid.New(), RoomID: uuid.New(), StartTime: time.Now().UTC(), EndTime: time.Now().UTC().Add(30 * time.Minute)},
		{ID: uuid.New(), RoomID: uuid.New(), StartTime: time.Now().UTC(), EndTime: time.Now().UTC().Add(30 * time.Minute)},
	}

	got := toDomainList(models)

	if len(got) != 2 {
		t.Fatalf("len: got %d, want 2", len(got))
	}
	for i, m := range models {
		if got[i].ID != m.ID {
			t.Errorf("[%d].ID: got %v, want %v", i, got[i].ID, m.ID)
		}
	}
}

func TestToDomainList_Empty(t *testing.T) {
	got := toDomainList([]slotModel{})
	if len(got) != 0 {
		t.Fatalf("len: got %d, want 0", len(got))
	}
}
