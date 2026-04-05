package room

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestToDomain(t *testing.T) {
	id := uuid.New()
	now := time.Now().UTC()
	desc := "A nice room"
	cap := 10

	m := roomModel{
		ID:          id,
		Name:        "Room A",
		Description: &desc,
		Capacity:    &cap,
		CreatedAt:   now,
	}

	got := toDomain(m)

	if got.ID != id {
		t.Errorf("ID: got %v, want %v", got.ID, id)
	}
	if got.Name != "Room A" {
		t.Errorf("Name: got %v, want %v", got.Name, "Room A")
	}
	if got.Description == nil || *got.Description != desc {
		t.Errorf("Description: got %v, want %v", got.Description, &desc)
	}
	if got.Capacity == nil || *got.Capacity != cap {
		t.Errorf("Capacity: got %v, want %v", got.Capacity, &cap)
	}
	if !got.CreatedAt.Equal(now) {
		t.Errorf("CreatedAt: got %v, want %v", got.CreatedAt, now)
	}
}

func TestToDomain_NilOptionalFields(t *testing.T) {
	m := roomModel{
		ID:          uuid.New(),
		Name:        "Room B",
		Description: nil,
		Capacity:    nil,
		CreatedAt:   time.Now().UTC(),
	}

	got := toDomain(m)

	if got.Description != nil {
		t.Errorf("Description: got %v, want nil", got.Description)
	}
	if got.Capacity != nil {
		t.Errorf("Capacity: got %v, want nil", got.Capacity)
	}
}

func TestToDomainList(t *testing.T) {
	models := []roomModel{
		{ID: uuid.New(), Name: "Room 1", CreatedAt: time.Now().UTC()},
		{ID: uuid.New(), Name: "Room 2", CreatedAt: time.Now().UTC()},
		{ID: uuid.New(), Name: "Room 3", CreatedAt: time.Now().UTC()},
	}

	got := toDomainList(models)

	if len(got) != 3 {
		t.Fatalf("len: got %d, want 3", len(got))
	}
	for i, m := range models {
		if got[i].ID != m.ID {
			t.Errorf("[%d].ID: got %v, want %v", i, got[i].ID, m.ID)
		}
		if got[i].Name != m.Name {
			t.Errorf("[%d].Name: got %v, want %v", i, got[i].Name, m.Name)
		}
	}
}

func TestToDomainList_Empty(t *testing.T) {
	got := toDomainList([]roomModel{})
	if len(got) != 0 {
		t.Fatalf("len: got %d, want 0", len(got))
	}
}
