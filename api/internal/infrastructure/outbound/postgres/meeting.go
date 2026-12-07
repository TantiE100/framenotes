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

const meetingColumns = `id, account_id, title, source, recorded_at, status, stage, failure, duration_ms, has_video, has_audio,
	has_speech, width, height, waveform, speech_turns, summary, suggested_questions, notes_generated_at,
	transcript_edited_at, share_token, created_at, updated_at`

type turnRecord struct {
	StartMs int64 `json:"start_ms"`
	EndMs   int64 `json:"end_ms"`
	Group   int   `json:"group"`
}

type MeetingRepository struct {
	db *database.DB
}

func NewMeetingRepository(db *database.DB) *MeetingRepository {
	return &MeetingRepository{db: db}
}

func scanMeeting(row pgx.Row) (domain.Meeting, error) {
	var meeting domain.Meeting
	var source, status string
	var stage, failure, summary, shareToken *string
	var width, height *int32
	var waveform, turns, questions []byte
	err := row.Scan(&meeting.ID, &meeting.AccountID, &meeting.Title, &source, &meeting.RecordedAt, &status, &stage, &failure,
		&meeting.DurationMs, &meeting.HasVideo, &meeting.HasAudio, &meeting.HasSpeech, &width, &height, &waveform, &turns,
		&summary, &questions, &meeting.NotesGeneratedAt, &meeting.TranscriptEditedAt, &shareToken, &meeting.CreatedAt, &meeting.UpdatedAt)
	if err != nil {
		return domain.Meeting{}, err
	}
	meeting.Source, meeting.Status = domain.Source(source), domain.MeetingStatus(status)
	if stage != nil {
		meeting.Step = domain.Step(*stage)
	}
	meeting.Failure = deref(failure)
	meeting.Summary = summary
	meeting.ShareToken = deref(shareToken)
	if width != nil {
		meeting.Width = int(*width)
	}
	if height != nil {
		meeting.Height = int(*height)
	}
	if err := json.Unmarshal(waveform, &meeting.Waveform); err != nil {
		return domain.Meeting{}, fmt.Errorf("decode waveform: %w", err)
	}
	var records []turnRecord
	if err := json.Unmarshal(turns, &records); err != nil {
		return domain.Meeting{}, fmt.Errorf("decode speech turns: %w", err)
	}
	for _, record := range records {
		meeting.SpeechTurns = append(meeting.SpeechTurns, domain.SpeechTurn{StartMs: record.StartMs, EndMs: record.EndMs, Group: record.Group})
	}
	if err := json.Unmarshal(questions, &meeting.SuggestedQuestions); err != nil {
		return domain.Meeting{}, fmt.Errorf("decode suggested questions: %w", err)
	}
	return meeting, nil
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func nullableText(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func nullableNumber(value int) *int32 {
	if value == 0 {
		return nil
	}
	number := int32(value)
	return &number
}

func (r *MeetingRepository) one(ctx context.Context, action, query string, arguments ...any) (domain.Meeting, error) {
	meeting, err := scanMeeting(r.db.Conn(ctx).QueryRow(ctx, query, arguments...))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Meeting{}, domain.ErrMeetingNotFound
	}
	if err != nil {
		return domain.Meeting{}, fmt.Errorf("%s: %w", action, err)
	}
	return meeting, nil
}

func (r *MeetingRepository) many(ctx context.Context, action, query string, arguments ...any) ([]domain.Meeting, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, query, arguments...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", action, err)
	}
	defer rows.Close()
	var meetings []domain.Meeting
	for rows.Next() {
		meeting, err := scanMeeting(rows)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", action, err)
		}
		meetings = append(meetings, meeting)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", action, err)
	}
	return meetings, nil
}

func (r *MeetingRepository) change(ctx context.Context, action, query string, arguments ...any) error {
	tag, err := r.db.Conn(ctx).Exec(ctx, query, arguments...)
	if err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrMeetingNotFound
	}
	return nil
}

