package postgres

import (
	"context"
	"errors"
	"fmt"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/database"

	"github.com/jackc/pgx/v5"
)

const speakerColumns = `s.id, s.meeting_id, s.number, s.name, s.created_at, s.updated_at,
	(SELECT count(*) FROM transcript_segment t WHERE t.speaker_id = s.id)`

type SpeakerRepository struct {
	db *database.DB
}

func NewSpeakerRepository(db *database.DB) *SpeakerRepository {
	return &SpeakerRepository{db: db}
}

func scanSpeaker(row pgx.Row) (domain.Speaker, error) {
	var speaker domain.Speaker
	var name *string
	var number int32
	var count int64
	if err := row.Scan(&speaker.ID, &speaker.MeetingID, &number, &name, &speaker.CreatedAt, &speaker.UpdatedAt, &count); err != nil {
		return domain.Speaker{}, err
	}
	speaker.Number, speaker.Name, speaker.SegmentCount = int(number), deref(name), int(count)
	return speaker, nil
}

func (r *SpeakerRepository) list(ctx context.Context, meetingIDs []int64) ([]domain.Speaker, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, `
		SELECT `+speakerColumns+` FROM speaker s WHERE s.meeting_id = ANY($1) ORDER BY s.meeting_id, s.number`, meetingIDs)
	if err != nil {
		return nil, fmt.Errorf("list speakers: %w", err)
	}
	defer rows.Close()
	var speakers []domain.Speaker
	for rows.Next() {
		speaker, err := scanSpeaker(rows)
		if err != nil {
			return nil, fmt.Errorf("list speakers: %w", err)
		}
		speakers = append(speakers, speaker)
	}
	return speakers, rows.Err()
}

func (r *SpeakerRepository) ListByMeeting(ctx context.Context, meetingID int64) ([]domain.Speaker, error) {
	return r.list(ctx, []int64{meetingID})
}

func (r *SpeakerRepository) ListByMeetings(ctx context.Context, meetingIDs []int64) ([]domain.Speaker, error) {
	return r.list(ctx, meetingIDs)
}

func (r *SpeakerRepository) Find(ctx context.Context, accountID, meetingID, id int64) (domain.Speaker, error) {
	speaker, err := scanSpeaker(r.db.Conn(ctx).QueryRow(ctx, `
		SELECT `+speakerColumns+` FROM speaker s JOIN meeting m ON m.id = s.meeting_id
		WHERE s.id = $1 AND s.meeting_id = $2 AND m.account_id = $3`, id, meetingID, accountID))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Speaker{}, domain.ErrSpeakerNotFound
	}
	if err != nil {
		return domain.Speaker{}, fmt.Errorf("find speaker: %w", err)
	}
	return speaker, nil
}

func (r *SpeakerRepository) Create(ctx context.Context, meetingID int64, number int) (domain.Speaker, error) {
	var id int64
	if err := r.db.Conn(ctx).QueryRow(ctx, `INSERT INTO speaker (meeting_id, number) VALUES ($1, $2) RETURNING id`, meetingID, number).Scan(&id); err != nil {
		return domain.Speaker{}, fmt.Errorf("create speaker: %w", err)
	}
	speaker, err := scanSpeaker(r.db.Conn(ctx).QueryRow(ctx, `SELECT `+speakerColumns+` FROM speaker s WHERE s.id = $1`, id))
	if err != nil {
		return domain.Speaker{}, fmt.Errorf("create speaker: %w", err)
	}
	return speaker, nil
}

