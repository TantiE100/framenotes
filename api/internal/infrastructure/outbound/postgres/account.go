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
		SELECT id, name, email, favorite_template_id, created_at, updated_at FROM account WHERE id = $1`, id).
		Scan(&account.ID, &account.Name, &account.Email, &account.FavoriteTemplateID, &account.CreatedAt, &account.UpdatedAt)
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
		RETURNING id, name, email, favorite_template_id, created_at, updated_at`, profile.Name, profile.Email, passwordHash).
		Scan(&account.ID, &account.Name, &account.Email, &account.FavoriteTemplateID, &account.CreatedAt, &account.UpdatedAt)
	if database.IsUniqueViolation(err) {
		return domain.Account{}, domain.ErrEmailTaken
	}
	if err != nil {
		return domain.Account{}, fmt.Errorf("create account: %w", err)
	}
	return account, nil
}

func (r *AccountRepository) SetFavoriteTemplate(ctx context.Context, accountID int64, templateID *int64) error {
	if _, err := r.db.Conn(ctx).Exec(ctx, `UPDATE account SET favorite_template_id = $2, updated_at = NOW() WHERE id = $1`, accountID, templateID); err != nil {
		return fmt.Errorf("set favorite template: %w", err)
	}
	return nil
}

func (r *AccountRepository) DeleteByEmail(ctx context.Context, email string) ([]string, error) {
	conn := r.db.Conn(ctx)
	rows, err := conn.Query(ctx, `
		SELECT path FROM asset WHERE account_id IN (SELECT id FROM account WHERE lower(email) = lower($1))
		UNION ALL SELECT path FROM upload WHERE account_id IN (SELECT id FROM account WHERE lower(email) = lower($1))
		UNION ALL SELECT d.path FROM dataset d JOIN presentation p ON p.id = d.presentation_id JOIN account a ON a.id = p.account_id WHERE lower(a.email) = lower($1)
		UNION ALL SELECT e.path FROM export e JOIN presentation p ON p.id = e.presentation_id JOIN account a ON a.id = p.account_id WHERE lower(a.email) = lower($1) AND e.path IS NOT NULL`, email)
	if err != nil {
		return nil, fmt.Errorf("list account files: %w", err)
	}
	paths, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("read account files: %w", err)
	}
	if _, err := conn.Exec(ctx, `UPDATE account SET favorite_template_id = NULL WHERE lower(email) = lower($1)`, email); err != nil {
		return nil, fmt.Errorf("clear favorite template: %w", err)
	}
	if _, err := conn.Exec(ctx, `DELETE FROM presentation WHERE account_id IN (SELECT id FROM account WHERE lower(email) = lower($1))`, email); err != nil {
		return nil, fmt.Errorf("delete account presentations: %w", err)
	}
	if _, err := conn.Exec(ctx, `DELETE FROM template WHERE account_id IN (SELECT id FROM account WHERE lower(email) = lower($1))`, email); err != nil {
		return nil, fmt.Errorf("delete account templates: %w", err)
	}
	if _, err := conn.Exec(ctx, `DELETE FROM account WHERE lower(email) = lower($1)`, email); err != nil {
		return nil, fmt.Errorf("delete account: %w", err)
	}
	return paths, nil
}