func (r *MeetingRepository) Create(ctx context.Context, draft domain.MeetingDraft) (domain.Meeting, error) {
	return r.one(ctx, "create meeting", `
		INSERT INTO meeting (account_id, title, source, recorded_at, status, stage, duration_ms, has_video, has_audio)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING `+meetingColumns,
		draft.AccountID, draft.Title, string(draft.Source), draft.RecordedAt, string(domain.MeetingStatusProcessing),
		string(domain.StepPrepare), draft.DurationMs, draft.HasVideo, draft.HasAudio)
}

func (r *MeetingRepository) Find(ctx context.Context, accountID, id int64) (domain.Meeting, error) {
	return r.one(ctx, "find meeting", `SELECT `+meetingColumns+` FROM meeting WHERE id = $1 AND account_id = $2`, id, accountID)
}

func (r *MeetingRepository) FindForUpdate(ctx context.Context, accountID, id int64) (domain.Meeting, error) {
	return r.one(ctx, "lock meeting", `SELECT `+meetingColumns+` FROM meeting WHERE id = $1 AND account_id = $2 FOR UPDATE`, id, accountID)
}

func (r *MeetingRepository) FindByShareToken(ctx context.Context, token string) (domain.Meeting, error) {
	meeting, err := r.one(ctx, "find shared meeting", `SELECT `+meetingColumns+` FROM meeting WHERE share_token = $1`, token)
	if errors.Is(err, domain.ErrMeetingNotFound) {
		return domain.Meeting{}, domain.ErrShareInvalid
	}
	return meeting, err
}

func (r *MeetingRepository) Get(ctx context.Context, id int64) (domain.Meeting, error) {
	return r.one(ctx, "get meeting", `SELECT `+meetingColumns+` FROM meeting WHERE id = $1`, id)
}

func (r *MeetingRepository) GetForUpdate(ctx context.Context, id int64) (domain.Meeting, error) {
	return r.one(ctx, "lock meeting", `SELECT `+meetingColumns+` FROM meeting WHERE id = $1 FOR UPDATE`, id)
}

func (r *MeetingRepository) List(ctx context.Context, accountID int64, after *domain.MeetingCursor, limit int) ([]domain.Meeting, error) {
	var recordedAt *time.Time
	var id int64
	if after != nil {
		recordedAt, id = &after.RecordedAt, after.ID
	}
	return r.many(ctx, "list meetings", `
		SELECT `+meetingColumns+` FROM meeting
		WHERE account_id = $1 AND ($2::timestamptz IS NULL OR (recorded_at, id) < ($2, $3))
		ORDER BY recorded_at DESC, id DESC LIMIT $4`, accountID, recordedAt, id, limit)
}

func (r *MeetingRepository) ListByIDs(ctx context.Context, accountID int64, ids []int64) ([]domain.Meeting, error) {
	return r.many(ctx, "list meetings by id", `
		SELECT `+meetingColumns+` FROM meeting WHERE account_id = $1 AND id = ANY($2)
		ORDER BY recorded_at DESC, id DESC`, accountID, ids)
}

func (r *MeetingRepository) ListReady(ctx context.Context, accountID int64, limit int) ([]domain.Meeting, error) {
	return r.many(ctx, "list ready meetings", `
		SELECT `+meetingColumns+` FROM meeting WHERE account_id = $1 AND status = 'ready'
		ORDER BY recorded_at DESC, id DESC LIMIT $2`, accountID, limit)
}

func (r *MeetingRepository) ListWithNotes(ctx context.Context, accountID int64, limit int) ([]domain.Meeting, error) {
	return r.many(ctx, "list meetings with notes", `
		SELECT `+meetingColumns+` FROM meeting WHERE account_id = $1 AND notes_generated_at IS NOT NULL
		ORDER BY recorded_at DESC, id DESC LIMIT $2`, accountID, limit)
}

