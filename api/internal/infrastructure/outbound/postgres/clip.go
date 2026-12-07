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

const clipColumns = `id, meeting_id, title, start_ms, end_ms, status, failure, share_token, created_at, ready_at`

type ClipRepository struct {
	db *database.DB
}

func NewClipRepository(db *database.DB) *ClipRepository {
	return &ClipRepository{db: db}
}

func scanClip(row pgx.Row) (domain.Clip, error) {
	var clip domain.Clip
	var status string
	var failure, token *string
	if err := row.Scan(&clip.ID, &clip.MeetingID, &clip.Title, &clip.StartMs, &clip.EndMs, &status, &failure, &token, &clip.CreatedAt, &clip.ReadyAt); err != nil {
		return domain.Clip{}, err
	}
	clip.Status, clip.Failure, clip.ShareToken = domain.ClipStatus(status), deref(failure), deref(token)
	return clip, nil
}

func (r *ClipRepository) one(ctx context.Context, action, query string, arguments ...any) (domain.Clip, error) {
	clip, err := scanClip(r.db.Conn(ctx).QueryRow(ctx, query, arguments...))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Clip{}, domain.ErrClipNotFound
	}
	if err != nil {
		return domain.Clip{}, fmt.Errorf("%s: %w", action, err)
	}
	return clip, nil
}

func (r *ClipRepository) many(ctx context.Context, action, query string, arguments ...any) ([]domain.Clip, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, query, arguments...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", action, err)
	}
	defer rows.Close()
	var clips []domain.Clip
	for rows.Next() {
		clip, err := scanClip(rows)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", action, err)
		}
		clips = append(clips, clip)
	}
	return clips, rows.Err()
}

func (r *ClipRepository) change(ctx context.Context, action, query string, arguments ...any) error {
	tag, err := r.db.Conn(ctx).Exec(ctx, query, arguments...)
	if err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrClipNotFound
	}
	return nil
}

func (r *ClipRepository) Create(ctx context.Context, draft domain.ClipDraft) (domain.Clip, error) {
	return r.one(ctx, "create clip", `
		INSERT INTO clip (meeting_id, title, start_ms, end_ms, status) VALUES ($1, $2, $3, $4, 'processing')
		RETURNING `+clipColumns, draft.MeetingID, draft.Title, draft.StartMs, draft.EndMs)
}

func (r *ClipRepository) Find(ctx context.Context, accountID, meetingID, id int64) (domain.Clip, error) {
	return r.one(ctx, "find clip", `
		SELECT `+clipColumns+` FROM clip c WHERE c.id = $1 AND c.meeting_id = $2
		AND EXISTS (SELECT 1 FROM meeting m WHERE m.id = c.meeting_id AND m.account_id = $3)`, id, meetingID, accountID)
}

func (r *ClipRepository) Get(ctx context.Context, id int64) (domain.Clip, error) {
	return r.one(ctx, "get clip", `SELECT `+clipColumns+` FROM clip WHERE id = $1`, id)
}

func (r *ClipRepository) FindByShareToken(ctx context.Context, token string) (domain.Clip, error) {
	clip, err := r.one(ctx, "find shared clip", `SELECT `+clipColumns+` FROM clip WHERE share_token = $1`, token)
	if errors.Is(err, domain.ErrClipNotFound) {
		return domain.Clip{}, domain.ErrShareInvalid
	}
	return clip, err
}

func (r *ClipRepository) ListByMeeting(ctx context.Context, meetingID int64) ([]domain.Clip, error) {
	return r.many(ctx, "list clips", `SELECT `+clipColumns+` FROM clip WHERE meeting_id = $1 ORDER BY created_at DESC, id DESC`, meetingID)
}

func (r *ClipRepository) ListProcessing(ctx context.Context) ([]domain.Clip, error) {
	return r.many(ctx, "list processing clips", `SELECT `+clipColumns+` FROM clip WHERE status = 'processing' ORDER BY id`)
}

func (r *ClipRepository) MarkReady(ctx context.Context, id int64, readyAt time.Time) error {
	return r.change(ctx, "mark clip ready", `UPDATE clip SET status = 'ready', failure = NULL, ready_at = $2 WHERE id = $1`, id, readyAt)
}

func (r *ClipRepository) MarkFailed(ctx context.Context, id int64, failure string) error {
	return r.change(ctx, "mark clip failed", `UPDATE clip SET status = 'failed', failure = $2 WHERE id = $1`, id, failure)
}

func (r *ClipRepository) SetShareToken(ctx context.Context, id int64, token string) error {
	return r.change(ctx, "set clip share token", `UPDATE clip SET share_token = $2 WHERE id = $1`, id, nullableText(token))
}

func (r *ClipRepository) Delete(ctx context.Context, id int64) error {
	return r.change(ctx, "delete clip", `DELETE FROM clip WHERE id = $1`, id)
}
