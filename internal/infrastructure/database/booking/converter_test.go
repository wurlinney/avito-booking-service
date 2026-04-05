package booking

import (
	"testing"
	"time"

	"github.com/google/uuid"

	domainBooking "github.com/wurlinney/test-backend-wurlinney/internal/domain/booking"
)

func TestToDomain(t *testing.T) {
	id := uuid.New()
	slotID := uuid.New()
	userID := uuid.New()
	now := time.Now().UTC()
	link := "https://meet.example.com/abc"

	m := bookingModel{
		ID:             id,
		SlotID:         slotID,
		UserID:         userID,
		Status:         "active",
		ConferenceLink: &link,
		CreatedAt:      now,
	}

	got := toDomain(m)

	if got.ID != id {
		t.Errorf("ID: got %v, want %v", got.ID, id)
	}
	if got.SlotID != slotID {
		t.Errorf("SlotID: got %v, want %v", got.SlotID, slotID)
	}
	if got.UserID != userID {
		t.Errorf("UserID: got %v, want %v", got.UserID, userID)
	}
	if got.Status != domainBooking.StatusActive {
		t.Errorf("Status: got %v, want %v", got.Status, domainBooking.StatusActive)
	}
	if got.ConferenceLink == nil || *got.ConferenceLink != link {
		t.Errorf("ConferenceLink: got %v, want %v", got.ConferenceLink, &link)
	}
	if !got.CreatedAt.Equal(now) {
		t.Errorf("CreatedAt: got %v, want %v", got.CreatedAt, now)
	}
}

func TestToDomain_NilConferenceLink(t *testing.T) {
	m := bookingModel{
		ID:             uuid.New(),
		SlotID:         uuid.New(),
		UserID:         uuid.New(),
		Status:         "cancelled",
		ConferenceLink: nil,
		CreatedAt:      time.Now().UTC(),
	}

	got := toDomain(m)

	if got.ConferenceLink != nil {
		t.Errorf("ConferenceLink: got %v, want nil", got.ConferenceLink)
	}
	if got.Status != domainBooking.StatusCancelled {
		t.Errorf("Status: got %v, want %v", got.Status, domainBooking.StatusCancelled)
	}
}

func TestToDomainList(t *testing.T) {
	models := []bookingModel{
		{ID: uuid.New(), SlotID: uuid.New(), UserID: uuid.New(), Status: "active", CreatedAt: time.Now().UTC()},
		{ID: uuid.New(), SlotID: uuid.New(), UserID: uuid.New(), Status: "cancelled", CreatedAt: time.Now().UTC()},
	}

	got := toDomainList(models)

	if len(got) != 2 {
		t.Fatalf("len: got %d, want 2", len(got))
	}
	if got[0].ID != models[0].ID {
		t.Errorf("[0].ID: got %v, want %v", got[0].ID, models[0].ID)
	}
	if got[1].ID != models[1].ID {
		t.Errorf("[1].ID: got %v, want %v", got[1].ID, models[1].ID)
	}
}

func TestToDomainList_Empty(t *testing.T) {
	got := toDomainList([]bookingModel{})
	if len(got) != 0 {
		t.Fatalf("len: got %d, want 0", len(got))
	}
}
