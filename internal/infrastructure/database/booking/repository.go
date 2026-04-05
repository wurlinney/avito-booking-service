package booking

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	trmsqlx "github.com/avito-tech/go-transaction-manager/drivers/sqlx/v2"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain"
	domainBooking "github.com/wurlinney/test-backend-wurlinney/internal/domain/booking"
	"github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/database"
)

type Repository struct {
	db     *sqlx.DB
	getter *trmsqlx.CtxGetter
	log    database.Logger
}

func New(db *sqlx.DB, getter *trmsqlx.CtxGetter, log database.Logger) *Repository {
	return &Repository{db: db, getter: getter, log: log}
}

// CreateAtomic проверяет слот (существует + не в прошлом) и создает бронь одним запросом.
func (r *Repository) CreateAtomic(ctx context.Context, b domainBooking.Booking) (domainBooking.Booking, error) {
	const query = `
		WITH target_slot AS (
			SELECT id, start_time
			FROM slots
			WHERE id = $2
		)
		INSERT INTO bookings (id, slot_id, user_id, status, conference_link, created_at)
		SELECT $1, $2, $3, $4, $5, $6
		FROM target_slot
		WHERE start_time >= now()
		RETURNING id, slot_id, user_id, status, conference_link, created_at`

	start := time.Now()
	var m bookingModel
	err := r.getter.DefaultTrOrDB(ctx, r.db).QueryRowxContext(
		ctx, query,
		b.ID, b.SlotID, b.UserID, b.Status, b.ConferenceLink, b.CreatedAt,
	).StructScan(&m)
	if err != nil {
		if database.IsUniqueViolation(err) {
			return domainBooking.Booking{}, fmt.Errorf("booking repo: create: %w", domain.ErrSlotAlreadyBooked)
		}
		if errors.Is(err, sql.ErrNoRows) {
			return domainBooking.Booking{}, r.diagnoseCreateFailure(ctx, b.SlotID)
		}
		return domainBooking.Booking{}, fmt.Errorf("booking repo: create: %w", err)
	}

	r.log.DebugContext(ctx, "sql query",
		"op", "booking.CreateAtomic",
		"booking_id", b.ID,
		"slot_id", b.SlotID,
		"duration_ms", time.Since(start).Milliseconds(),
	)
	return toDomain(m), nil
}

// diagnoseCreateFailure определяет причину: слот не найден или слот в прошлом.
func (r *Repository) diagnoseCreateFailure(ctx context.Context, slotID uuid.UUID) error {
	const query = `SELECT start_time FROM slots WHERE id = $1`
	var startTime sql.NullTime
	err := r.getter.DefaultTrOrDB(ctx, r.db).QueryRowxContext(ctx, query, slotID).Scan(&startTime)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("booking repo: create: %w", domain.ErrNotFound)
		}
		return fmt.Errorf("booking repo: create: %w", err)
	}
	return fmt.Errorf("booking repo: create: %w", domain.ErrSlotInPast)
}

func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (domainBooking.Booking, error) {
	const query = `
		SELECT id, slot_id, user_id, status, conference_link, created_at
		FROM bookings WHERE id = $1`

	var m bookingModel
	err := r.getter.DefaultTrOrDB(ctx, r.db).QueryRowxContext(ctx, query, id).StructScan(&m)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domainBooking.Booking{}, fmt.Errorf("booking repo: get by id: %w", domain.ErrNotFound)
		}
		return domainBooking.Booking{}, fmt.Errorf("booking repo: get by id: %w", err)
	}
	return toDomain(m), nil
}

// Cancel устанавливает статус cancelled.
func (r *Repository) Cancel(ctx context.Context, id uuid.UUID) (domainBooking.Booking, error) {
	const query = `
		UPDATE bookings SET status = 'cancelled'
		WHERE id = $1
		RETURNING id, slot_id, user_id, status, conference_link, created_at`

	start := time.Now()
	var m bookingModel
	err := r.getter.DefaultTrOrDB(ctx, r.db).QueryRowxContext(ctx, query, id).StructScan(&m)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domainBooking.Booking{}, fmt.Errorf("booking repo: cancel: %w", domain.ErrNotFound)
		}
		return domainBooking.Booking{}, fmt.Errorf("booking repo: cancel: %w", err)
	}

	r.log.DebugContext(ctx, "sql query",
		"op", "booking.Cancel",
		"booking_id", id,
		"duration_ms", time.Since(start).Milliseconds(),
	)
	return toDomain(m), nil
}

// ListPaginated возвращает все брони с пагинацией (для админа).
func (r *Repository) ListPaginated(ctx context.Context, page, pageSize int) ([]domainBooking.Booking, int, error) {
	const query = `
		SELECT id, slot_id, user_id, status, conference_link, created_at,
		       COUNT(*) OVER() AS total
		FROM bookings
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2`

	offset := (page - 1) * pageSize

	type row struct {
		bookingModel
		Total int `db:"total"`
	}

	start := time.Now()
	var rows []row
	err := r.getter.DefaultTrOrDB(ctx, r.db).SelectContext(ctx, &rows, query, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("booking repo: list: %w", err)
	}

	r.log.DebugContext(ctx, "sql query",
		"op", "booking.ListPaginated",
		"page", page,
		"page_size", pageSize,
		"rows", len(rows),
		"duration_ms", time.Since(start).Milliseconds(),
	)

	if len(rows) == 0 {
		return []domainBooking.Booking{}, 0, nil
	}

	total := rows[0].Total
	models := make([]bookingModel, len(rows))
	for i, r := range rows {
		models[i] = r.bookingModel
	}

	return toDomainList(models), total, nil
}

// ListByUserFuture возвращает будущие брони пользователя (slot.start_time >= now).
func (r *Repository) ListByUserFuture(ctx context.Context, userID uuid.UUID) ([]domainBooking.Booking, error) {
	const query = `
		SELECT b.id, b.slot_id, b.user_id, b.status, b.conference_link, b.created_at
		FROM bookings b
		JOIN slots s ON s.id = b.slot_id
		WHERE b.user_id = $1 AND b.status = 'active' AND s.start_time >= now()
		ORDER BY s.start_time`

	start := time.Now()
	var models []bookingModel
	err := r.getter.DefaultTrOrDB(ctx, r.db).SelectContext(ctx, &models, query, userID)
	if err != nil {
		return nil, fmt.Errorf("booking repo: list by user: %w", err)
	}

	r.log.DebugContext(ctx, "sql query",
		"op", "booking.ListByUserFuture",
		"user_id", userID,
		"rows", len(models),
		"duration_ms", time.Since(start).Milliseconds(),
	)
	return toDomainList(models), nil
}
