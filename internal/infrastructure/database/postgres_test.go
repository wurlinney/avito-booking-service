package database

import (
	"testing"

	"github.com/wurlinney/test-backend-wurlinney/internal/config"
)

func TestBuildDSN(t *testing.T) {
	cfg := config.DatabaseConfig{
		Host:     "localhost",
		Port:     5432,
		User:     "booking",
		Password: "secret",
		DBName:   "booking_db",
		SSLMode:  "disable",
	}

	got := buildDSN(cfg)
	want := "postgres://booking:secret@localhost:5432/booking_db?sslmode=disable"

	if got != want {
		t.Errorf("buildDSN: got %q, want %q", got, want)
	}
}

func TestBuildDSN_SpecialCharsInPassword(t *testing.T) {
	cfg := config.DatabaseConfig{
		Host:     "db.example.com",
		Port:     5433,
		User:     "admin",
		Password: "p@ss w0rd!",
		DBName:   "mydb",
		SSLMode:  "require",
	}

	got := buildDSN(cfg)

	if got == "" {
		t.Fatal("buildDSN returned empty string")
	}
	if !contains(got, "db.example.com:5433") {
		t.Errorf("buildDSN missing host:port, got %q", got)
	}
	if !contains(got, "sslmode=require") {
		t.Errorf("buildDSN missing sslmode, got %q", got)
	}
}

func TestDSN(t *testing.T) {
	cfg := config.DatabaseConfig{
		Host:     "localhost",
		Port:     5432,
		User:     "booking",
		Password: "secret",
		DBName:   "booking_db",
		SSLMode:  "disable",
	}

	got := DSN(cfg)
	want := buildDSN(cfg)

	if got != want {
		t.Errorf("DSN != buildDSN: got %q, want %q", got, want)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchSubstring(s, substr)
}

func searchSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
