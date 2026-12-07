package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/database"

	"github.com/jackc/pgx/v5"
)

const commentColumns = `id, version_id, frame, author, body, drawing, no_change, created_at, updated_at`

type drawingPoint struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type drawingStroke struct {
	Tool   string         `json:"tool"`
	Points []drawingPoint `json:"points"`
}

type CommentRepository struct {
	db *database.DB
}

func NewCommentRepository(db *database.DB) *CommentRepository {
	return &CommentRepository{db: db}
}

func encodeDrawing(drawing []domain.Stroke) ([]byte, error) {
	strokes := make([]drawingStroke, 0, len(drawing))
	for _, stroke := range drawing {
		points := make([]drawingPoint, 0, len(stroke.Points))
		for _, point := range stroke.Points {
			points = append(points, drawingPoint{X: point.X, Y: point.Y})
		}
		strokes = append(strokes, drawingStroke{Tool: string(stroke.Tool), Points: points})
	}
	encoded, err := json.Marshal(strokes)
	if err != nil {
		return nil, fmt.Errorf("encode drawing: %w", err)
	}
	return encoded, nil
}

func decodeDrawing(encoded []byte) ([]domain.Stroke, error) {
	var strokes []drawingStroke
	if err := json.Unmarshal(encoded, &strokes); err != nil {
		return nil, fmt.Errorf("decode drawing: %w", err)
	}
	drawing := make([]domain.Stroke, 0, len(strokes))
	for _, stroke := range strokes {
		points := make([]domain.Point, 0, len(stroke.Points))
		for _, point := range stroke.Points {
			points = append(points, domain.Point{X: point.X, Y: point.Y})
		}
		drawing = append(drawing, domain.Stroke{Tool: domain.DrawingTool(stroke.Tool), Points: points})
	}
	return drawing, nil
}

func scanComment(row pgx.Row) (domain.Comment, error) {
	var comment domain.Comment
	var drawing []byte
	err := row.Scan(&comment.ID, &comment.VersionID, &comment.Frame, &comment.Author, &comment.Body, &drawing,
		&comment.NoChange, &comment.CreatedAt, &comment.UpdatedAt)
	if err != nil {
		return domain.Comment{}, err
	}
	comment.Drawing, err = decodeDrawing(drawing)
	return comment, err
}

func (r *CommentRepository) one(ctx context.Context, action, query string, arguments ...any) (domain.Comment, error) {
	comment, err := scanComment(r.db.Conn(ctx).QueryRow(ctx, query, arguments...))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Comment{}, domain.ErrCommentNotFound
	}
	if err != nil {
		return domain.Comment{}, fmt.Errorf("%s: %w", action, err)
	}
	return comment, nil
}

func (r *CommentRepository) many(ctx context.Context, action, query string, arguments ...any) ([]domain.Comment, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, query, arguments...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", action, err)
	}
	defer rows.Close()
	var comments []domain.Comment
	for rows.Next() {
		comment, err := scanComment(rows)
		if err != nil {
			return nil, fmt.Errorf("%s: scan: %w", action, err)
		}
		comments = append(comments, comment)
	}
	return comments, rows.Err()
}

func (r *CommentRepository) Find(ctx context.Context, id int64) (domain.Comment, error) {
	return r.one(ctx, "find comment", `SELECT `+commentColumns+` FROM comment WHERE id = $1`, id)
}

func (r *CommentRepository) ListByVersion(ctx context.Context, versionID int64) ([]domain.Comment, error) {
	return r.many(ctx, "list comments", `SELECT `+commentColumns+` FROM comment WHERE version_id = $1 ORDER BY frame, id`, versionID)
}

func (r *CommentRepository) ListByProject(ctx context.Context, projectID int64) ([]domain.Comment, error) {
	return r.many(ctx, "list comments of project", `
		SELECT c.id, c.version_id, c.frame, c.author, c.body, c.drawing, c.no_change, c.created_at, c.updated_at
		FROM comment c JOIN version v ON v.id = c.version_id
		WHERE v.project_id = $1 ORDER BY v.number, c.frame, c.id`, projectID)
}

func (r *CommentRepository) Create(ctx context.Context, versionID int64, draft domain.CommentDraft) (domain.Comment, error) {
	drawing, err := encodeDrawing(draft.Drawing)
	if err != nil {
		return domain.Comment{}, err
	}
	comment, err := scanComment(r.db.Conn(ctx).QueryRow(ctx, `
		INSERT INTO comment (version_id, frame, author, body, drawing) VALUES ($1, $2, $3, $4, $5)
		RETURNING `+commentColumns, versionID, draft.Frame, draft.Author, draft.Body, drawing))
	if err != nil {
		return domain.Comment{}, fmt.Errorf("create comment: %w", err)
	}
	return comment, nil
}

func (r *CommentRepository) Update(ctx context.Context, id int64, edit domain.CommentEdit) (domain.Comment, error) {
	drawing, err := encodeDrawing(edit.Drawing)
	if err != nil {
		return domain.Comment{}, err
	}
	return r.one(ctx, "update comment", `
		UPDATE comment SET body = $2, drawing = $3, updated_at = NOW() WHERE id = $1
		RETURNING `+commentColumns, id, edit.Body, drawing)
}

func (r *CommentRepository) Delete(ctx context.Context, id int64) error {
	tag, err := r.db.Conn(ctx).Exec(ctx, `DELETE FROM comment WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete comment: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrCommentNotFound
	}
	return nil
}

func (r *CommentRepository) MarkNoChange(ctx context.Context, ids []int64) error {
	if _, err := r.db.Conn(ctx).Exec(ctx, `UPDATE comment SET no_change = TRUE WHERE id = ANY($1)`, ids); err != nil {
		return fmt.Errorf("mark comments without change: %w", err)
	}
	return nil
}
