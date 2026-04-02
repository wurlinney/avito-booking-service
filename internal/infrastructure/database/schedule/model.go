package schedule

import (
	"github.com/google/uuid"
	"github.com/lib/pq"
)

type scheduleModel struct {
	ID         uuid.UUID     `db:"id"`
	RoomID     uuid.UUID     `db:"room_id"`
	DaysOfWeek pq.Int64Array `db:"days_of_week"`
	StartTime  string        `db:"start_time"` // TIME → "HH:MM:SS", обрезаем до "HH:MM"
	EndTime    string        `db:"end_time"`
}
