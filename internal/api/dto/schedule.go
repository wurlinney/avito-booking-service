package dto

import (
	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/schedule"
)

type ScheduleDTO struct {
	ID         uuid.UUID `json:"id"`
	RoomID     uuid.UUID `json:"roomId"`
	DaysOfWeek []int     `json:"daysOfWeek"`
	StartTime  string    `json:"startTime"`
	EndTime    string    `json:"endTime"`
}

func ScheduleToDTO(s schedule.Schedule) ScheduleDTO {
	days := make([]int, len(s.DaysOfWeek))
	for i, d := range s.DaysOfWeek {
		days[i] = int(d)
	}
	return ScheduleDTO{
		ID:         s.ID,
		RoomID:     s.RoomID,
		DaysOfWeek: days,
		StartTime:  s.StartTime,
		EndTime:    s.EndTime,
	}
}
