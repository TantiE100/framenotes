package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/infrastructure/wire"
	"framenotes/api/internal/platform/database"

	"github.com/jackc/pgx/v5"
)

type UploadRepository struct {
	db *database.DB
}

func NewUploadRepository(db *database.DB) *UploadRepository {
	return &UploadRepository{db: db}
}

type uploadMeta struct {
	Pages     *int         `json:"pages"`
	Sheets    []wire.Sheet `json:"sheets"`
	Suggested *string      `json:"suggested_sheet"`
	Width     *int         `json:"width"`
	Height    *int         `json:"height"`
}

const uploadColumns = `id, account_id, kind, name, media_type, byte_size, path, meta, created_at, expires_at`

func scanUpload(row pgx.Row) (domain.Upload, error) {
	var upload domain.Upload
	var kind string
	var raw []byte
	if err := row.Scan(&upload.ID, &upload.AccountID, &kind, &upload.Name, &upload.MediaType, &upload.ByteSize, &upload.Path, &raw, &upload.CreatedAt, &upload.ExpiresAt); err != nil {
		return domain.Upload{}, err
	}
	upload.Kind = domain.UploadKind(kind)
	var meta uploadMeta
	if err := json.Unmarshal(raw, &meta); err != nil {
		return domain.Upload{}, fmt.Errorf("decode upload meta: %w", err)
	}
	upload.Pages, upload.Suggested, upload.Width, upload.Height = meta.Pages, meta.Suggested, meta.Width, meta.Height
	upload.Sheets = wire.SheetsTo(meta.Sheets)
	return upload, nil
}

func (r *UploadRepository) Create(ctx context.Context, upload domain.Upload) (domain.Upload, error) {
	meta := encode(uploadMeta{Pages: upload.Pages, Sheets: wire.SheetsFrom(upload.Sheets), Suggested: upload.Suggested, Width: upload.Width, Height: upload.Height})
	created, err := scanUpload(r.db.Conn(ctx).QueryRow(ctx, `
		INSERT INTO upload (account_id, kind, name, media_type, byte_size, path, meta, expires_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING `+uploadColumns,
		upload.AccountID, string(upload.Kind), upload.Name, upload.MediaType, upload.ByteSize, upload.Path, meta, upload.ExpiresAt))
	if err != nil {
		return domain.Upload{}, fmt.Errorf("create upload: %w", err)
	}
	return created, nil
}

func (r *UploadRepository) Find(ctx context.Context, accountID, id int64) (domain.Upload, error) {
	upload, err := scanUpload(r.db.Conn(ctx).QueryRow(ctx, `SELECT `+uploadColumns+` FROM upload WHERE id = $1 AND account_id = $2 AND expires_at > NOW()`, id, accountID))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Upload{}, domain.ErrUploadNotFound
	}
	if err != nil {
		return domain.Upload{}, fmt.Errorf("find upload: %w", err)
	}
	return upload, nil
}

func (r *UploadRepository) Delete(ctx context.Context, id int64) error {
	if _, err := r.db.Conn(ctx).Exec(ctx, `DELETE FROM upload WHERE id = $1`, id); err != nil {
		return fmt.Errorf("delete upload: %w", err)
	}
	return nil
}

func (r *UploadRepository) Expired(ctx context.Context, now time.Time) ([]domain.Upload, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, `SELECT `+uploadColumns+` FROM upload WHERE expires_at <= $1`, now)
	if err != nil {
		return nil, fmt.Errorf("list expired uploads: %w", err)
	}
	defer rows.Close()
	var uploads []domain.Upload
	for rows.Next() {
		upload, err := scanUpload(rows)
		if err != nil {
			return nil, fmt.Errorf("scan upload: %w", err)
		}
		uploads = append(uploads, upload)
	}
	return uploads, rows.Err()
}
