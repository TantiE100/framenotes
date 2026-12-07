package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"framenotes/api/internal/platform/database"

	"github.com/jackc/pgx/v5"
)

type SessionRepository struct {
	db *database.DB
}

func NewSessionRepository(db *database.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

func (r *SessionRepository) Create(ctx context.Context, tokenHash []byte, accountID int64, expiresAt time.Time) error {
	_, err := r.db.Conn(ctx).Exec(ctx, `
		WITH expired AS (DELETE FROM session WHERE expires_at <= NOW())
		INSERT INTO session (token_hash, account_id, expires_at) VALUES ($1, $2, $3)`, tokenHash, accountID, expiresAt)
	if err != nil {
		return fmt.Errorf("create session: %w", err)
	}
	return nil
}

func (r *SessionRepository) Find(ctx context.Context, tokenHash []byte) (int64, bool, error) {
	var accountID int64
	err := r.db.Conn(ctx).QueryRow(ctx, `
		SELECT account_id FROM session
		WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > NOW()`, tokenHash).Scan(&accountID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("find session: %w", err)
	}
	return accountID, true, nil
}

func (r *SessionRepository) Revoke(ctx context.Context, tokenHash []byte) error {
	if _, err := r.db.Conn(ctx).Exec(ctx, `UPDATE session SET revoked_at = NOW() WHERE token_hash = $1 AND revoked_at IS NULL`, tokenHash); err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}
	return nil
}
