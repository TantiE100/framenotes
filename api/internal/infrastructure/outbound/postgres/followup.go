package postgres

import (
	"context"
	"fmt"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/database"
)

type FollowUpRepository struct {
	db *database.DB
}

func NewFollowUpRepository(db *database.DB) *FollowUpRepository {
	return &FollowUpRepository{db: db}
}

func (r *FollowUpRepository) ReplaceForMeeting(ctx context.Context, meetingID int64, followUps []domain.FollowUp) error {
	conn := r.db.Conn(ctx)
	if _, err := conn.Exec(ctx, `DELETE FROM follow_up WHERE meeting_id = $1`, meetingID); err != nil {
		return fmt.Errorf("clear follow-ups: %w", err)
	}
	for _, followUp := range followUps {
		if _, err := conn.Exec(ctx, `
			INSERT INTO follow_up (task_id, meeting_id, segment_id, status, quote) VALUES ($1, $2, $3, $4, $5)`,
			followUp.TaskID, meetingID, followUp.SegmentID, string(followUp.Status), followUp.Quote); err != nil {
			return fmt.Errorf("insert follow-up: %w", err)
		}
	}
	return nil
}

func (r *FollowUpRepository) ListByTasks(ctx context.Context, taskIDs []int64) ([]domain.FollowUp, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, `
		SELECT f.id, f.task_id, f.meeting_id, f.segment_id, f.status, f.quote, t.start_ms, f.created_at
		FROM follow_up f JOIN transcript_segment t ON t.id = f.segment_id JOIN meeting m ON m.id = f.meeting_id
		WHERE f.task_id = ANY($1) ORDER BY m.recorded_at, f.id`, taskIDs)
	if err != nil {
		return nil, fmt.Errorf("list follow-ups: %w", err)
	}
	defer rows.Close()
	var followUps []domain.FollowUp
	for rows.Next() {
		var followUp domain.FollowUp
		var status string
		if err := rows.Scan(&followUp.ID, &followUp.TaskID, &followUp.MeetingID, &followUp.SegmentID, &status, &followUp.Quote, &followUp.AtMs, &followUp.CreatedAt); err != nil {
			return nil, fmt.Errorf("list follow-ups: %w", err)
		}
		followUp.Status = domain.FollowUpStatus(status)
		followUps = append(followUps, followUp)
	}
	return followUps, rows.Err()
}
