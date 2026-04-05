package room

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
	domainRoom "github.com/wurlinney/test-backend-wurlinney/internal/domain/room"
	"github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/database"
)

// Repository реализует доступ к таблице rooms.
type Repository struct {
	db     *sqlx.DB
	getter *trmsqlx.CtxGetter
	log    database.Logger
}

func New(db *sqlx.DB, getter *trmsqlx.CtxGetter, log database.Logger) *Repository {
	return &Repository{db: db, getter: getter, log: log}
}

func (r *Repository) Create(ctx context.Context, room domainRoom.Room) (domainRoom.Room, error) {
	const query = `
		INSERT INTO rooms (id, name, description, capacity, created_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, name, description, capacity, created_at`

	start := time.Now()
	var m roomModel
	err := r.getter.DefaultTrOrDB(ctx, r.db).QueryRowxContext(
		ctx, query,
		room.ID, room.Name, room.Description, room.Capacity, room.CreatedAt,
	).StructScan(&m)
	if err != nil {
		return domainRoom.Room{}, fmt.Errorf("room repo: create: %w", err)
	}

	r.log.DebugContext(ctx, "sql query",
		"op", "room.Create",
		"room_id", room.ID,
		"duration_ms", time.Since(start).Milliseconds(),
	)
	return toDomain(m), nil
}

func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (domainRoom.Room, error) {
	const query = `SELECT id, name, description, capacity, created_at FROM rooms WHERE id = $1`

	var m roomModel
	err := r.getter.DefaultTrOrDB(ctx, r.db).QueryRowxContext(ctx, query, id).StructScan(&m)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domainRoom.Room{}, fmt.Errorf("room repo: get by id: %w", domain.ErrNotFound)
		}
		return domainRoom.Room{}, fmt.Errorf("room repo: get by id: %w", err)
	}

	return toDomain(m), nil
}

func (r *Repository) List(ctx context.Context) ([]domainRoom.Room, error) {
	const query = `SELECT id, name, description, capacity, created_at FROM rooms ORDER BY created_at`

	start := time.Now()
	var models []roomModel
	err := r.getter.DefaultTrOrDB(ctx, r.db).SelectContext(ctx, &models, query)
	if err != nil {
		return nil, fmt.Errorf("room repo: list: %w", err)
	}

	r.log.DebugContext(ctx, "sql query",
		"op", "room.List",
		"rows", len(models),
		"duration_ms", time.Since(start).Milliseconds(),
	)
	return toDomainList(models), nil
}
