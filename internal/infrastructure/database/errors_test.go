package database

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestIsUniqueViolation_True(t *testing.T) {
	pgErr := &pgconn.PgError{Code: "23505"}
	if !IsUniqueViolation(pgErr) {
		t.Error("expected true for unique violation code 23505")
	}
}

func TestIsUniqueViolation_OtherPgError(t *testing.T) {
	pgErr := &pgconn.PgError{Code: "23503"} // foreign key violation
	if IsUniqueViolation(pgErr) {
		t.Error("expected false for non-unique-violation PgError")
	}
}

func TestIsUniqueViolation_NonPgError(t *testing.T) {
	err := errors.New("some other error")
	if IsUniqueViolation(err) {
		t.Error("expected false for non-PgError")
	}
}

func TestIsUniqueViolation_Nil(t *testing.T) {
	if IsUniqueViolation(nil) {
		t.Error("expected false for nil error")
	}
}

func TestIsUniqueViolation_Wrapped(t *testing.T) {
	pgErr := &pgconn.PgError{Code: "23505"}
	wrapped := errors.Join(errors.New("wrapper"), pgErr)
	if !IsUniqueViolation(wrapped) {
		t.Error("expected true for wrapped unique violation")
	}
}
