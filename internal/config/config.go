package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	PostgresHost     string `env:"POSTGRES_HOST" envDefault:"localhost"`
	PostgresPort     string `env:"POSTGRES_PORT" envDefault:"5432"`
	PostgresUser     string `env:"POSTGRES_USER" envDefault:"booking"`
	PostgresPassword string `env:"POSTGRES_PASSWORD" envDefault:"booking_secret"`
	PostgresDB       string `env:"POSTGRES_DB" envDefault:"booking_db"`
	JWTSecret        string `env:"JWT_SECRET" envDefault:"super-secret-jwt-key-for-testing"`
	ServerPort       string `env:"SERVER_PORT" envDefault:"8080"`
}

func (c Config) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		c.PostgresUser, c.PostgresPassword,
		c.PostgresHost, c.PostgresPort,
		c.PostgresDB,
	)
}

func Load() (Config, error) {
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return Config{}, fmt.Errorf("config parse: %w", err)
	}
	return cfg, nil
}
