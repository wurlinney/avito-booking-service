package schedule

import domainSchedule "github.com/wurlinney/test-backend-wurlinney/internal/domain/schedule"

func toDomain(m scheduleModel) domainSchedule.Schedule {
	days := make([]domainSchedule.Weekday, len(m.DaysOfWeek))
	for i, d := range m.DaysOfWeek {
		days[i] = domainSchedule.Weekday(d)
	}

	return domainSchedule.Schedule{
		ID:         m.ID,
		RoomID:     m.RoomID,
		DaysOfWeek: days,
		StartTime:  trimSeconds(m.StartTime),
		EndTime:    trimSeconds(m.EndTime),
	}
}

// trimSeconds обрезает "HH:MM:SS" до "HH:MM".
func trimSeconds(t string) string {
	if len(t) >= 5 {
		return t[:5]
	}
	return t
}
