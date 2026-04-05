package slot

import domainSlot "github.com/wurlinney/test-backend-wurlinney/internal/domain/slot"

func toDomain(m slotModel) domainSlot.Slot {
	return domainSlot.Slot{
		ID:     m.ID,
		RoomID: m.RoomID,
		Start:  m.StartTime,
		End:    m.EndTime,
	}
}

func toDomainList(models []slotModel) []domainSlot.Slot {
	slots := make([]domainSlot.Slot, len(models))
	for i, m := range models {
		slots[i] = toDomain(m)
	}
	return slots
}
