package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
	"framenotes/api/internal/platform/database"

	"github.com/jackc/pgx/v5"
)

type PresentationRepository struct {
	db *database.DB
}

func NewPresentationRepository(db *database.DB) *PresentationRepository {
	return &PresentationRepository{db: db}
}

const presentationColumns = `p.id, p.account_id, p.title, p.template_id, t.name, p.theme, p.revision, p.prompt, p.share_token, p.search_text, p.created_at, p.updated_at`
const presentationFrom = `presentation p LEFT JOIN template t ON t.id = p.template_id`

func scanPresentation(row pgx.Row) (domain.Presentation, error) {
	var presentation domain.Presentation
	var theme []byte
	err := row.Scan(&presentation.ID, &presentation.AccountID, &presentation.Title, &presentation.TemplateID, &presentation.TemplateName, &theme,
		&presentation.Revision, &presentation.Prompt, &presentation.ShareToken, &presentation.SearchText, &presentation.CreatedAt, &presentation.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Presentation{}, domain.ErrPresentationNotFound
	}
	if err != nil {
		return domain.Presentation{}, fmt.Errorf("scan presentation: %w", err)
	}
	presentation.Theme, err = decodeTheme(theme)
	return presentation, err
}

func (r *PresentationRepository) Create(ctx context.Context, presentation domain.Presentation) (domain.Presentation, error) {
	var id int64
	err := r.db.Conn(ctx).QueryRow(ctx, `
		INSERT INTO presentation (account_id, title, template_id, theme, prompt, search_text) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		presentation.AccountID, presentation.Title, presentation.TemplateID, encodeTheme(presentation.Theme), presentation.Prompt, presentation.SearchText).Scan(&id)
	if err != nil {
		return domain.Presentation{}, fmt.Errorf("create presentation: %w", err)
	}
	return r.FindByID(ctx, id)
}

func (r *PresentationRepository) Find(ctx context.Context, accountID, id int64) (domain.Presentation, error) {
	return scanPresentation(r.db.Conn(ctx).QueryRow(ctx, `SELECT `+presentationColumns+` FROM `+presentationFrom+` WHERE p.id = $1 AND p.account_id = $2`, id, accountID))
}

func (r *PresentationRepository) FindForUpdate(ctx context.Context, accountID, id int64) (domain.Presentation, error) {
	if _, err := r.db.Conn(ctx).Exec(ctx, `SELECT 1 FROM presentation WHERE id = $1 AND account_id = $2 FOR UPDATE`, id, accountID); err != nil {
		return domain.Presentation{}, fmt.Errorf("lock presentation: %w", err)
	}
	return r.Find(ctx, accountID, id)
}

func (r *PresentationRepository) FindByID(ctx context.Context, id int64) (domain.Presentation, error) {
	return scanPresentation(r.db.Conn(ctx).QueryRow(ctx, `SELECT `+presentationColumns+` FROM `+presentationFrom+` WHERE p.id = $1`, id))
}

func (r *PresentationRepository) FindByShareToken(ctx context.Context, token string) (domain.Presentation, error) {
	presentation, err := scanPresentation(r.db.Conn(ctx).QueryRow(ctx, `SELECT `+presentationColumns+` FROM `+presentationFrom+` WHERE p.share_token = $1`, token))
	if errors.Is(err, domain.ErrPresentationNotFound) {
		return domain.Presentation{}, domain.ErrShareInvalid
	}
	return presentation, err
}

func escapeLike(word string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(word)
}

func (r *PresentationRepository) List(ctx context.Context, filter ports.PresentationFilter) ([]ports.PresentationSummary, error) {
	args := []any{filter.AccountID}
	conditions := []string{"p.account_id = $1"}
	for _, word := range filter.Words {
		args = append(args, "%"+escapeLike(word)+"%")
		conditions = append(conditions, fmt.Sprintf("p.folded LIKE $%d", len(args)))
	}
	if filter.Before != nil {
		args = append(args, filter.Before.UpdatedAt, filter.Before.ID)
		conditions = append(conditions, fmt.Sprintf("(p.updated_at, p.id) < ($%d, $%d)", len(args)-1, len(args)))
	}
	args = append(args, filter.Limit)
	rows, err := r.db.Conn(ctx).Query(ctx, `
		SELECT `+presentationColumns+`, c.id, c.position, c.layout, c.content,
		       (SELECT count(*) FROM slide WHERE presentation_id = p.id),
		       EXISTS (SELECT 1 FROM agent_run WHERE presentation_id = p.id AND status = 'running')
		FROM `+presentationFrom+`
		JOIN LATERAL (SELECT id, position, layout, content FROM slide WHERE presentation_id = p.id ORDER BY position LIMIT 1) c ON TRUE
		WHERE `+strings.Join(conditions, " AND ")+`
		ORDER BY p.updated_at DESC, p.id DESC LIMIT $`+fmt.Sprint(len(args)), args...)
	if err != nil {
		return nil, fmt.Errorf("list presentations: %w", err)
	}
	defer rows.Close()
	var summaries []ports.PresentationSummary
	for rows.Next() {
		var presentation domain.Presentation
		var theme, content []byte
		var cover domain.Slide
		var layout string
		var summary ports.PresentationSummary
		if err := rows.Scan(&presentation.ID, &presentation.AccountID, &presentation.Title, &presentation.TemplateID, &presentation.TemplateName, &theme,
			&presentation.Revision, &presentation.Prompt, &presentation.ShareToken, &presentation.SearchText, &presentation.CreatedAt, &presentation.UpdatedAt,
			&cover.ID, &cover.Position, &layout, &content, &summary.SlideCount, &summary.Generating); err != nil {
			return nil, fmt.Errorf("scan presentation summary: %w", err)
		}
		if presentation.Theme, err = decodeTheme(theme); err != nil {
			return nil, err
		}
		cover.Layout = domain.Layout(layout)
		if cover.Content, err = decodeContent(content); err != nil {
			return nil, err
		}
		summary.Presentation, summary.Cover = presentation, cover
		summaries = append(summaries, summary)
	}
	return summaries, rows.Err()
}

func (r *PresentationRepository) exec(ctx context.Context, what, sql string, args ...any) error {
	if _, err := r.db.Conn(ctx).Exec(ctx, sql, args...); err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	return nil
}

func (r *PresentationRepository) SetTitle(ctx context.Context, id int64, title string) error {
	return r.exec(ctx, "set presentation title", `UPDATE presentation SET title = $2, updated_at = NOW() WHERE id = $1`, id, title)
}

func (r *PresentationRepository) SetDesign(ctx context.Context, id int64, templateID *int64, theme domain.Theme) error {
	return r.exec(ctx, "set presentation design", `UPDATE presentation SET template_id = $2, theme = $3, updated_at = NOW() WHERE id = $1`, id, templateID, encodeTheme(theme))
}

func (r *PresentationRepository) SetTheme(ctx context.Context, id int64, theme domain.Theme) error {
	return r.exec(ctx, "set presentation theme", `UPDATE presentation SET theme = $2 WHERE id = $1`, id, encodeTheme(theme))
}

func (r *PresentationRepository) SetShareToken(ctx context.Context, id int64, token *string) error {
	return r.exec(ctx, "set share token", `UPDATE presentation SET share_token = $2 WHERE id = $1`, id, token)
}

func (r *PresentationRepository) Touch(ctx context.Context, id int64, searchText string) (int64, error) {
	var revision int64
	err := r.db.Conn(ctx).QueryRow(ctx, `
		UPDATE presentation SET revision = revision + 1, search_text = $2, updated_at = NOW() WHERE id = $1 RETURNING revision`, id, searchText).Scan(&revision)
	if err != nil {
		return 0, fmt.Errorf("touch presentation: %w", err)
	}
	return revision, nil
}

func (r *PresentationRepository) Delete(ctx context.Context, id int64) error {
	return r.exec(ctx, "delete presentation", `DELETE FROM presentation WHERE id = $1`, id)
}
