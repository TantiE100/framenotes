package review

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"framenotes/internal/database"
)

var ErrNotFound = errors.New("not found")

const timestampLayout = "2006-01-02T15:04:05.000Z"

const (
	projectColumns = "id, name, client, poster_url, created_at"
	versionColumns = "id, project_id, number, video_url, fps, uploaded_at, status, decision_by, decision_at"
	commentColumns = "id, version_id, frame, author, role, text, created_at, resolved, strokes"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

type scanner interface {
	Scan(dest ...any) error
}

func scanProject(row scanner) (Project, error) {
	var p Project
	err := row.Scan(&p.ID, &p.Name, &p.Client, &p.PosterURL, &p.CreatedAt)
	return p, err
}

func scanVersion(row scanner) (Version, error) {
	var v Version
	var by, at sql.NullString
	if err := row.Scan(&v.ID, &v.ProjectID, &v.Number, &v.VideoURL, &v.FPS, &v.UploadedAt, &v.Status, &by, &at); err != nil {
		return v, err
	}
	if by.Valid {
		v.Decision = &Decision{By: by.String, At: at.String}
	}
	return v, nil
}

func scanComment(row scanner) (Comment, error) {
	var c Comment
	var resolved int
	var strokes string
	if err := row.Scan(&c.ID, &c.VersionID, &c.Frame, &c.Author, &c.Role, &c.Text, &c.CreatedAt, &resolved, &strokes); err != nil {
		return c, err
	}
	c.Resolved = resolved == 1
	if err := json.Unmarshal([]byte(strokes), &c.Strokes); err != nil {
		return c, fmt.Errorf("decode strokes of comment %s: %w", c.ID, err)
	}
	if c.Strokes == nil {
		c.Strokes = []Stroke{}
	}
	return c, nil
}

func notFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func collect[T any](rows *sql.Rows, scan func(scanner) (T, error)) ([]T, error) {
	defer rows.Close()
	items := []T{}
	for rows.Next() {
		item, err := scan(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *Repository) ListProjects(ctx context.Context) ([]Project, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT "+projectColumns+" FROM projects ORDER BY created_at")
	if err != nil {
		return nil, err
	}
	return collect(rows, scanProject)
}

func (r *Repository) GetProject(ctx context.Context, id string) (Project, error) {
	p, err := scanProject(r.db.QueryRowContext(ctx, "SELECT "+projectColumns+" FROM projects WHERE id = ?", id))
	return p, notFound(err)
}

func (r *Repository) ListVersions(ctx context.Context, projectID string) ([]Version, error) {
	query := "SELECT " + versionColumns + " FROM versions ORDER BY project_id, number"
	args := []any{}
	if projectID != "" {
		query = "SELECT " + versionColumns + " FROM versions WHERE project_id = ? ORDER BY number"
		args = append(args, projectID)
	}
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return collect(rows, scanVersion)
}

func (r *Repository) GetVersion(ctx context.Context, id string) (Version, error) {
	v, err := scanVersion(r.db.QueryRowContext(ctx, "SELECT "+versionColumns+" FROM versions WHERE id = ?", id))
	return v, notFound(err)
}

func (r *Repository) ListComments(ctx context.Context, versionID string) ([]Comment, error) {
	query := "SELECT " + commentColumns + " FROM comments ORDER BY version_id, frame, created_at"
	args := []any{}
	if versionID != "" {
		query = "SELECT " + commentColumns + " FROM comments WHERE version_id = ? ORDER BY frame, created_at"
		args = append(args, versionID)
	}
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return collect(rows, scanComment)
}

func (r *Repository) GetComment(ctx context.Context, id string) (Comment, error) {
	c, err := scanComment(r.db.QueryRowContext(ctx, "SELECT "+commentColumns+" FROM comments WHERE id = ?", id))
	return c, notFound(err)
}

func (r *Repository) AddComment(ctx context.Context, input NewComment) (Comment, error) {
	id, err := newID()
	if err != nil {
		return Comment{}, err
	}
	strokes, err := json.Marshal(input.Strokes)
	if err != nil {
		return Comment{}, err
	}
	_, err = r.db.ExecContext(ctx,
		"INSERT INTO comments (id, version_id, frame, author, role, text, created_at, resolved, strokes) VALUES (?, ?, ?, ?, ?, ?, ?, 0, ?)",
		id, input.VersionID, input.Frame, input.Author, input.Role, input.Text, now(), string(strokes))
	if err != nil {
		return Comment{}, err
	}
	return r.GetComment(ctx, id)
}

func (r *Repository) SetResolved(ctx context.Context, id string, resolved bool) (Comment, error) {
	flag := 0
	if resolved {
		flag = 1
	}
	result, err := r.db.ExecContext(ctx, "UPDATE comments SET resolved = ? WHERE id = ?", flag, id)
	if err != nil {
		return Comment{}, err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return Comment{}, ErrNotFound
	}
	return r.GetComment(ctx, id)
}

func (r *Repository) DeleteComment(ctx context.Context, id string) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM comments WHERE id = ?", id)
	if err != nil {
		return err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) Decide(ctx context.Context, versionID, status, by string) (Version, error) {
	result, err := r.db.ExecContext(ctx,
		"UPDATE versions SET status = ?, decision_by = ?, decision_at = ? WHERE id = ?",
		status, by, now(), versionID)
	if err != nil {
		return Version{}, err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return Version{}, ErrNotFound
	}
	return r.GetVersion(ctx, versionID)
}

func (r *Repository) Reset(ctx context.Context) error {
	return database.Seed(ctx, r.db)
}

func now() string {
	return time.Now().UTC().Format(timestampLayout)
}

func newID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
}
