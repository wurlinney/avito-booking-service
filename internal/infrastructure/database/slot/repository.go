package slot

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	trmsqlx "github.com/avito-tech/go-transaction-manager/drivers/sqlx/v2"

	"github.com/Alina/test-backend-wurlinney/internal/domain"
	domainSlot "github.com/Alina/test-backend-wurlinney/internal/domain/slot"
)

type Repository struct {
	db     *sqlx.DB
	getter *trmsqlx.CtxGetter
}

func New(db *sqlx.DB, getter *trmsqlx.CtxGetter) *Repository {
	return &Repository{db: db, getter: getter}
}

// BulkUpsert вставляет слоты пакетно. Существующие слоты игнорируются (ON CONFLICT DO NOTHING).
func (r *Repository) BulkUpsert(ctx context.Context, slots []domainSlot.Slot) error {
	if len(slots) == 0 {
		return nil
	}

	rows := make([]slotModel, len(slots))
	for i, s := range slots {
		rows[i] = slotModel{
			ID:        s.ID,
			RoomID:    s.RoomID,
			StartTime: s.Start,
			EndTime:   s.End,
		}
	}

	const query = `
		INSERT INTO slots (id, room_id, start_time, end_time)
		VALUES (:id, :room_id, :start_time, :end_time)
		ON CONFLICT (room_id, start_time) DO NOTHING`

	_, err := sqlx.NamedExecContext(ctx, r.getter.DefaultTrOrDB(ctx, r.db), query, rows)
	if err != nil {
		return fmt.Errorf("slot repo: bulk upsert: %w", err)
	}

	return nil
}

// ListAvailable возвращает слоты комнаты на указанную дату, у которых нет активной брони.
func (r *Repository) ListAvailable(ctx context.Context, roomID uuid.UUID, date time.Time) ([]domainSlot.Slot, error) {
	dayStart := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	dayEnd := dayStart.Add(24 * time.Hour)

	const query = `
		SELECT s.id, s.room_id, s.start_time, s.end_time
		FROM slots s
		WHERE s.room_id = $1
		  AND s.start_time >= $2
		  AND s.start_time < $3
		  AND NOT EXISTS (
		      SELECT 1 FROM bookings b
		      WHERE b.slot_id = s.id AND b.status = 'active'
		  )
		ORDER BY s.start_time`

	var models []slotModel
	err := r.getter.DefaultTrOrDB(ctx, r.db).SelectContext(ctx, &models, query, roomID, dayStart, dayEnd)
	if err != nil {
		return nil, fmt.Errorf("slot repo: list available: %w", err)
	}

	return toDomainList(models), nil
}

func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (domainSlot.Slot, error) {
	const query = `SELECT id, room_id, start_time, end_time FROM slots WHERE id = $1`

	var m slotModel
	err := r.getter.DefaultTrOrDB(ctx, r.db).QueryRowxContext(ctx, query, id).StructScan(&m)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domainSlot.Slot{}, fmt.Errorf("slot repo: get by id: %w", domain.ErrNotFound)
		}
		return domainSlot.Slot{}, fmt.Errorf("slot repo: get by id: %w", err)
	}

	return toDomain(m), nil
}
