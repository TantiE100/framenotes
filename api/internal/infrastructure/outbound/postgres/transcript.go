package postgres

import (
	"context"
	"fmt"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/database"
)

type TranscriptRepository struct {
	db *database.DB
}

func NewTranscriptRepository(db *database.DB) *TranscriptRepository {
	return &TranscriptRepository{db: db}
}

func (r *TranscriptRepository) ListByVersion(ctx context.Context, versionID int64) ([]domain.TranscriptSegment, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, `
		SELECT start_ms, end_ms, text FROM transcript_segment WHERE version_id = $1 ORDER BY start_ms, id`, versionID)
	if err != nil {
		return nil, fmt.Errorf("list transcript: %w", err)
	}
	defer rows.Close()
	var segments []domain.TranscriptSegment
	for rows.Next() {
		var segment domain.TranscriptSegment
		if err := rows.Scan(&segment.StartMs, &segment.EndMs, &segment.Text); err != nil {
			return nil, fmt.Errorf("scan transcript segment: %w", err)
		}
		segments = append(segments, segment)
	}
	return segments, rows.Err()
}

func (r *TranscriptRepository) Replace(ctx context.Context, versionID int64, segments []domain.TranscriptSegment) error {
	starts, ends, texts := make([]int64, len(segments)), make([]int64, len(segments)), make([]string, len(segments))
	for i, segment := range segments {
		starts[i], ends[i], texts[i] = segment.StartMs, segment.EndMs, segment.Text
	}
	_, err := r.db.Conn(ctx).Exec(ctx, `
		WITH removed AS (DELETE FROM transcript_segment WHERE version_id = $1)
		INSERT INTO transcript_segment (version_id, start_ms, end_ms, text)
		SELECT $1, start_ms, end_ms, text FROM UNNEST($2::bigint[], $3::bigint[], $4::text[]) AS s (start_ms, end_ms, text)`,
		versionID, starts, ends, texts)
	if err != nil {
		return fmt.Errorf("replace transcript: %w", err)
	}
	return nil
}
