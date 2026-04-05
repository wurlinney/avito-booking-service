package list_available_slots

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/schedule"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/slot"
)

// scheduleEntry - кэшированное расписание или факт его отсутствия.
type scheduleEntry struct {
	schedule schedule.Schedule
	found    bool
}

type UseCase struct {
	roomRepo     RoomRepository
	scheduleRepo ScheduleRepository
	slotRepo     SlotRepository

	scheduleCache sync.Map
}

func New(roomRepo RoomRepository, scheduleRepo ScheduleRepository, slotRepo SlotRepository) *UseCase {
	return &UseCase{roomRepo: roomRepo, scheduleRepo: scheduleRepo, slotRepo: slotRepo}
}

// Execute возвращает доступные для бронирования слоты переговорки на указанную дату.
func (uc *UseCase) Execute(ctx context.Context, roomID uuid.UUID, date time.Time) ([]slot.Slot, error) {
	entry, err := uc.getSchedule(ctx, roomID)
	if err != nil {
		return nil, fmt.Errorf("list available slots: get schedule: %w", err)
	}
	if !entry.found {
		if _, err := uc.roomRepo.GetByID(ctx, roomID); err != nil {
			return nil, fmt.Errorf("list available slots: %w", err)
		}
		return []slot.Slot{}, nil
	}
	sched := entry.schedule

	if !isDayInSchedule(date, sched.DaysOfWeek) {
		return []slot.Slot{}, nil
	}

	available, err := uc.slotRepo.ListAvailable(ctx, roomID, date)
	if err != nil {
		return nil, fmt.Errorf("list available slots: %w", err)
	}

	if len(available) == 0 {
		generated, err := generateSlots(roomID, date, sched)
		if err != nil {
			return nil, fmt.Errorf("list available slots: %w", err)
		}
		if err := uc.slotRepo.BulkUpsert(ctx, generated); err != nil {
			return nil, fmt.Errorf("list available slots: bulk upsert: %w", err)
		}
		available, err = uc.slotRepo.ListAvailable(ctx, roomID, date)
		if err != nil {
			return nil, fmt.Errorf("list available slots: %w", err)
		}
	}

	return available, nil
}

// getSchedule возвращает расписание из кэша или загружает из БД.
func (uc *UseCase) getSchedule(ctx context.Context, roomID uuid.UUID) (scheduleEntry, error) {
	if v, ok := uc.scheduleCache.Load(roomID); ok {
		return v.(scheduleEntry), nil
	}

	sched, err := uc.scheduleRepo.GetByRoomID(ctx, roomID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			entry := scheduleEntry{found: false}
			uc.scheduleCache.Store(roomID, entry)
			return entry, nil
		}
		return scheduleEntry{}, err
	}

	entry := scheduleEntry{schedule: sched, found: true}
	uc.scheduleCache.Store(roomID, entry)
	return entry, nil
}

// toISOWeekday конвертирует time.Weekday (Sunday=0) в ISO 8601 (Monday=1..Sunday=7).
func toISOWeekday(d time.Weekday) schedule.Weekday {
	if d == time.Sunday {
		return schedule.Sunday
	}
	return schedule.Weekday(d)
}

// isDayInSchedule проверяет, что день недели даты входит в расписание.
func isDayInSchedule(date time.Time, days []schedule.Weekday) bool {
	return slices.Contains(days, toISOWeekday(date.Weekday()))
}

// generateSlots нарезает 30-минутные слоты из расписания на указанную дату.
func generateSlots(roomID uuid.UUID, date time.Time, sched schedule.Schedule) ([]slot.Slot, error) {
	startH, startM, err := parseHHMM(sched.StartTime)
	if err != nil {
		return nil, fmt.Errorf("parse start time %q: %w", sched.StartTime, err)
	}
	endH, endM, err := parseHHMM(sched.EndTime)
	if err != nil {
		return nil, fmt.Errorf("parse end time %q: %w", sched.EndTime, err)
	}

	start := time.Date(date.Year(), date.Month(), date.Day(), startH, startM, 0, 0, time.UTC)
	end := time.Date(date.Year(), date.Month(), date.Day(), endH, endM, 0, 0, time.UTC)

	const slotDuration = 30 * time.Minute

	var slots []slot.Slot
	for t := start; t.Add(slotDuration).Compare(end) <= 0; t = t.Add(slotDuration) {
		slots = append(slots, slot.Slot{
			ID:     slot.GenerateID(roomID, t),
			RoomID: roomID,
			Start:  t,
			End:    t.Add(slotDuration),
		})
	}

	return slots, nil
}

// parseHHMM парсит строку "HH:MM" в часы и минуты.
func parseHHMM(s string) (int, int, error) {
	if len(s) != 5 || s[2] != ':' {
		return 0, 0, fmt.Errorf("invalid time format: %q", s)
	}
	h, err := strconv.Atoi(s[:2])
	if err != nil || h < 0 || h > 23 {
		return 0, 0, fmt.Errorf("invalid hours in %q", s)
	}
	m, err := strconv.Atoi(s[3:])
	if err != nil || m < 0 || m > 59 {
		return 0, 0, fmt.Errorf("invalid minutes in %q", s)
	}
	return h, m, nil
}
