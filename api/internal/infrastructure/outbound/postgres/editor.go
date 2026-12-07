package postgres

import (
	"context"
	"errors"
	"fmt"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/database"

	"github.com/jackc/pgx/v5"
)

type EditorRepository struct {
	db *database.DB
}

func NewEditorRepository(db *database.DB) *EditorRepository {
	return &EditorRepository{db: db}
}

func (r *EditorRepository) Find(ctx context.Context, id int64) (domain.Editor, error) {
	var editor domain.Editor
	err := r.db.Conn(ctx).QueryRow(ctx, `
		SELECT id, name, email, created_at, updated_at FROM editor WHERE id = $1`, id).
		Scan(&editor.ID, &editor.Name, &editor.Email, &editor.CreatedAt, &editor.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Editor{}, domain.ErrEditorNotFound
	}
	if err != nil {
		return domain.Editor{}, fmt.Errorf("find editor %d: %w", id, err)
	}
	return editor, nil
}

func (r *EditorRepository) FindCredentialsByEmail(ctx context.Context, email string) (domain.EditorCredentials, error) {
	var credentials domain.EditorCredentials
	err := r.db.Conn(ctx).QueryRow(ctx, `
		SELECT id, password_hash FROM editor WHERE lower(email) = lower($1)`, email).
		Scan(&credentials.ID, &credentials.PasswordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.EditorCredentials{}, domain.ErrEditorNotFound
	}
	if err != nil {
		return domain.EditorCredentials{}, fmt.Errorf("find editor credentials: %w", err)
	}
	return credentials, nil
}

func (r *EditorRepository) Create(ctx context.Context, profile domain.EditorProfile, passwordHash string) (domain.Editor, error) {
	var editor domain.Editor
	err := r.db.Conn(ctx).QueryRow(ctx, `
		INSERT INTO editor (name, email, password_hash) VALUES ($1, $2, $3)
		RETURNING id, name, email, created_at, updated_at`, profile.Name, profile.Email, passwordHash).
		Scan(&editor.ID, &editor.Name, &editor.Email, &editor.CreatedAt, &editor.UpdatedAt)
	if database.IsUniqueViolation(err) {
		return domain.Editor{}, domain.ErrEmailTaken
	}
	if err != nil {
		return domain.Editor{}, fmt.Errorf("create editor: %w", err)
	}
	return editor, nil
}
