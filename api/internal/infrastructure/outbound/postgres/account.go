package postgres

import (
	"context"
	"errors"
	"fmt"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/database"

	"github.com/jackc/pgx/v5"
)

type AccountRepository struct {
	db *database.DB
}

func NewAccountRepository(db *database.DB) *AccountRepository {
	return &AccountRepository{db: db}
}

func (r *AccountRepository) Find(ctx context.Context, id int64) (domain.Account, error) {
	var account domain.Account
	err := r.db.Conn(ctx).QueryRow(ctx, `
		SELECT id, name, email, created_at, updated_at FROM account WHERE id = $1`, id).
		Scan(&account.ID, &account.Name, &account.Email, &account.CreatedAt, &account.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Account{}, domain.ErrAccountNotFound
	}
	if err != nil {
		return domain.Account{}, fmt.Errorf("find account %d: %w", id, err)
	}
	return account, nil
}

func (r *AccountRepository) FindCredentialsByEmail(ctx context.Context, email string) (domain.AccountCredentials, error) {
	var credentials domain.AccountCredentials
	err := r.db.Conn(ctx).QueryRow(ctx, `
		SELECT id, password_hash FROM account WHERE lower(email) = lower($1)`, email).
		Scan(&credentials.ID, &credentials.PasswordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.AccountCredentials{}, domain.ErrAccountNotFound
	}
	if err != nil {
		return domain.AccountCredentials{}, fmt.Errorf("find account credentials: %w", err)
	}
	return credentials, nil
}

func (r *AccountRepository) Create(ctx context.Context, profile domain.AccountProfile, passwordHash string) (domain.Account, error) {
	var account domain.Account
	err := r.db.Conn(ctx).QueryRow(ctx, `
		INSERT INTO account (name, email, password_hash) VALUES ($1, $2, $3)
		RETURNING id, name, email, created_at, updated_at`, profile.Name, profile.Email, passwordHash).
		Scan(&account.ID, &account.Name, &account.Email, &account.CreatedAt, &account.UpdatedAt)
	if database.IsUniqueViolation(err) {
		return domain.Account{}, domain.ErrEmailTaken
	}
	if err != nil {
		return domain.Account{}, fmt.Errorf("create account: %w", err)
	}
	return account, nil
}
