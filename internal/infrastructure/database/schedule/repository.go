package schedule

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"

	trmsqlx "github.com/avito-tech/go-transaction-manager/drivers/sqlx/v2"

	"github.com/Alina/test-backend-wurlinney/internal/domain"
	domainSchedule "github.com/Alina/test-backend-wurlinney/internal/domain/schedule"
	"github.com/Alina/test-backend-wurlinney/internal/infrastructure/database"
)

type Repository struct {
	db     *sqlx.DB
	getter *trmsqlx.CtxGetter
}

func New(db *sqlx.DB, getter *trmsqlx.CtxGetter) *Repository {
	return &Repository{db: db, getter: getter}
}

func (r *Repository) Create(ctx context.Context, s domainSchedule.Schedule) (domainSchedule.Schedule, error) {
	days := make(pq.Int64Array, len(s.DaysOfWeek))
	for i, d := range s.DaysOfWeek {
		days[i] = int64(d)
	}

	const query = `
		INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, room_id, days_of_week, start_time, end_time`

	var m scheduleModel
	err := r.getter.DefaultTrOrDB(ctx, r.db).QueryRowxContext(
		ctx, query,
		s.ID, s.RoomID, days, s.StartTime, s.EndTime,
	).StructScan(&m)
	if err != nil {
		if database.IsUniqueViolation(err) {
			return domainSchedule.Schedule{}, fmt.Errorf("schedule repo: create: %w", domain.ErrScheduleExists)
		}
		return domainSchedule.Schedule{}, fmt.Errorf("schedule repo: create: %w", err)
	}

	return toDomain(m), nil
}

func (r *Repository) GetByRoomID(ctx context.Context, roomID uuid.UUID) (domainSchedule.Schedule, error) {
	const query = `
		SELECT id, room_id, days_of_week, start_time, end_time
		FROM schedules WHERE room_id = $1`

	var m scheduleModel
	err := r.getter.DefaultTrOrDB(ctx, r.db).QueryRowxContext(ctx, query, roomID).StructScan(&m)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domainSchedule.Schedule{}, fmt.Errorf("schedule repo: get by room id: %w", domain.ErrNotFound)
		}
		return domainSchedule.Schedule{}, fmt.Errorf("schedule repo: get by room id: %w", err)
	}

	return toDomain(m), nil
}