func (r *MeetingRepository) ListProcessing(ctx context.Context) ([]domain.Meeting, error) {
	return r.many(ctx, "list processing meetings", `SELECT `+meetingColumns+` FROM meeting WHERE status = 'processing' ORDER BY id`)
}

func (r *MeetingRepository) UpdateTitle(ctx context.Context, id int64, title string) error {
	return r.change(ctx, "update meeting title", `UPDATE meeting SET title = $2, updated_at = NOW() WHERE id = $1`, id, title)
}

func marshal(value any) ([]byte, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("encode json: %w", err)
	}
	return encoded, nil
}

func (r *MeetingRepository) Advance(ctx context.Context, id int64, progress domain.Progress) error {
	var duration *int64
	var width, height *int32
	var waveform, turns []byte
	var err error
	if progress.Media != nil {
		duration = &progress.Media.DurationMs
		width, height = nullableNumber(progress.Media.Width), nullableNumber(progress.Media.Height)
		if waveform, err = marshal(progress.Media.Waveform); err != nil {
			return err
		}
	}
	if progress.Turns != nil {
		records := make([]turnRecord, 0, len(*progress.Turns))
		for _, turn := range *progress.Turns {
			records = append(records, turnRecord{StartMs: turn.StartMs, EndMs: turn.EndMs, Group: turn.Group})
		}
		if turns, err = marshal(records); err != nil {
			return err
		}
	}
	return r.change(ctx, "advance meeting", `
		UPDATE meeting SET
			stage = $2::text,
			status = CASE WHEN $2::text IS NULL THEN 'ready' ELSE 'processing' END,
			failure = NULL,
			duration_ms = COALESCE($3, duration_ms),
			width = COALESCE($4, width),
			height = COALESCE($5, height),
			waveform = COALESCE($6::jsonb, waveform),
			speech_turns = COALESCE($7::jsonb, speech_turns),
			has_speech = COALESCE($8, has_speech),
			updated_at = NOW()
		WHERE id = $1`, id, nullableText(string(progress.Next)), duration, width, height, waveform, turns, progress.HasSpeech)
}

func (r *MeetingRepository) Resume(ctx context.Context, id int64, step domain.Step) error {
	return r.change(ctx, "resume meeting", `
		UPDATE meeting SET status = 'processing', stage = $2, failure = NULL, updated_at = NOW() WHERE id = $1`, id, string(step))
}

func (r *MeetingRepository) MarkFailed(ctx context.Context, id int64, failure string) error {
	return r.change(ctx, "mark meeting failed", `UPDATE meeting SET status = 'failed', failure = $2, updated_at = NOW() WHERE id = $1`, id, failure)
}

func (r *MeetingRepository) SaveNotesSummary(ctx context.Context, id int64, summary string, questions []string, generatedAt time.Time) error {
	encoded, err := marshal(questions)
	if err != nil {
		return err
	}
	return r.change(ctx, "save notes summary", `
		UPDATE meeting SET summary = $2, suggested_questions = $3::jsonb, notes_generated_at = $4, updated_at = NOW() WHERE id = $1`,
		id, summary, encoded, generatedAt)
}

func (r *MeetingRepository) MarkTranscriptEdited(ctx context.Context, id int64, at time.Time) error {
	return r.change(ctx, "mark transcript edited", `UPDATE meeting SET transcript_edited_at = $2, updated_at = NOW() WHERE id = $1`, id, at)
}

func (r *MeetingRepository) SetShareToken(ctx context.Context, id int64, token string) error {
	return r.change(ctx, "set share token", `UPDATE meeting SET share_token = $2, updated_at = NOW() WHERE id = $1`, id, nullableText(token))
}

func (r *MeetingRepository) Delete(ctx context.Context, id int64) error {
	return r.change(ctx, "delete meeting", `DELETE FROM meeting WHERE id = $1`, id)
}
