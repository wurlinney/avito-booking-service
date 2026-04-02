package booking

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	trmsqlx "github.com/avito-tech/go-transaction-manager/drivers/sqlx/v2"

	"github.com/Alina/test-backend-wurlinney/internal/domain"
	domainBooking "github.com/Alina/test-backend-wurlinney/internal/domain/booking"
	"github.com/Alina/test-backend-wurlinney/internal/infrastructure/database"
)

type Repository struct {
	db     *sqlx.DB
	getter *trmsqlx.CtxGetter
}

func New(db *sqlx.DB, getter *trmsqlx.CtxGetter) *Repository {
	return &Repository{db: db, getter: getter}
}

func (r *Repository) Create(ctx context.Context, b domainBooking.Booking) (domainBooking.Booking, error) {
	const query = `
		INSERT INTO bookings (id, slot_id, user_id, status, conference_link, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, slot_id, user_id, status, conference_link, created_at`

	var m bookingModel
	err := r.getter.DefaultTrOrDB(ctx, r.db).QueryRowxContext(
		ctx, query,
		b.ID, b.SlotID, b.UserID, b.Status, b.ConferenceLink, b.CreatedAt,
	).StructScan(&m)
	if err != nil {
		if database.IsUniqueViolation(err) {
			return domainBooking.Booking{}, fmt.Errorf("booking repo: create: %w", domain.ErrSlotAlreadyBooked)
		}
		return domainBooking.Booking{}, fmt.Errorf("booking repo: create: %w", err)
	}

	return toDomain(m), nil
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

// Cancel устанавливает статус cancelled. Идемпотентно - если уже cancelled, просто возвращает текущее состояние.
func (r *Repository) Cancel(ctx context.Context, id uuid.UUID) (domainBooking.Booking, error) {
	const query = `
		UPDATE bookings SET status = 'cancelled'
		WHERE id = $1
		RETURNING id, slot_id, user_id, status, conference_link, created_at`

	var m bookingModel
	err := r.getter.DefaultTrOrDB(ctx, r.db).QueryRowxContext(ctx, query, id).StructScan(&m)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domainBooking.Booking{}, fmt.Errorf("booking repo: cancel: %w", domain.ErrNotFound)
		}
		return domainBooking.Booking{}, fmt.Errorf("booking repo: cancel: %w", err)
	}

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

	var rows []row
	err := r.getter.DefaultTrOrDB(ctx, r.db).SelectContext(ctx, &rows, query, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("booking repo: list: %w", err)
	}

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
		WHERE b.user_id = $1 AND s.start_time >= now()
		ORDER BY s.start_time`

	var models []bookingModel
	err := r.getter.DefaultTrOrDB(ctx, r.db).SelectContext(ctx, &models, query, userID)
	if err != nil {
		return nil, fmt.Errorf("booking repo: list by user: %w", err)
	}

	return toDomainList(models), nil
}
