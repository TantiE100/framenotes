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

type SlideRepository struct {
	db *database.DB
}

func NewSlideRepository(db *database.DB) *SlideRepository {
	return &SlideRepository{db: db}
}

func scanSlide(row pgx.Row) (domain.Slide, error) {
	var slide domain.Slide
	var layout string
	var content []byte
	if err := row.Scan(&slide.ID, &slide.Position, &layout, &content, &slide.CreatedAt, &slide.UpdatedAt); err != nil {
		return domain.Slide{}, err
	}
	slide.Layout = domain.Layout(layout)
	var err error
	slide.Content, err = decodeContent(content)
	return slide, err
}

func (r *SlideRepository) List(ctx context.Context, presentationID int64) ([]domain.Slide, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, `SELECT id, position, layout, content, created_at, updated_at FROM slide WHERE presentation_id = $1 ORDER BY position`, presentationID)
	if err != nil {
		return nil, fmt.Errorf("list slides: %w", err)
	}
	defer rows.Close()
	var slides []domain.Slide
	for rows.Next() {
		slide, err := scanSlide(rows)
		if err != nil {
			return nil, fmt.Errorf("scan slide: %w", err)
		}
		slides = append(slides, slide)
	}
	return slides, rows.Err()
}

func (r *SlideRepository) Find(ctx context.Context, presentationID, id int64) (domain.Slide, error) {
	slide, err := scanSlide(r.db.Conn(ctx).QueryRow(ctx, `SELECT id, position, layout, content, created_at, updated_at FROM slide WHERE presentation_id = $1 AND id = $2`, presentationID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Slide{}, domain.ErrSlideNotFound
	}
	if err != nil {
		return domain.Slide{}, fmt.Errorf("find slide: %w", err)
	}
	return slide, nil
}

func (r *SlideRepository) CreateInitial(ctx context.Context, presentationID int64, slides []domain.Slide) ([]domain.Slide, error) {
	created := make([]domain.Slide, 0, len(slides))
	for index, slide := range slides {
		var id int64
		slide.Position = index + 1
		err := r.db.Conn(ctx).QueryRow(ctx, `INSERT INTO slide (presentation_id, position, layout, content) VALUES ($1, $2, $3, $4) RETURNING id`,
			presentationID, slide.Position, string(slide.Layout), encodeContent(slide.Content)).Scan(&id)
		if err != nil {
			return nil, fmt.Errorf("create slide: %w", err)
		}
		slide.ID = id
		created = append(created, slide)
	}
	return created, nil
}

func (r *SlideRepository) Apply(ctx context.Context, presentationID int64, changes []domain.Change) ([]domain.Change, error) {
	conn := r.db.Conn(ctx)
	applied := make([]domain.Change, len(changes))
	copy(applied, changes)
	for index, change := range applied {
		switch change.Kind {
		case domain.ChangeSlideCreated:
			slide := *change.After
			var id int64
			var err error
			if slide.ID > 0 {
				id = slide.ID
				_, err = conn.Exec(ctx, `INSERT INTO slide (id, presentation_id, position, layout, content) OVERRIDING SYSTEM VALUE VALUES ($1, $2, $3, $4, $5)`,
					id, presentationID, slide.Position, string(slide.Layout), encodeContent(slide.Content))
			} else {
				err = conn.QueryRow(ctx, `INSERT INTO slide (presentation_id, position, layout, content) VALUES ($1, $2, $3, $4) RETURNING id`,
					presentationID, slide.Position, string(slide.Layout), encodeContent(slide.Content)).Scan(&id)
			}
			if err != nil {
				return nil, fmt.Errorf("insert slide: %w", err)
			}
			slide.ID = id
			applied[index].SlideID, applied[index].After = id, &slide
		case domain.ChangeSlideUpdated:
			slide := change.After
			if _, err := conn.Exec(ctx, `UPDATE slide SET position = $3, layout = $4, content = $5, updated_at = NOW() WHERE id = $1 AND presentation_id = $2`,
				change.SlideID, presentationID, slide.Position, string(slide.Layout), encodeContent(slide.Content)); err != nil {
				return nil, fmt.Errorf("update slide: %w", err)
			}
		case domain.ChangeSlideDeleted:
			if _, err := conn.Exec(ctx, `DELETE FROM slide WHERE id = $1 AND presentation_id = $2`, change.SlideID, presentationID); err != nil {
				return nil, fmt.Errorf("delete slide: %w", err)
			}
		}
	}
	return applied, nil
}

func encodeChange(change domain.Change) (before, after []byte) {
	if change.Kind == domain.ChangePresentationUpdated {
		return encode(wire.StateFrom(*change.BeforeState)), encode(wire.StateFrom(*change.AfterState))
	}
	if change.Before != nil {
		before = encode(wire.SnapshotFrom(*change.Before))
	}
	if change.After != nil {
		after = encode(wire.SnapshotFrom(*change.After))
	}
	return before, after
}

func decodeChange(kind string, slideID *int64, before, after []byte) (domain.Change, error) {
	change := domain.Change{Kind: domain.ChangeKind(kind)}
	if slideID != nil {
		change.SlideID = *slideID
	}
	if change.Kind == domain.ChangePresentationUpdated {
		var from, to wire.PresentationState
		if err := json.Unmarshal(before, &from); err != nil {
			return change, fmt.Errorf("decode presentation change: %w", err)
		}
		if err := json.Unmarshal(after, &to); err != nil {
			return change, fmt.Errorf("decode presentation change: %w", err)
		}
		fromState, toState := from.ToDomain(), to.ToDomain()
		change.BeforeState, change.AfterState = &fromState, &toState
		return change, nil
	}
	if before != nil {
		var snapshot wire.Snapshot
		if err := json.Unmarshal(before, &snapshot); err != nil {
			return change, fmt.Errorf("decode slide change: %w", err)
		}
		slide := snapshot.ToDomain()
		change.Before = &slide
	}
	if after != nil {
		var snapshot wire.Snapshot
		if err := json.Unmarshal(after, &snapshot); err != nil {
			return change, fmt.Errorf("decode slide change: %w", err)
		}
		slide := snapshot.ToDomain()
		change.After = &slide
	}
	return change, nil
}

func (r *SlideRepository) Compact(ctx context.Context, presentationID int64) error {
	_, err := r.db.Conn(ctx).Exec(ctx, `
		UPDATE slide SET position = ranked.position
		FROM (SELECT id, row_number() OVER (ORDER BY position, id) AS position FROM slide WHERE presentation_id = $1) ranked
		WHERE slide.id = ranked.id AND slide.position <> ranked.position`, presentationID)
	if err != nil {
		return fmt.Errorf("compact slide positions: %w", err)
	}
	return nil
}
