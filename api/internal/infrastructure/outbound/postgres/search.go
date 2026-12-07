package postgres

import (
	"context"
	"fmt"
	"strings"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/database"
)

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

type SearchRepository struct {
	db *database.DB
}

func NewSearchRepository(db *database.DB) *SearchRepository {
	return &SearchRepository{db: db}
}

func (r *SearchRepository) Search(ctx context.Context, accountID int64, query string, offset, limit int) ([]domain.SearchRow, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, `
		SELECT kind, meeting_id, title, recorded_at, segment_id, scene_id, speaker_id, at_ms, text FROM (
			SELECT 'speech' AS kind, m.id AS meeting_id, m.title, m.recorded_at, t.id AS segment_id, 0::bigint AS scene_id,
				t.speaker_id, t.start_ms AS at_ms, t.text
			FROM transcript_segment t JOIN meeting m ON m.id = t.meeting_id
			WHERE m.account_id = $1 AND t.folded LIKE '%' || fold($2) || '%'
			UNION ALL
			SELECT 'screen', m.id, m.title, m.recorded_at, 0, s.id, 0, s.start_ms,
				coalesce(s.description, '') || ' ' || coalesce(s.visible_text, '')
			FROM scene s JOIN meeting m ON m.id = s.meeting_id
			WHERE m.account_id = $1 AND s.folded LIKE '%' || fold($2) || '%'
		) hits
		ORDER BY recorded_at DESC, meeting_id DESC, at_ms, kind
		OFFSET $3 LIMIT $4`, accountID, likeEscaper.Replace(query), offset, limit)
	if err != nil {
		return nil, fmt.Errorf("search library: %w", err)
	}
	defer rows.Close()
	var result []domain.SearchRow
	for rows.Next() {
		var row domain.SearchRow
		var kind string
		if err := rows.Scan(&kind, &row.Meeting.ID, &row.Meeting.Title, &row.Meeting.RecordedAt, &row.SegmentID, &row.SceneID, &row.SpeakerID, &row.AtMs, &row.Text); err != nil {
			return nil, fmt.Errorf("search library: %w", err)
		}
		row.Kind = domain.SearchKind(kind)
		result = append(result, row)
	}
	return result, rows.Err()
}

func (r *SearchRepository) Passages(ctx context.Context, accountID int64, question string, limit int) ([]domain.PassageHit, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, `
		WITH query AS (
			SELECT replace(plainto_tsquery('spanish_unaccent', $2)::text, ' & ', ' | ')::tsquery AS value
		)
		SELECT meeting_id, segment_id, scene_id FROM (
			SELECT m.id AS meeting_id, t.id AS segment_id, 0::bigint AS scene_id, ts_rank_cd(t.search, q.value) AS rank
			FROM transcript_segment t JOIN meeting m ON m.id = t.meeting_id, query q
			WHERE m.account_id = $1 AND m.status = 'ready' AND t.search @@ q.value
			UNION ALL
			SELECT m.id, 0, s.id, ts_rank_cd(s.search, q.value)
			FROM scene s JOIN meeting m ON m.id = s.meeting_id, query q
			WHERE m.account_id = $1 AND m.status = 'ready' AND s.search @@ q.value
		) hits
		ORDER BY rank DESC, meeting_id DESC, segment_id, scene_id LIMIT $3`, accountID, question, limit)
	if err != nil {
		return nil, fmt.Errorf("find passages: %w", err)
	}
	defer rows.Close()
	var hits []domain.PassageHit
	for rows.Next() {
		var hit domain.PassageHit
		if err := rows.Scan(&hit.MeetingID, &hit.SegmentID, &hit.SceneID); err != nil {
			return nil, fmt.Errorf("find passages: %w", err)
		}
		hits = append(hits, hit)
	}
	return hits, rows.Err()
}
