package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/infrastructure/wire"
	"framenotes/api/internal/platform/database"

	"github.com/jackc/pgx/v5"
)

type TemplateRepository struct {
	db *database.DB
}

func NewTemplateRepository(db *database.DB) *TemplateRepository {
	return &TemplateRepository{db: db}
}

const templateColumns = `id, account_id, builtin_key, name, theme, logo_asset_id, origin, import_report, created_at, updated_at`

func scanTemplate(row pgx.Row) (domain.Template, error) {
	var template domain.Template
	var key, origin *string
	var theme, report []byte
	if err := row.Scan(&template.ID, &template.AccountID, &key, &template.Name, &theme, &template.LogoAssetID, &origin, &report, &template.CreatedAt, &template.UpdatedAt); err != nil {
		return domain.Template{}, err
	}
	if key != nil {
		family := domain.Family(*key)
		template.BuiltinKey = &family
	}
	template.Origin = domain.TemplateOrigin(*origin)
	var err error
	if template.Theme, err = decodeTheme(theme); err != nil {
		return domain.Template{}, err
	}
	if report != nil {
		var item wire.ImportReport
		if err := json.Unmarshal(report, &item); err != nil {
			return domain.Template{}, fmt.Errorf("decode import report: %w", err)
		}
		converted := item.ToDomain()
		template.ImportReport = &converted
	}
	return template, nil
}

func (r *TemplateRepository) Create(ctx context.Context, template domain.Template) (domain.Template, error) {
	var report []byte
	if template.ImportReport != nil {
		report = encode(wire.ReportFrom(*template.ImportReport))
	}
	created, err := scanTemplate(r.db.Conn(ctx).QueryRow(ctx, `
		INSERT INTO template (account_id, name, theme, logo_asset_id, origin, import_report) VALUES ($1, $2, $3, $4, $5, $6) RETURNING `+templateColumns,
		template.AccountID, template.Name, encodeTheme(template.Theme), template.LogoAssetID, string(template.Origin), report))
	if err != nil {
		return domain.Template{}, fmt.Errorf("create template: %w", err)
	}
	return created, nil
}

func (r *TemplateRepository) Find(ctx context.Context, accountID, id int64) (domain.Template, error) {
	template, err := scanTemplate(r.db.Conn(ctx).QueryRow(ctx, `SELECT `+templateColumns+` FROM template WHERE id = $1 AND (account_id = $2 OR account_id IS NULL)`, id, accountID))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Template{}, domain.ErrTemplateNotFound
	}
	if err != nil {
		return domain.Template{}, fmt.Errorf("find template: %w", err)
	}
	return template, nil
}

func (r *TemplateRepository) FindBuiltin(ctx context.Context, key domain.Family) (domain.Template, error) {
	template, err := scanTemplate(r.db.Conn(ctx).QueryRow(ctx, `SELECT `+templateColumns+` FROM template WHERE builtin_key = $1`, string(key)))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Template{}, domain.ErrTemplateNotFound
	}
	if err != nil {
		return domain.Template{}, fmt.Errorf("find builtin template: %w", err)
	}
	return template, nil
}

func (r *TemplateRepository) List(ctx context.Context, accountID int64) ([]domain.Template, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, `SELECT `+templateColumns+` FROM template WHERE account_id = $1 OR account_id IS NULL ORDER BY (account_id IS NULL) DESC, id`, accountID)
	if err != nil {
		return nil, fmt.Errorf("list templates: %w", err)
	}
	defer rows.Close()
	var templates []domain.Template
	for rows.Next() {
		template, err := scanTemplate(rows)
		if err != nil {
			return nil, fmt.Errorf("scan template: %w", err)
		}
		templates = append(templates, template)
	}
	return templates, rows.Err()
}

func (r *TemplateRepository) CountOwn(ctx context.Context, accountID int64) (int, error) {
	var count int
	if err := r.db.Conn(ctx).QueryRow(ctx, `SELECT count(*) FROM template WHERE account_id = $1`, accountID).Scan(&count); err != nil {
		return 0, fmt.Errorf("count templates: %w", err)
	}
	return count, nil
}

func (r *TemplateRepository) Rename(ctx context.Context, id int64, name string) error {
	if _, err := r.db.Conn(ctx).Exec(ctx, `UPDATE template SET name = $2, updated_at = NOW() WHERE id = $1`, id, name); err != nil {
		return fmt.Errorf("rename template: %w", err)
	}
	return nil
}

func (r *TemplateRepository) Delete(ctx context.Context, id int64) error {
	if _, err := r.db.Conn(ctx).Exec(ctx, `DELETE FROM template WHERE id = $1`, id); err != nil {
		return fmt.Errorf("delete template: %w", err)
	}
	return nil
}

func (r *TemplateRepository) SyncBuiltin(ctx context.Context, builtin domain.BuiltinTemplate) error {
	if _, err := r.db.Conn(ctx).Exec(ctx, `
		INSERT INTO template (builtin_key, name, theme, origin) VALUES ($1, $2, $3, 'builtin')
		ON CONFLICT (builtin_key) DO UPDATE SET name = EXCLUDED.name, theme = EXCLUDED.theme, updated_at = NOW()`,
		string(builtin.Key), builtin.Name, encodeTheme(builtin.Theme)); err != nil {
		return fmt.Errorf("sync builtin template: %w", err)
	}
	return nil
}
