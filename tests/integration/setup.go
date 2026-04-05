// Package integration содержит интеграционные тесты с реальной PostgreSQL через testcontainers.
package integration

import (
	"context"
	"fmt"
	"time"

	trmsqlx "github.com/avito-tech/go-transaction-manager/drivers/sqlx/v2"
	"github.com/avito-tech/go-transaction-manager/trm/v2/manager"
	"github.com/jmoiron/sqlx"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/database"

	_ "github.com/jackc/pgx/v5/stdlib"
)

const (
	testDBName   = "test_booking"
	testUser     = "test"
	testPassword = "test"
)

// testEnv хранит ресурсы тестового окружения.
type testEnv struct {
	DB        *sqlx.DB
	TxManager *manager.Manager
	CtxGetter *trmsqlx.CtxGetter
	container testcontainers.Container
}

// setupTestDB поднимает PostgreSQL в контейнере и применяет миграции.
func setupTestDB(ctx context.Context) (*testEnv, error) {
	pgContainer, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase(testDBName),
		postgres.WithUsername(testUser),
		postgres.WithPassword(testPassword),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("start postgres container: %w", err)
	}

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return nil, fmt.Errorf("get connection string: %w", err)
	}

	db, err := sqlx.Connect("pgx", connStr)
	if err != nil {
		return nil, fmt.Errorf("connect to test db: %w", err)
	}

	if err := database.RunMigrations(connStr, "../../migrations"); err != nil {
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	txManager := manager.Must(trmsqlx.NewDefaultFactory(db))
	ctxGetter := trmsqlx.DefaultCtxGetter

	return &testEnv{
		DB:        db,
		TxManager: txManager,
		CtxGetter: ctxGetter,
		container: pgContainer,
	}, nil
}

// teardown останавливает контейнер и закрывает соединение.
func (e *testEnv) teardown(ctx context.Context) {
	if e.DB != nil {
		_ = e.DB.Close()
	}
	if e.container != nil {
		_ = e.container.Terminate(ctx)
	}
}
