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

const taskColumns = `k.id, k.meeting_id, k.text, k.owner_speaker_id, k.owner_name, k.due_on, k.due_text, k.segment_id, k.scene_id,
	COALESCE(t.start_ms, s.start_ms, 0), k.done_at, k.created_at, k.updated_at`

const taskFrom = ` FROM task k
	JOIN meeting m ON m.id = k.meeting_id
	LEFT JOIN transcript_segment t ON t.id = k.segment_id
	LEFT JOIN scene s ON s.id = k.scene_id`

type TaskRepository struct {
	db *database.DB
}

func NewTaskRepository(db *database.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

func scanTask(row pgx.Row) (domain.Task, error) {
	var task domain.Task
	var ownerName, dueText *string
	if err := row.Scan(&task.ID, &task.MeetingID, &task.Text, &task.OwnerSpeakerID, &ownerName, &task.DueOn, &dueText, &task.SegmentID, &task.SceneID,
		&task.AtMs, &task.DoneAt, &task.CreatedAt, &task.UpdatedAt); err != nil {
		return domain.Task{}, err
	}
	task.OwnerName, task.DueText = deref(ownerName), deref(dueText)
	return task, nil
}

func (r *TaskRepository) many(ctx context.Context, action, condition string, arguments ...any) ([]domain.Task, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, `SELECT `+taskColumns+taskFrom+` WHERE `+condition, arguments...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", action, err)
	}
	defer rows.Close()
	var tasks []domain.Task
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", action, err)
		}
		tasks = append(tasks, task)
	}
	return tasks, rows.Err()
}

func (r *TaskRepository) Find(ctx context.Context, accountID, id int64) (domain.Task, error) {
	task, err := scanTask(r.db.Conn(ctx).QueryRow(ctx, `SELECT `+taskColumns+taskFrom+` WHERE k.id = $1 AND m.account_id = $2`, id, accountID))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Task{}, domain.ErrTaskNotFound
	}
	if err != nil {
		return domain.Task{}, fmt.Errorf("find task: %w", err)
	}
	return task, nil
}

func (r *TaskRepository) ListByMeeting(ctx context.Context, meetingID int64) ([]domain.Task, error) {
	return r.many(ctx, "list tasks", `k.meeting_id = $1 ORDER BY COALESCE(t.start_ms, s.start_ms, 0), k.id`, meetingID)
}

func (r *TaskRepository) ListByMeetings(ctx context.Context, meetingIDs []int64) ([]domain.Task, error) {
	return r.many(ctx, "list tasks", `k.meeting_id = ANY($1) ORDER BY k.meeting_id, COALESCE(t.start_ms, s.start_ms, 0), k.id`, meetingIDs)
}

func (r *TaskRepository) ListByAccount(ctx context.Context, accountID int64) ([]domain.Task, error) {
	return r.many(ctx, "list account tasks", `m.account_id = $1 ORDER BY k.id`, accountID)
}

func (r *TaskRepository) ListOpenBefore(ctx context.Context, accountID int64, before time.Time, excludeMeetingID int64, limit int) ([]domain.Task, error) {
	return r.many(ctx, "list open tasks", `
		m.account_id = $1 AND k.done_at IS NULL AND m.recorded_at < $2 AND m.id <> $3
		ORDER BY m.recorded_at DESC, k.id LIMIT $4`, accountID, before, excludeMeetingID, limit)
}

func (r *TaskRepository) SetDone(ctx context.Context, id int64, doneAt *time.Time) error {
	tag, err := r.db.Conn(ctx).Exec(ctx, `UPDATE task SET done_at = $2, updated_at = NOW() WHERE id = $1`, id, doneAt)
	if err != nil {
		return fmt.Errorf("set task done: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrTaskNotFound
	}
	return nil
}
