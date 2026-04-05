package schedule

import (
	"testing"

	"github.com/google/uuid"
	"github.com/lib/pq"

	domainSchedule "github.com/wurlinney/test-backend-wurlinney/internal/domain/schedule"
)

func TestToDomain(t *testing.T) {
	id := uuid.New()
	roomID := uuid.New()

	m := scheduleModel{
		ID:         id,
		RoomID:     roomID,
		DaysOfWeek: pq.Int64Array{1, 3, 5},
		StartTime:  "09:00:00",
		EndTime:    "18:00:00",
	}

	got := toDomain(m)

	if got.ID != id {
		t.Errorf("ID: got %v, want %v", got.ID, id)
	}
	if got.RoomID != roomID {
		t.Errorf("RoomID: got %v, want %v", got.RoomID, roomID)
	}
	if len(got.DaysOfWeek) != 3 {
		t.Fatalf("DaysOfWeek len: got %d, want 3", len(got.DaysOfWeek))
	}
	expected := []domainSchedule.Weekday{domainSchedule.Monday, domainSchedule.Wednesday, domainSchedule.Friday}
	for i, d := range expected {
		if got.DaysOfWeek[i] != d {
			t.Errorf("DaysOfWeek[%d]: got %v, want %v", i, got.DaysOfWeek[i], d)
		}
	}
	if got.StartTime != "09:00" {
		t.Errorf("StartTime: got %v, want 09:00", got.StartTime)
	}
	if got.EndTime != "18:00" {
		t.Errorf("EndTime: got %v, want 18:00", got.EndTime)
	}
}

func TestToDomain_EmptyDays(t *testing.T) {
	m := scheduleModel{
		ID:         uuid.New(),
		RoomID:     uuid.New(),
		DaysOfWeek: pq.Int64Array{},
		StartTime:  "10:00",
		EndTime:    "12:00",
	}

	got := toDomain(m)

	if len(got.DaysOfWeek) != 0 {
		t.Fatalf("DaysOfWeek len: got %d, want 0", len(got.DaysOfWeek))
	}
}

func TestTrimSeconds(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"09:00:00", "09:00"},
		{"18:30:45", "18:30"},
		{"09:00", "09:00"},
		{"9", "9"},
		{"", ""},
		{"12:00:00+00", "12:00"},
	}

	for _, tt := range tests {
		got := trimSeconds(tt.input)
		if got != tt.want {
			t.Errorf("trimSeconds(%q): got %q, want %q", tt.input, got, tt.want)
		}
	}
}
