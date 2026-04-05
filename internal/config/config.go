package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

const (
	MinServerTimeout = 1
	MinServerSize    = 1024

	MinDatabasePort    = 1
	MaxDatabasePort    = 65535
	MinDatabaseTimeout = 1
)

// Config - корневая конфигурация приложения.
type Config struct {
	Server   ServerConfig   `envPrefix:"SERVER_"`
	Database DatabaseConfig `envPrefix:"DB_"`
	JWT      JWTConfig      `envPrefix:"JWT_"`
	Logger   LoggerConfig   `envPrefix:"LOG_"`
}

// ServerConfig - конфигурация HTTP-сервера.
type ServerConfig struct {
	Host            string `env:"HOST" envDefault:""`
	Port            string `env:"PORT" envDefault:"8080"`
	ReadTimeout     int    `env:"READ_TIMEOUT" envDefault:"15"`
	WriteTimeout    int    `env:"WRITE_TIMEOUT" envDefault:"15"`
	IdleTimeout     int    `env:"IDLE_TIMEOUT" envDefault:"60"`
	ShutdownTimeout int    `env:"SHUTDOWN_TIMEOUT" envDefault:"10"`
	MaxHeaderBytes  int    `env:"MAX_HEADER_BYTES" envDefault:"1048576"`
	MaxBodySize     int    `env:"MAX_BODY_SIZE" envDefault:"10485760"`
}

// DatabaseConfig - конфигурация подключения к PostgreSQL.
type DatabaseConfig struct {
	Host            string `env:"HOST" envDefault:"localhost"`
	Port            int    `env:"PORT" envDefault:"5432"`
	User            string `env:"USER" envDefault:"booking"`
	Password        string `env:"PASSWORD" envDefault:"booking_secret"`
	DBName          string `env:"NAME" envDefault:"booking_db"`
	SSLMode         string `env:"SSLMODE" envDefault:"disable"`
	MigrationsPath  string `env:"MIGRATIONS_PATH" envDefault:"migrations"`
	MaxOpenConns    int    `env:"MAX_OPEN_CONNS" envDefault:"50"`
	MaxIdleConns    int    `env:"MAX_IDLE_CONNS" envDefault:"10"`
	ConnMaxLifetime int    `env:"CONN_MAX_LIFETIME" envDefault:"5"`
	PingTimeout     int    `env:"PING_TIMEOUT" envDefault:"5"`
}

// JWTConfig - конфигурация JWT-аутентификации.
type JWTConfig struct {
	Secret string `env:"SECRET" envDefault:"take-me-to-avito-please-i-am-good"`
}

// LoggerConfig - конфигурация логгера.
type LoggerConfig struct {
	Level  string `env:"LEVEL" envDefault:"info"`
	Format string `env:"FORMAT" envDefault:"json"`
}

// Load читает переменные окружения и возвращает валидированный Config.
func Load() (*Config, error) {
	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("config parse: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("config validation: %w", err)
	}

	return cfg, nil
}

// Validate проверяет корректность конфигурации.
func (c *Config) Validate() error {
	if err := c.validateServer(); err != nil {
		return err
	}
	if err := c.validateDatabase(); err != nil {
		return err
	}
	return c.validateLogger()
}

func (c *Config) validateServer() error {
	if c.Server.Port == "" {
		return fmt.Errorf("server port is required")
	}
	if c.Server.ReadTimeout < MinServerTimeout {
		return fmt.Errorf("server read_timeout must be at least %d second", MinServerTimeout)
	}
	if c.Server.WriteTimeout < MinServerTimeout {
		return fmt.Errorf("server write_timeout must be at least %d second", MinServerTimeout)
	}
	if c.Server.IdleTimeout < MinServerTimeout {
		return fmt.Errorf("server idle_timeout must be at least %d second", MinServerTimeout)
	}
	if c.Server.ShutdownTimeout < MinServerTimeout {
		return fmt.Errorf("server shutdown_timeout must be at least %d second", MinServerTimeout)
	}
	if c.Server.MaxHeaderBytes < MinServerSize {
		return fmt.Errorf("server max_header_bytes must be at least %d bytes", MinServerSize)
	}
	if c.Server.MaxBodySize < MinServerSize {
		return fmt.Errorf("server max_body_size must be at least %d bytes", MinServerSize)
	}
	return nil
}

func (c *Config) validateDatabase() error {
	if c.Database.Host == "" {
		return fmt.Errorf("database host is required")
	}
	if c.Database.Port < MinDatabasePort || c.Database.Port > MaxDatabasePort {
		return fmt.Errorf("database port must be between %d and %d", MinDatabasePort, MaxDatabasePort)
	}
	if c.Database.User == "" {
		return fmt.Errorf("database user is required")
	}
	if c.Database.DBName == "" {
		return fmt.Errorf("database name is required")
	}
	if c.Database.MaxOpenConns < MinDatabaseTimeout {
		return fmt.Errorf("database max_open_conns must be at least %d", MinDatabaseTimeout)
	}
	if c.Database.MaxIdleConns < MinDatabaseTimeout {
		return fmt.Errorf("database max_idle_conns must be at least %d", MinDatabaseTimeout)
	}
	if c.Database.MaxIdleConns > c.Database.MaxOpenConns {
		return fmt.Errorf("database max_idle_conns cannot be greater than max_open_conns")
	}
	if c.Database.ConnMaxLifetime < MinDatabaseTimeout {
		return fmt.Errorf("database conn_max_lifetime must be at least %d minute", MinDatabaseTimeout)
	}
	if c.Database.PingTimeout < MinDatabaseTimeout {
		return fmt.Errorf("database ping_timeout must be at least %d second", MinDatabaseTimeout)
	}
	return nil
}

func (c *Config) validateLogger() error {
	validLevels := map[string]bool{"debug": true, "info": true, "warn": true, "error": true}
	if !validLevels[c.Logger.Level] {
		return fmt.Errorf("invalid log level: %s (must be debug, info, warn, or error)", c.Logger.Level)
	}
	validFormats := map[string]bool{"json": true, "text": true}
	if !validFormats[c.Logger.Format] {
		return fmt.Errorf("invalid log format: %s (must be json or text)", c.Logger.Format)
	}
	return nil
}
