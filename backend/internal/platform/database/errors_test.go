package database

import (
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestIsUniqueViolation(t *testing.T) {
	if !IsUniqueViolation(fmt.Errorf("wrapped: %w", &pgconn.PgError{Code: UniqueViolationCode})) {
		t.Fatal("expected a wrapped unique violation to be recognized")
	}
	if IsUniqueViolation(&pgconn.PgError{Code: "23503"}) {
		t.Fatal("expected a foreign key violation not to be recognized as unique")
	}
}
