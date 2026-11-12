package database

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

//go:embed seed.sql
var seed string

const memoryFile = ":memory:"

func Open(ctx context.Context, file string) (*sql.DB, error) {
	if file != memoryFile {
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return nil, fmt.Errorf("create database directory: %w", err)
		}
	}
	dsn := "file:" + file + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	db.SetMaxOpenConns(1)
	if _, err := db.ExecContext(ctx, schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}
	var projects int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM projects").Scan(&projects); err != nil {
		db.Close()
		return nil, fmt.Errorf("count projects: %w", err)
	}
	if projects == 0 {
		if err := Seed(ctx, db); err != nil {
			db.Close()
			return nil, err
		}
	}
	return db, nil
}

func Seed(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin seed: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "DELETE FROM comments; DELETE FROM versions; DELETE FROM projects;"); err != nil {
		return fmt.Errorf("clear data: %w", err)
	}
	if _, err := tx.ExecContext(ctx, seed); err != nil {
		return fmt.Errorf("insert seed: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit seed: %w", err)
	}
	return nil
}
