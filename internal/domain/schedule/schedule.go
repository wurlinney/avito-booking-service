package schedule

import "github.com/google/uuid"

type Weekday int

const (
	Monday Weekday = iota + 1
	Tuesday
	Wednesday
	Thursday
	Friday
	Saturday
	Sunday
)

func (w Weekday) IsValid() bool {
	return w >= Monday && w <= Sunday
}

// Schedule - правило доступности переговорки. Создаётся один раз, изменению не подлежит.
// На основе расписания система генерирует 30-минутные слоты для бронирования.
type Schedule struct {
	ID         uuid.UUID
	RoomID     uuid.UUID
	DaysOfWeek []Weekday
	StartTime  string // формат "HH:MM", интерпретируется как UTC
	EndTime    string
}
