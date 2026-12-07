package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/database"

	"github.com/jackc/pgx/v5"
)

type ExportRepository struct {
	db *database.DB
}

func NewExportRepository(db *database.DB) *ExportRepository {
	return &ExportRepository{db: db}
}

const exportColumns = `e.id, e.presentation_id, e.revision, e.format, e.status, e.failure, e.path, e.byte_size, p.title, e.created_at, e.finished_at, e.expires_at`
const exportFrom = ` FROM export e JOIN presentation p ON p.id = e.presentation_id`

func scanExport(row pgx.Row) (domain.Export, error) {
	var export domain.Export
	var format, status string
	var path, title *string
	if err := row.Scan(&export.ID, &export.PresentationID, &export.Revision, &format, &status, &export.Failure, &path, &export.ByteSize, &title, &export.CreatedAt, &export.FinishedAt, &export.ExpiresAt); err != nil {
		return domain.Export{}, err
	}
	export.Format, export.Status = domain.ExportFormat(format), domain.ExportStatus(status)
	if path != nil {
		export.Path = *path
	}
	if title != nil {
		export.FileName = domain.ExportFileName(*title, export.Format)
	}
	return export, nil
}

func (r *ExportRepository) Create(ctx context.Context, export domain.Export) (domain.Export, error) {
	var id int64
	if err := r.db.Conn(ctx).QueryRow(ctx, `INSERT INTO export (presentation_id, revision, format, status) VALUES ($1, $2, $3, $4) RETURNING id`,
		export.PresentationID, export.Revision, string(export.Format), string(export.Status)).Scan(&id); err != nil {
		return domain.Export{}, fmt.Errorf("create export: %w", err)
	}
	return r.FindByID(ctx, id)
}

func (r *ExportRepository) Find(ctx context.Context, presentationID, id int64) (domain.Export, error) {
	export, err := scanExport(r.db.Conn(ctx).QueryRow(ctx, `SELECT `+exportColumns+exportFrom+` WHERE e.id = $1 AND e.presentation_id = $2`, id, presentationID))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Export{}, domain.ErrExportNotFound
	}
	if err != nil {
		return domain.Export{}, fmt.Errorf("find export: %w", err)
	}
	return export, nil
}

func (r *ExportRepository) FindByID(ctx context.Context, id int64) (domain.Export, error) {
	export, err := scanExport(r.db.Conn(ctx).QueryRow(ctx, `SELECT `+exportColumns+exportFrom+` WHERE e.id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Export{}, domain.ErrExportNotFound
	}
	if err != nil {
		return domain.Export{}, fmt.Errorf("find export: %w", err)
	}
	return export, nil
}

func (r *ExportRepository) Update(ctx context.Context, export domain.Export) error {
	var path *string
	if export.Path != "" {
		path = &export.Path
	}
	if _, err := r.db.Conn(ctx).Exec(ctx, `UPDATE export SET status = $2, failure = $3, path = $4, byte_size = $5, finished_at = $6, expires_at = $7 WHERE id = $1`,
		export.ID, string(export.Status), export.Failure, path, export.ByteSize, export.FinishedAt, export.ExpiresAt); err != nil {
		return fmt.Errorf("update export: %w", err)
	}
	return nil
}

func (r *ExportRepository) Expired(ctx context.Context, now time.Time) ([]domain.Export, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, `SELECT `+exportColumns+exportFrom+` WHERE e.expires_at IS NOT NULL AND e.expires_at <= $1`, now)
	if err != nil {
		return nil, fmt.Errorf("list expired exports: %w", err)
	}
	defer rows.Close()
	var exports []domain.Export
	for rows.Next() {
		export, err := scanExport(rows)
		if err != nil {
			return nil, fmt.Errorf("scan export: %w", err)
		}
		exports = append(exports, export)
	}
	return exports, rows.Err()
}

func (r *ExportRepository) DeleteExpired(ctx context.Context, ids []int64) error {
	if _, err := r.db.Conn(ctx).Exec(ctx, `DELETE FROM export WHERE id = ANY($1)`, ids); err != nil {
		return fmt.Errorf("delete expired exports: %w", err)
	}
	return nil
}

func (r *ExportRepository) Pending(ctx context.Context) ([]int64, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, `SELECT id FROM export WHERE status IN ('queued', 'rendering') ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("list pending exports: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowTo[int64])
}

func (r *ExportRepository) PathsOfPresentation(ctx context.Context, presentationID int64) ([]string, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, `SELECT path FROM export WHERE presentation_id = $1 AND path IS NOT NULL`, presentationID)
	if err != nil {
		return nil, fmt.Errorf("list export paths: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}
