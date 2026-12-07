package postgres

import (
	"context"
	"errors"
	"fmt"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/database"

	"github.com/jackc/pgx/v5"
)

type AssetRepository struct {
	db *database.DB
}

func NewAssetRepository(db *database.DB) *AssetRepository {
	return &AssetRepository{db: db}
}

const assetColumns = `id, account_id, presentation_id, kind, name, media_type, width, height, byte_size, sha256, path, created_at`

func scanAsset(row pgx.Row) (domain.Asset, error) {
	var asset domain.Asset
	var kind string
	if err := row.Scan(&asset.ID, &asset.AccountID, &asset.PresentationID, &kind, &asset.Name, &asset.MediaType, &asset.Width, &asset.Height, &asset.ByteSize, &asset.SHA256, &asset.Path, &asset.CreatedAt); err != nil {
		return domain.Asset{}, err
	}
	asset.Kind = domain.AssetKind(kind)
	return asset, nil
}

func (r *AssetRepository) Create(ctx context.Context, asset domain.Asset) (domain.Asset, error) {
	created, err := scanAsset(r.db.Conn(ctx).QueryRow(ctx, `
		INSERT INTO asset (account_id, presentation_id, kind, name, media_type, width, height, byte_size, sha256, path) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING `+assetColumns,
		asset.AccountID, asset.PresentationID, string(asset.Kind), asset.Name, asset.MediaType, asset.Width, asset.Height, asset.ByteSize, asset.SHA256, asset.Path))
	if err != nil {
		return domain.Asset{}, fmt.Errorf("create asset: %w", err)
	}
	return created, nil
}

func (r *AssetRepository) Find(ctx context.Context, presentationID, id int64) (domain.Asset, error) {
	asset, err := scanAsset(r.db.Conn(ctx).QueryRow(ctx, `SELECT `+assetColumns+` FROM asset WHERE id = $2 AND presentation_id = $1`, presentationID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Asset{}, domain.ErrAssetNotFound
	}
	if err != nil {
		return domain.Asset{}, fmt.Errorf("find asset: %w", err)
	}
	return asset, nil
}

func (r *AssetRepository) FindByID(ctx context.Context, id int64) (domain.Asset, error) {
	asset, err := scanAsset(r.db.Conn(ctx).QueryRow(ctx, `SELECT `+assetColumns+` FROM asset WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Asset{}, domain.ErrAssetNotFound
	}
	if err != nil {
		return domain.Asset{}, fmt.Errorf("find asset: %w", err)
	}
	return asset, nil
}

func (r *AssetRepository) List(ctx context.Context, presentationID int64) ([]domain.Asset, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, `SELECT `+assetColumns+` FROM asset WHERE presentation_id = $1 ORDER BY id`, presentationID)
	if err != nil {
		return nil, fmt.Errorf("list assets: %w", err)
	}
	defer rows.Close()
	var assets []domain.Asset
	for rows.Next() {
		asset, err := scanAsset(rows)
		if err != nil {
			return nil, fmt.Errorf("scan asset: %w", err)
		}
		assets = append(assets, asset)
	}
	return assets, rows.Err()
}

func (r *AssetRepository) Count(ctx context.Context, presentationID int64) (int, error) {
	var count int
	if err := r.db.Conn(ctx).QueryRow(ctx, `SELECT count(*) FROM asset WHERE presentation_id = $1 AND kind = 'image'`, presentationID).Scan(&count); err != nil {
		return 0, fmt.Errorf("count assets: %w", err)
	}
	return count, nil
}

func (r *AssetRepository) FindLogo(ctx context.Context, templateID int64) (domain.Asset, error) {
	asset, err := scanAsset(r.db.Conn(ctx).QueryRow(ctx, `SELECT `+assetColumns+` FROM asset WHERE id = (SELECT logo_asset_id FROM template WHERE id = $1)`, templateID))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Asset{}, domain.ErrAssetNotFound
	}
	if err != nil {
		return domain.Asset{}, fmt.Errorf("find logo: %w", err)
	}
	return asset, nil
}

func (r *AssetRepository) PathsOfPresentation(ctx context.Context, presentationID int64) ([]string, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, `SELECT path FROM asset WHERE presentation_id = $1`, presentationID)
	if err != nil {
		return nil, fmt.Errorf("list asset paths: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

func (r *AssetRepository) UpdatePath(ctx context.Context, id int64, path string) error {
	if _, err := r.db.Conn(ctx).Exec(ctx, `UPDATE asset SET path = $2 WHERE id = $1`, id, path); err != nil {
		return fmt.Errorf("update asset path: %w", err)
	}
	return nil
}
