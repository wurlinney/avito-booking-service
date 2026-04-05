package database

import (
	"fmt"
	"net/url"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/wurlinney/test-backend-wurlinney/internal/config"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// NewPostgres создаёт пул соединений к PostgreSQL через sqlx + pgx.
func NewPostgres(cfg config.DatabaseConfig) (*sqlx.DB, error) {
	dsn := buildDSN(cfg)

	db, err := sqlx.Connect("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("database connect: %w", err)
	}

	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Minute)

	return db, nil
}

// buildDSN формирует connection string из конфигурации.
func buildDSN(cfg config.DatabaseConfig) string {
	u := &url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(cfg.User, cfg.Password),
		Host:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Path:     cfg.DBName,
		RawQuery: "sslmode=" + cfg.SSLMode,
	}
	return u.String()
}

// DSN возвращает строку подключения для внешних нужд (миграции и т.д.).
func DSN(cfg config.DatabaseConfig) string {
	return buildDSN(cfg)
}
