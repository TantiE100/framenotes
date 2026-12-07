package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
	"framenotes/api/internal/platform/database"

	"github.com/jackc/pgx/v5"
)

type RevisionRepository struct {
	db *database.DB
}

func NewRevisionRepository(db *database.DB) *RevisionRepository {
	return &RevisionRepository{db: db}
}

const revisionColumns = `id, presentation_id, number, author, run_id, summary, undone_at, created_at, updated_at`

func scanRevision(row pgx.Row) (domain.Revision, error) {
	var revision domain.Revision
	var author string
	if err := row.Scan(&revision.ID, &revision.PresentationID, &revision.Number, &author, &revision.RunID, &revision.Summary, &revision.UndoneAt, &revision.CreatedAt, &revision.UpdatedAt); err != nil {
		return domain.Revision{}, err
	}
	revision.Author = domain.Author(author)
	return revision, nil
}

func (r *RevisionRepository) loadChanges(ctx context.Context, revision *domain.Revision) error {
	rows, err := r.db.Conn(ctx).Query(ctx, `SELECT kind, slide_id, before, after FROM revision_change WHERE revision_id = $1 ORDER BY position`, revision.ID)
	if err != nil {
		return fmt.Errorf("list revision changes: %w", err)
	}
	defer rows.Close()
	revision.Changes = nil
	for rows.Next() {
		var kind string
		var slideID *int64
		var before, after []byte
		if err := rows.Scan(&kind, &slideID, &before, &after); err != nil {
			return fmt.Errorf("scan revision change: %w", err)
		}
		change, err := decodeChange(kind, slideID, before, after)
		if err != nil {
			return err
		}
		revision.Changes = append(revision.Changes, change)
	}
	return rows.Err()
}

func (r *RevisionRepository) storeChanges(ctx context.Context, revisionID int64, changes []domain.Change) error {
	conn := r.db.Conn(ctx)
	if _, err := conn.Exec(ctx, `DELETE FROM revision_change WHERE revision_id = $1`, revisionID); err != nil {
		return fmt.Errorf("clear revision changes: %w", err)
	}
	for index, change := range changes {
		before, after := encodeChange(change)
		var slideID *int64
		if change.SlideID != 0 {
			slideID = &change.SlideID
		}
		if _, err := conn.Exec(ctx, `INSERT INTO revision_change (revision_id, position, kind, slide_id, before, after) VALUES ($1, $2, $3, $4, $5, $6)`,
			revisionID, index, string(change.Kind), slideID, before, after); err != nil {
			return fmt.Errorf("insert revision change: %w", err)
		}
	}
	return nil
}

func (r *RevisionRepository) Create(ctx context.Context, revision domain.Revision) (domain.Revision, error) {
	created, err := scanRevision(r.db.Conn(ctx).QueryRow(ctx, `
		INSERT INTO revision (presentation_id, number, author, run_id, summary) VALUES ($1, $2, $3, $4, $5) RETURNING `+revisionColumns,
		revision.PresentationID, revision.Number, string(revision.Author), revision.RunID, revision.Summary))
	if err != nil {
		return domain.Revision{}, fmt.Errorf("create revision: %w", err)
	}
	if err := r.storeChanges(ctx, created.ID, revision.Changes); err != nil {
		return domain.Revision{}, err
	}
	created.Changes = revision.Changes
	return created, nil
}

func (r *RevisionRepository) one(ctx context.Context, sql string, args ...any) (*domain.Revision, error) {
	revision, err := scanRevision(r.db.Conn(ctx).QueryRow(ctx, sql, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find revision: %w", err)
	}
	if err := r.loadChanges(ctx, &revision); err != nil {
		return nil, err
	}
	return &revision, nil
}

func (r *RevisionRepository) Find(ctx context.Context, presentationID, id int64) (domain.Revision, error) {
	revision, err := r.one(ctx, `SELECT `+revisionColumns+` FROM revision WHERE presentation_id = $1 AND id = $2`, presentationID, id)
	if err != nil {
		return domain.Revision{}, err
	}
	if revision == nil {
		return domain.Revision{}, domain.ErrRevisionNotFound
	}
	return *revision, nil
}

func (r *RevisionRepository) Head(ctx context.Context, presentationID int64) (*domain.Revision, error) {
	return r.one(ctx, `SELECT `+revisionColumns+` FROM revision WHERE presentation_id = $1 AND undone_at IS NULL ORDER BY number DESC LIMIT 1`, presentationID)
}

func (r *RevisionRepository) NextToRedo(ctx context.Context, presentationID int64) (*domain.Revision, error) {
	return r.one(ctx, `SELECT `+revisionColumns+` FROM revision WHERE presentation_id = $1 AND undone_at IS NOT NULL ORDER BY undone_at DESC, number DESC LIMIT 1`, presentationID)
}

func (r *RevisionRepository) collect(ctx context.Context, sql string, args ...any) ([]domain.Revision, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("list revisions: %w", err)
	}
	var revisions []domain.Revision
	for rows.Next() {
		revision, err := scanRevision(rows)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan revision: %w", err)
		}
		revisions = append(revisions, revision)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for index := range revisions {
		if err := r.loadChanges(ctx, &revisions[index]); err != nil {
			return nil, err
		}
	}
	return revisions, nil
}

func (r *RevisionRepository) ListAll(ctx context.Context, presentationID int64) ([]domain.Revision, error) {
	return r.collect(ctx, `SELECT `+revisionColumns+` FROM revision WHERE presentation_id = $1 ORDER BY number`, presentationID)
}

func (r *RevisionRepository) Page(ctx context.Context, presentationID int64, before int64, limit int) (ports.RevisionPage, error) {
	items, err := r.collect(ctx, `
		SELECT `+revisionColumns+` FROM revision WHERE presentation_id = $1 AND ($2 = 0 OR id < $2) ORDER BY id DESC LIMIT $3`, presentationID, before, limit+1)
	if err != nil {
		return ports.RevisionPage{}, err
	}
	page := ports.RevisionPage{Items: items}
	if len(items) > limit {
		page.Items, page.More = items[:limit], true
	}
	return page, nil
}

func (r *RevisionRepository) After(ctx context.Context, presentationID, number int64) ([]domain.Revision, error) {
	return r.collect(ctx, `SELECT `+revisionColumns+` FROM revision WHERE presentation_id = $1 AND number > $2 ORDER BY number`, presentationID, number)
}

func (r *RevisionRepository) Update(ctx context.Context, revision domain.Revision) error {
	if _, err := r.db.Conn(ctx).Exec(ctx, `UPDATE revision SET summary = $2, number = $3, updated_at = NOW() WHERE id = $1`, revision.ID, revision.Summary, revision.Number); err != nil {
		return fmt.Errorf("update revision: %w", err)
	}
	return r.storeChanges(ctx, revision.ID, revision.Changes)
}

func (r *RevisionRepository) MarkUndone(ctx context.Context, id int64, at *time.Time) error {
	if _, err := r.db.Conn(ctx).Exec(ctx, `UPDATE revision SET undone_at = $2 WHERE id = $1`, id, at); err != nil {
		return fmt.Errorf("mark revision undone: %w", err)
	}
	return nil
}

func (r *RevisionRepository) DeleteUndone(ctx context.Context, presentationID int64) error {
	if _, err := r.db.Conn(ctx).Exec(ctx, `DELETE FROM revision WHERE presentation_id = $1 AND undone_at IS NOT NULL`, presentationID); err != nil {
		return fmt.Errorf("delete undone revisions: %w", err)
	}
	return nil
}
