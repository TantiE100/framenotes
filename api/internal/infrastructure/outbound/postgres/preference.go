package postgres

import (
	"context"
	"errors"
	"fmt"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/database"

	"github.com/jackc/pgx/v5"
)

type PreferenceRepository struct {
	db *database.DB
}

func NewPreferenceRepository(db *database.DB) *PreferenceRepository {
	return &PreferenceRepository{db: db}
}

const preferenceSelect = `
	SELECT p.id, p.account_id, p.category, p.text, p.origin, p.presentation_id, pr.title, p.created_at, p.updated_at
	FROM preference p LEFT JOIN presentation pr ON pr.id = p.presentation_id`

func scanPreference(row pgx.Row) (domain.Preference, error) {
	var preference domain.Preference
	var category, origin string
	var presentationID *int64
	var title *string
	if err := row.Scan(&preference.ID, &preference.AccountID, &category, &preference.Text, &origin, &presentationID, &title, &preference.CreatedAt, &preference.UpdatedAt); err != nil {
		return domain.Preference{}, err
	}
	preference.Category, preference.Origin = domain.PreferenceCategory(category), domain.PreferenceOrigin(origin)
	if presentationID != nil && title != nil {
		preference.Presentation = &domain.PresentationRef{ID: *presentationID, Title: *title}
	}
	return preference, nil
}

func (r *PreferenceRepository) Create(ctx context.Context, preference domain.Preference) (domain.Preference, error) {
	var presentationID *int64
	if preference.Presentation != nil {
		presentationID = &preference.Presentation.ID
	}
	var id int64
	if err := r.db.Conn(ctx).QueryRow(ctx, `INSERT INTO preference (account_id, category, text, origin, presentation_id) VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		preference.AccountID, string(preference.Category), preference.Text, string(preference.Origin), presentationID).Scan(&id); err != nil {
		return domain.Preference{}, fmt.Errorf("create preference: %w", err)
	}
	return r.Find(ctx, preference.AccountID, id)
}

func (r *PreferenceRepository) Find(ctx context.Context, accountID, id int64) (domain.Preference, error) {
	preference, err := scanPreference(r.db.Conn(ctx).QueryRow(ctx, preferenceSelect+` WHERE p.id = $1 AND p.account_id = $2`, id, accountID))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Preference{}, domain.ErrPreferenceNotFound
	}
	if err != nil {
		return domain.Preference{}, fmt.Errorf("find preference: %w", err)
	}
	return preference, nil
}

func (r *PreferenceRepository) List(ctx context.Context, accountID int64) ([]domain.Preference, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, preferenceSelect+` WHERE p.account_id = $1 ORDER BY p.id`, accountID)
	if err != nil {
		return nil, fmt.Errorf("list preferences: %w", err)
	}
	defer rows.Close()
	var preferences []domain.Preference
	for rows.Next() {
		preference, err := scanPreference(rows)
		if err != nil {
			return nil, fmt.Errorf("scan preference: %w", err)
		}
		preferences = append(preferences, preference)
	}
	return preferences, rows.Err()
}

func (r *PreferenceRepository) Update(ctx context.Context, preference domain.Preference) error {
	if _, err := r.db.Conn(ctx).Exec(ctx, `UPDATE preference SET category = $2, text = $3, updated_at = NOW() WHERE id = $1`, preference.ID, string(preference.Category), preference.Text); err != nil {
		return fmt.Errorf("update preference: %w", err)
	}
	return nil
}

func (r *PreferenceRepository) Delete(ctx context.Context, id int64) error {
	if _, err := r.db.Conn(ctx).Exec(ctx, `DELETE FROM preference WHERE id = $1`, id); err != nil {
		return fmt.Errorf("delete preference: %w", err)
	}
	return nil
}