func (r *SpeakerRepository) Rename(ctx context.Context, id int64, name string) error {
	tag, err := r.db.Conn(ctx).Exec(ctx, `UPDATE speaker SET name = $2, updated_at = NOW() WHERE id = $1`, id, nullableText(name))
	if err != nil {
		return fmt.Errorf("rename speaker: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrSpeakerNotFound
	}
	return nil
}

const suggestionColumns = `g.id, g.speaker_id, g.segment_id, g.name, g.status, t.start_ms`

func scanSuggestion(row pgx.Row) (domain.SpeakerSuggestion, error) {
	var suggestion domain.SpeakerSuggestion
	var status string
	if err := row.Scan(&suggestion.ID, &suggestion.SpeakerID, &suggestion.SegmentID, &suggestion.Name, &status, &suggestion.AtMs); err != nil {
		return domain.SpeakerSuggestion{}, err
	}
	suggestion.Status = domain.SuggestionStatus(status)
	return suggestion, nil
}

func (r *SpeakerRepository) ListSuggestions(ctx context.Context, meetingID int64) ([]domain.SpeakerSuggestion, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, `
		SELECT `+suggestionColumns+` FROM speaker_suggestion g
		JOIN speaker s ON s.id = g.speaker_id JOIN transcript_segment t ON t.id = g.segment_id
		WHERE s.meeting_id = $1 ORDER BY g.id`, meetingID)
	if err != nil {
		return nil, fmt.Errorf("list suggestions: %w", err)
	}
	defer rows.Close()
	var suggestions []domain.SpeakerSuggestion
	for rows.Next() {
		suggestion, err := scanSuggestion(rows)
		if err != nil {
			return nil, fmt.Errorf("list suggestions: %w", err)
		}
		suggestions = append(suggestions, suggestion)
	}
	return suggestions, rows.Err()
}

func (r *SpeakerRepository) FindSuggestion(ctx context.Context, accountID, meetingID, speakerID, id int64) (domain.SpeakerSuggestion, error) {
	suggestion, err := scanSuggestion(r.db.Conn(ctx).QueryRow(ctx, `
		SELECT `+suggestionColumns+` FROM speaker_suggestion g
		JOIN speaker s ON s.id = g.speaker_id JOIN meeting m ON m.id = s.meeting_id
		JOIN transcript_segment t ON t.id = g.segment_id
		WHERE g.id = $1 AND g.speaker_id = $2 AND s.meeting_id = $3 AND m.account_id = $4`, id, speakerID, meetingID, accountID))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.SpeakerSuggestion{}, domain.ErrSuggestionNotFound
	}
	if err != nil {
		return domain.SpeakerSuggestion{}, fmt.Errorf("find suggestion: %w", err)
	}
	return suggestion, nil
}

func (r *SpeakerRepository) DismissedNames(ctx context.Context, meetingID int64) (map[int64][]string, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, `
		SELECT g.speaker_id, g.name FROM speaker_suggestion g JOIN speaker s ON s.id = g.speaker_id
		WHERE s.meeting_id = $1 AND g.status = 'dismissed'`, meetingID)
	if err != nil {
		return nil, fmt.Errorf("list dismissed names: %w", err)
	}
	defer rows.Close()
	names := map[int64][]string{}
	for rows.Next() {
		var speakerID int64
		var name string
		if err := rows.Scan(&speakerID, &name); err != nil {
			return nil, fmt.Errorf("list dismissed names: %w", err)
		}
		names[speakerID] = append(names[speakerID], domain.Fold(name))
	}
	return names, rows.Err()
}

func (r *SpeakerRepository) SetSuggestionStatus(ctx context.Context, id int64, status domain.SuggestionStatus) error {
	if _, err := r.db.Conn(ctx).Exec(ctx, `UPDATE speaker_suggestion SET status = $2 WHERE id = $1`, id, string(status)); err != nil {
		return fmt.Errorf("set suggestion status: %w", err)
	}
	return nil
}

func (r *SpeakerRepository) DismissPending(ctx context.Context, speakerID int64) error {
	if _, err := r.db.Conn(ctx).Exec(ctx, `UPDATE speaker_suggestion SET status = 'dismissed' WHERE speaker_id = $1 AND status = 'pending'`, speakerID); err != nil {
		return fmt.Errorf("dismiss pending suggestions: %w", err)
	}
	return nil
}
