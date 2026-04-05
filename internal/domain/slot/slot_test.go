package slot

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestGenerateID_Deterministic(t *testing.T) {
	roomID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	start := time.Date(2025, 1, 15, 10, 0, 0, 0, time.UTC)

	id1 := GenerateID(roomID, start)
	id2 := GenerateID(roomID, start)

	if id1 != id2 {
		t.Errorf("same inputs produced different IDs: %s vs %s", id1, id2)
	}
}

func TestGenerateID_DifferentInputs(t *testing.T) {
	room1 := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	room2 := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	start1 := time.Date(2025, 1, 15, 10, 0, 0, 0, time.UTC)
	start2 := time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC)

	id1 := GenerateID(room1, start1)
	id2 := GenerateID(room2, start1)
	id3 := GenerateID(room1, start2)

	if id1 == id2 {
		t.Error("different roomIDs should produce different IDs")
	}
	if id1 == id3 {
		t.Error("different start times should produce different IDs")
	}
}
