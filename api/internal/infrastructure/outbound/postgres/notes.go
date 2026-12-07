package postgres

import (
	"context"
	"fmt"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/database"
)

type NotesRepository struct {
	db *database.DB
}

func NewNotesRepository(db *database.DB) *NotesRepository {
	return &NotesRepository{db: db}
}

func (r *NotesRepository) ReplaceNotes(ctx context.Context, meetingID int64, notes domain.Notes) error {
	conn := r.db.Conn(ctx)
	for _, statement := range []string{
		`DELETE FROM chapter WHERE meeting_id = $1`,
		`DELETE FROM decision WHERE meeting_id = $1`,
		`DELETE FROM task WHERE meeting_id = $1 AND done_at IS NULL`,
		`DELETE FROM speaker_suggestion WHERE status = 'pending' AND speaker_id IN (SELECT id FROM speaker WHERE meeting_id = $1)`,
	} {
		if _, err := conn.Exec(ctx, statement, meetingID); err != nil {
			return fmt.Errorf("clear notes: %w", err)
		}
	}
	for _, chapter := range notes.Chapters {
		if _, err := conn.Exec(ctx, `
			INSERT INTO chapter (meeting_id, position, title, summary, segment_id, scene_id) VALUES ($1, $2, $3, $4, $5, $6)`,
			meetingID, chapter.Position, chapter.Title, chapter.Summary, chapter.SegmentID, chapter.SceneID); err != nil {
			return fmt.Errorf("insert chapter: %w", err)
		}
	}
	for _, decision := range notes.Decisions {
		if _, err := conn.Exec(ctx, `
			INSERT INTO decision (meeting_id, text, segment_id, scene_id) VALUES ($1, $2, $3, $4)`,
			meetingID, decision.Text, decision.SegmentID, decision.SceneID); err != nil {
			return fmt.Errorf("insert decision: %w", err)
		}
	}
	for _, task := range notes.Tasks {
		if _, err := conn.Exec(ctx, `
			INSERT INTO task (meeting_id, text, owner_speaker_id, owner_name, due_on, due_text, segment_id, scene_id)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			meetingID, task.Text, task.OwnerSpeakerID, nullableText(task.OwnerName), task.DueOn, nullableText(task.DueText), task.SegmentID, task.SceneID); err != nil {
			return fmt.Errorf("insert task: %w", err)
		}
	}
	for _, suggestion := range notes.Suggestions {
		if _, err := conn.Exec(ctx, `
			INSERT INTO speaker_suggestion (speaker_id, segment_id, name, status) VALUES ($1, $2, $3, $4)`,
			suggestion.SpeakerID, suggestion.SegmentID, suggestion.Name, string(suggestion.Status)); err != nil {
			return fmt.Errorf("insert suggestion: %w", err)
		}
	}
	return nil
}

func (r *NotesRepository) ListChapters(ctx context.Context, meetingID int64) ([]domain.Chapter, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, `
		SELECT c.id, c.meeting_id, c.position, c.title, c.summary, c.segment_id, c.scene_id, t.start_ms
		FROM chapter c JOIN transcript_segment t ON t.id = c.segment_id
		WHERE c.meeting_id = $1 ORDER BY c.position`, meetingID)
	if err != nil {
		return nil, fmt.Errorf("list chapters: %w", err)
	}
	defer rows.Close()
	var chapters []domain.Chapter
	for rows.Next() {
		var chapter domain.Chapter
		var position int32
		if err := rows.Scan(&chapter.ID, &chapter.MeetingID, &position, &chapter.Title, &chapter.Summary, &chapter.SegmentID, &chapter.SceneID, &chapter.StartMs); err != nil {
			return nil, fmt.Errorf("list chapters: %w", err)
		}
		chapter.Position = int(position)
		chapters = append(chapters, chapter)
	}
	return chapters, rows.Err()
}

func (r *NotesRepository) listDecisions(ctx context.Context, meetingIDs []int64) ([]domain.Decision, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, `
		SELECT d.id, d.meeting_id, d.text, d.segment_id, d.scene_id, COALESCE(t.start_ms, s.start_ms, 0), d.created_at
		FROM decision d
		LEFT JOIN transcript_segment t ON t.id = d.segment_id
		LEFT JOIN scene s ON s.id = d.scene_id
		WHERE d.meeting_id = ANY($1) ORDER BY d.meeting_id, COALESCE(t.start_ms, s.start_ms, 0), d.id`, meetingIDs)
	if err != nil {
		return nil, fmt.Errorf("list decisions: %w", err)
	}
	defer rows.Close()
	var decisions []domain.Decision
	for rows.Next() {
		var decision domain.Decision
		if err := rows.Scan(&decision.ID, &decision.MeetingID, &decision.Text, &decision.SegmentID, &decision.SceneID, &decision.AtMs, &decision.CreatedAt); err != nil {
			return nil, fmt.Errorf("list decisions: %w", err)
		}
		decisions = append(decisions, decision)
	}
	return decisions, rows.Err()
}

func (r *NotesRepository) ListDecisions(ctx context.Context, meetingID int64) ([]domain.Decision, error) {
	return r.listDecisions(ctx, []int64{meetingID})
}

func (r *NotesRepository) ListDecisionsByMeetings(ctx context.Context, meetingIDs []int64) ([]domain.Decision, error) {
	return r.listDecisions(ctx, meetingIDs)
}
