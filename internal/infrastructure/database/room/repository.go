package room

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	trmsqlx "github.com/avito-tech/go-transaction-manager/drivers/sqlx/v2"

	"github.com/Alina/test-backend-wurlinney/internal/domain"
	domainRoom "github.com/Alina/test-backend-wurlinney/internal/domain/room"
)

// Repository реализует доступ к таблице rooms.
type Repository struct {
	db     *sqlx.DB
	getter *trmsqlx.CtxGetter
}

func New(db *sqlx.DB, getter *trmsqlx.CtxGetter) *Repository {
	return &Repository{db: db, getter: getter}
}

func (r *Repository) Create(ctx context.Context, room domainRoom.Room) (domainRoom.Room, error) {
	const query = `
		INSERT INTO rooms (id, name, description, capacity, created_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, name, description, capacity, created_at`

	var m roomModel
	err := r.getter.DefaultTrOrDB(ctx, r.db).QueryRowxContext(
		ctx, query,
		room.ID, room.Name, room.Description, room.Capacity, room.CreatedAt,
	).StructScan(&m)
	if err != nil {
		return domainRoom.Room{}, fmt.Errorf("room repo: create: %w", err)
	}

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

	var models []roomModel
	err := r.getter.DefaultTrOrDB(ctx, r.db).SelectContext(ctx, &models, query)
	if err != nil {
		return nil, fmt.Errorf("room repo: list: %w", err)
	}

	return toDomainList(models), nil
}
