package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/database"

	"github.com/jackc/pgx/v5"
)

const segmentColumns = `t.id, t.meeting_id, t.speaker_id, t.start_ms, t.end_ms, t.text, t.words, t.edited_at`

type wordRecord struct {
	Text    string `json:"text"`
	StartMs int64  `json:"start_ms"`
	EndMs   int64  `json:"end_ms"`
}

type SegmentRepository struct {
	db *database.DB
}

func NewSegmentRepository(db *database.DB) *SegmentRepository {
	return &SegmentRepository{db: db}
}

func encodeWords(words []domain.Word) ([]byte, error) {
	records := make([]wordRecord, len(words))
	for index, word := range words {
		records[index] = wordRecord{Text: word.Text, StartMs: word.StartMs, EndMs: word.EndMs}
	}
	return marshal(records)
}

func scanSegment(row pgx.Row) (domain.Segment, error) {
	var segment domain.Segment
	var encoded []byte
	if err := row.Scan(&segment.ID, &segment.MeetingID, &segment.SpeakerID, &segment.StartMs, &segment.EndMs, &segment.Text, &encoded, &segment.EditedAt); err != nil {
		return domain.Segment{}, err
	}
	var records []wordRecord
	if err := json.Unmarshal(encoded, &records); err != nil {
		return domain.Segment{}, fmt.Errorf("decode words: %w", err)
	}
	for _, record := range records {
		segment.Words = append(segment.Words, domain.Word{Text: record.Text, StartMs: record.StartMs, EndMs: record.EndMs})
	}
	return segment, nil
}

func (r *SegmentRepository) many(ctx context.Context, action, query string, arguments ...any) ([]domain.Segment, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, query, arguments...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", action, err)
	}
	defer rows.Close()
	var segments []domain.Segment
	for rows.Next() {
		segment, err := scanSegment(rows)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", action, err)
		}
		segments = append(segments, segment)
	}
	return segments, rows.Err()
}

func (r *SegmentRepository) ListByMeeting(ctx context.Context, meetingID int64) ([]domain.Segment, error) {
	return r.many(ctx, "list segments", `SELECT `+segmentColumns+` FROM transcript_segment t WHERE t.meeting_id = $1 ORDER BY t.start_ms, t.id`, meetingID)
}

func (r *SegmentRepository) Find(ctx context.Context, accountID, meetingID, id int64) (domain.Segment, error) {
	segment, err := scanSegment(r.db.Conn(ctx).QueryRow(ctx, `
		SELECT `+segmentColumns+` FROM transcript_segment t JOIN meeting m ON m.id = t.meeting_id
		WHERE t.id = $1 AND t.meeting_id = $2 AND m.account_id = $3`, id, meetingID, accountID))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Segment{}, domain.ErrSegmentNotFound
	}
	if err != nil {
		return domain.Segment{}, fmt.Errorf("find segment: %w", err)
	}
	return segment, nil
}

func (r *SegmentRepository) ReplaceTranscript(ctx context.Context, meetingID int64, drafts []domain.SegmentDraft) error {
	conn := r.db.Conn(ctx)
	if _, err := conn.Exec(ctx, `DELETE FROM transcript_segment WHERE meeting_id = $1`, meetingID); err != nil {
		return fmt.Errorf("clear transcript: %w", err)
	}
	if _, err := conn.Exec(ctx, `DELETE FROM speaker WHERE meeting_id = $1`, meetingID); err != nil {
		return fmt.Errorf("clear speakers: %w", err)
	}
	speakers := map[int]int64{}
	for _, draft := range drafts {
		if _, known := speakers[draft.Number]; !known {
			var id int64
			if err := conn.QueryRow(ctx, `INSERT INTO speaker (meeting_id, number) VALUES ($1, $2) RETURNING id`, meetingID, draft.Number).Scan(&id); err != nil {
				return fmt.Errorf("create speaker: %w", err)
			}
			speakers[draft.Number] = id
		}
		words, err := encodeWords(draft.Words)
		if err != nil {
			return err
		}
		if _, err := conn.Exec(ctx, `
			INSERT INTO transcript_segment (meeting_id, speaker_id, start_ms, end_ms, text, words) VALUES ($1, $2, $3, $4, $5, $6::jsonb)`,
			meetingID, speakers[draft.Number], draft.Words[0].StartMs, draft.Words[len(draft.Words)-1].EndMs, domain.JoinWords(draft.Words), words); err != nil {
			return fmt.Errorf("insert segment: %w", err)
		}
	}
	return nil
}

func (r *SegmentRepository) Update(ctx context.Context, segment domain.Segment, editedAt time.Time) error {
	words, err := encodeWords(segment.Words)
	if err != nil {
		return err
	}
	tag, err := r.db.Conn(ctx).Exec(ctx, `
		UPDATE transcript_segment SET text = $2, words = $3::jsonb, start_ms = $4, end_ms = $5, edited_at = $6 WHERE id = $1`,
		segment.ID, segment.Text, words, segment.StartMs, segment.EndMs, editedAt)
	if err != nil {
		return fmt.Errorf("update segment: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrSegmentNotFound
	}
	return nil
}

func (r *SegmentRepository) Reassign(ctx context.Context, id, speakerID int64) error {
	tag, err := r.db.Conn(ctx).Exec(ctx, `UPDATE transcript_segment SET speaker_id = $2 WHERE id = $1`, id, speakerID)
	if err != nil {
		return fmt.Errorf("reassign segment: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrSegmentNotFound
	}
	return nil
}

func (r *SegmentRepository) ListWithNeighbors(ctx context.Context, ids []int64) ([]domain.Segment, error) {
	return r.many(ctx, "list segments with neighbors", `
		WITH ordered AS (
			SELECT `+segmentColumns+`,
				lag(t.id) OVER w AS previous_id, lead(t.id) OVER w AS next_id
			FROM transcript_segment t
			WHERE t.meeting_id IN (SELECT meeting_id FROM transcript_segment WHERE id = ANY($1))
			WINDOW w AS (PARTITION BY t.meeting_id ORDER BY t.start_ms, t.id)
		)
		SELECT id, meeting_id, speaker_id, start_ms, end_ms, text, words, edited_at FROM ordered
		WHERE id = ANY($1) OR previous_id = ANY($1) OR next_id = ANY($1)
		ORDER BY meeting_id, start_ms, id`, ids)
}
