package postgres

import (
	"context"
	"testing"
	"time"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/database"
	"framenotes/api/internal/platform/database/databasetest"
)

type fixture struct {
	db       *database.DB
	accounts *AccountRepository
	meetings *MeetingRepository
	speakers *SpeakerRepository
	segments *SegmentRepository
	scenes   *SceneRepository
	notes    *NotesRepository
	tasks    *TaskRepository
	followUp *FollowUpRepository
	clips    *ClipRepository
	search   *SearchRepository
	sessions *SessionRepository
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	db := databasetest.NewDB(t)
	return fixture{
		db: db, accounts: NewAccountRepository(db), meetings: NewMeetingRepository(db), speakers: NewSpeakerRepository(db),
		segments: NewSegmentRepository(db), scenes: NewSceneRepository(db), notes: NewNotesRepository(db), tasks: NewTaskRepository(db),
		followUp: NewFollowUpRepository(db), clips: NewClipRepository(db), search: NewSearchRepository(db), sessions: NewSessionRepository(db),
	}
}

func (f fixture) account(t *testing.T, email string) domain.Account {
	t.Helper()
	account, err := f.accounts.Create(context.Background(), domain.AccountProfile{Name: "Ana", Email: email}, "hash")
	if err != nil {
		t.Fatal(err)
	}
	return account
}

func (f fixture) meeting(t *testing.T, accountID int64, title string, recordedAt time.Time) domain.Meeting {
	t.Helper()
	meeting, err := f.meetings.Create(context.Background(), domain.MeetingDraft{
		AccountID: accountID, Title: title, Source: domain.SourceUpload, RecordedAt: recordedAt, DurationMs: 60000, HasVideo: true, HasAudio: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	return meeting
}

func word(text string, start, end int64) domain.Word {
	return domain.Word{Text: text, StartMs: start, EndMs: end}
}

func (f fixture) transcript(t *testing.T, meetingID int64) ([]domain.Speaker, []domain.Segment) {
	t.Helper()
	ctx := context.Background()
	err := f.segments.ReplaceTranscript(ctx, meetingID, []domain.SegmentDraft{
		{Number: 1, Words: []domain.Word{word("Hola", 0, 500), word("soy", 500, 900), word("Lucía.", 900, 1500)}},
		{Number: 2, Words: []domain.Word{word("Yo", 2000, 2300), word("soy", 2300, 2600), word("Martín.", 2600, 3200)}},
		{Number: 1, Words: []domain.Word{word("Las", 4000, 4200), word("ventas", 4200, 4800), word("de", 4800, 4900), word("campaña", 4900, 5500)}},
	})
	if err != nil {
		t.Fatal(err)
	}
	speakers, err := f.speakers.ListByMeeting(ctx, meetingID)
	if err != nil {
		t.Fatal(err)
	}
	segments, err := f.segments.ListByMeeting(ctx, meetingID)
	if err != nil {
		t.Fatal(err)
	}
	return speakers, segments
}

var base = time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC)
