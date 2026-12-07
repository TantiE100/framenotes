package database

import (
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestUniqueViolationIsRecognizedThroughWrapping(t *testing.T) {
	wrap := func(code string) error { return fmt.Errorf("insert: %w", &pgconn.PgError{Code: code}) }
	if !IsUniqueViolation(wrap("23505")) || IsUniqueViolation(wrap("23503")) {
		t.Fatal("unique violation misclassified")
	}
	if IsUniqueViolation(errors.New("plain")) || IsUniqueViolation(nil) {
		t.Fatal("non-postgres errors must not match")
	}
}
