package room

import "github.com/wurlinney/test-backend-wurlinney/internal/domain/room"

func toDomain(m roomModel) room.Room {
	return room.Room{
		ID:          m.ID,
		Name:        m.Name,
		Description: m.Description,
		Capacity:    m.Capacity,
		CreatedAt:   m.CreatedAt,
	}
}

func toDomainList(models []roomModel) []room.Room {
	rooms := make([]room.Room, len(models))
	for i, m := range models {
		rooms[i] = toDomain(m)
	}
	return rooms
}
