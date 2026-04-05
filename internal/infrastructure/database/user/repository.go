package user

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
	domainUser "github.com/wurlinney/test-backend-wurlinney/internal/domain/user"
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

// Upsert создаёт пользователя или возвращает существующего (для dummyLogin).
func (r *Repository) Upsert(ctx context.Context, user domainUser.User) (domainUser.User, error) {
	existing, err := r.GetByID(ctx, user.ID)
	if err == nil {
		return existing, nil
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return domainUser.User{}, fmt.Errorf("user repo: upsert check: %w", err)
	}

	const query = `
		INSERT INTO users (id, email, password, role, created_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, email, password, role, created_at`

	start := time.Now()
	var m userModel
	err = r.getter.DefaultTrOrDB(ctx, r.db).QueryRowxContext(
		ctx, query,
		user.ID, user.Email, user.Password, user.Role, user.CreatedAt,
	).StructScan(&m)
	if err != nil {
		return domainUser.User{}, fmt.Errorf("user repo: upsert insert: %w", err)
	}

	r.log.DebugContext(ctx, "sql query",
		"op", "user.Upsert",
		"user_id", user.ID,
		"duration_ms", time.Since(start).Milliseconds(),
	)
	return toDomain(m), nil
}

// Create создаёт нового пользователя (для /register).
func (r *Repository) Create(ctx context.Context, user domainUser.User) (domainUser.User, error) {
	const query = `
		INSERT INTO users (id, email, password, role, created_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, email, password, role, created_at`

	start := time.Now()
	var m userModel
	err := r.getter.DefaultTrOrDB(ctx, r.db).QueryRowxContext(
		ctx, query,
		user.ID, user.Email, user.Password, user.Role, user.CreatedAt,
	).StructScan(&m)
	if err != nil {
		if database.IsUniqueViolation(err) {
			return domainUser.User{}, fmt.Errorf("user repo: create: %w", domain.ErrEmailTaken)
		}
		return domainUser.User{}, fmt.Errorf("user repo: create: %w", err)
	}

	r.log.DebugContext(ctx, "sql query",
		"op", "user.Create",
		"user_id", user.ID,
		"duration_ms", time.Since(start).Milliseconds(),
	)
	return toDomain(m), nil
}

func (r *Repository) GetByEmail(ctx context.Context, email string) (domainUser.User, error) {
	const query = `SELECT id, email, password, role, created_at FROM users WHERE email = $1`

	var m userModel
	err := r.getter.DefaultTrOrDB(ctx, r.db).QueryRowxContext(ctx, query, email).StructScan(&m)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domainUser.User{}, fmt.Errorf("user repo: get by email: %w", domain.ErrNotFound)
		}
		return domainUser.User{}, fmt.Errorf("user repo: get by email: %w", err)
	}

	return toDomain(m), nil
}

func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (domainUser.User, error) {
	const query = `SELECT id, email, password, role, created_at FROM users WHERE id = $1`

	var m userModel
	err := r.getter.DefaultTrOrDB(ctx, r.db).QueryRowxContext(ctx, query, id).StructScan(&m)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domainUser.User{}, fmt.Errorf("user repo: get by id: %w", domain.ErrNotFound)
		}
		return domainUser.User{}, fmt.Errorf("user repo: get by id: %w", err)
	}

	return toDomain(m), nil
}
