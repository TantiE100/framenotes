package postgres

import (
	"context"
	"errors"
	"fmt"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/database"

	"github.com/jackc/pgx/v5"
)

const projectColumns = `id, name, client, review_token, created_by, created_at, updated_at`

type ProjectRepository struct {
	db *database.DB
}

func NewProjectRepository(db *database.DB) *ProjectRepository {
	return &ProjectRepository{db: db}
}

func scanProject(row pgx.Row) (domain.Project, error) {
	var project domain.Project
	err := row.Scan(&project.ID, &project.Name, &project.Client, &project.ReviewToken, &project.CreatedBy, &project.CreatedAt, &project.UpdatedAt)
	return project, err
}

func (r *ProjectRepository) Find(ctx context.Context, id int64) (domain.Project, error) {
	project, err := scanProject(r.db.Conn(ctx).QueryRow(ctx, `SELECT `+projectColumns+` FROM project WHERE id = $1`, id))
	return projectResult(project, err, domain.ErrProjectNotFound, "find project")
}

func (r *ProjectRepository) FindForUpdate(ctx context.Context, id int64) (domain.Project, error) {
	project, err := scanProject(r.db.Conn(ctx).QueryRow(ctx, `SELECT `+projectColumns+` FROM project WHERE id = $1 FOR UPDATE`, id))
	return projectResult(project, err, domain.ErrProjectNotFound, "lock project")
}

func (r *ProjectRepository) FindByReviewToken(ctx context.Context, token string) (domain.Project, error) {
	project, err := scanProject(r.db.Conn(ctx).QueryRow(ctx, `SELECT `+projectColumns+` FROM project WHERE review_token = $1`, token))
	return projectResult(project, err, domain.ErrReviewLinkInvalid, "find project by review token")
}

func projectResult(project domain.Project, err error, notFound error, action string) (domain.Project, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Project{}, notFound
	}
	if err != nil {
		return domain.Project{}, fmt.Errorf("%s: %w", action, err)
	}
	return project, nil
}

func (r *ProjectRepository) List(ctx context.Context) ([]domain.Project, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, `SELECT `+projectColumns+` FROM project ORDER BY updated_at DESC, id DESC`)
	if err != nil {
		return nil, fmt.Errorf("list projects: %w", err)
	}
	defer rows.Close()
	var projects []domain.Project
	for rows.Next() {
		project, err := scanProject(rows)
		if err != nil {
			return nil, fmt.Errorf("scan project: %w", err)
		}
		projects = append(projects, project)
	}
	return projects, rows.Err()
}

func (r *ProjectRepository) Create(ctx context.Context, draft domain.ProjectDraft, reviewToken string, createdBy int64) (domain.Project, error) {
	project, err := scanProject(r.db.Conn(ctx).QueryRow(ctx, `
		INSERT INTO project (name, client, review_token, created_by) VALUES ($1, $2, $3, $4)
		RETURNING `+projectColumns, draft.Name, draft.Client, reviewToken, createdBy))
	if err != nil {
		return domain.Project{}, fmt.Errorf("create project: %w", err)
	}
	return project, nil
}

func (r *ProjectRepository) Touch(ctx context.Context, id int64) error {
	tag, err := r.db.Conn(ctx).Exec(ctx, `UPDATE project SET updated_at = NOW() WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("touch project %d: %w", id, err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrProjectNotFound
	}
	return nil
}
