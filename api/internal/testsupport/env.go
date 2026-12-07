package testsupport

import (
	"context"
	"testing"
	"time"

	"framenotes/api/internal/infrastructure/outbound/filesystem"
	"framenotes/api/internal/infrastructure/outbound/postgres"
	"framenotes/api/internal/platform/database"
	"framenotes/api/internal/platform/database/databasetest"
)

var BaseTime = time.Date(2026, 12, 8, 15, 0, 0, 0, time.UTC)

type Env struct {
	DB          *database.DB
	Accounts    *postgres.AccountRepository
	Sessions    *postgres.SessionRepository
	Meetings    *postgres.MeetingRepository
	Speakers    *postgres.SpeakerRepository
	Segments    *postgres.SegmentRepository
	Scenes      *postgres.SceneRepository
	Notes       *postgres.NotesRepository
	Tasks       *postgres.TaskRepository
	FollowUps   *postgres.FollowUpRepository
	Clips       *postgres.ClipRepository
	Search      *postgres.SearchRepository
	Store       *filesystem.Store
	Root        string
	Queue       *Queue
	Hasher      Hasher
	Processor   *Processor
	Diarizer    *Diarizer
	Transcriber *Transcriber
	Describer   *Describer
	Writer      *Writer
	Finder      *Finder
	Answerer    *Answerer
	Now         time.Time
}

func (e *Env) Clock() time.Time {
	return e.Now
}

func NewEnv(t *testing.T) *Env {
	t.Helper()
	db := databasetest.NewDB(t)
	root := t.TempDir()
	return &Env{
		DB: db, Accounts: postgres.NewAccountRepository(db), Sessions: postgres.NewSessionRepository(db),
		Meetings: postgres.NewMeetingRepository(db), Speakers: postgres.NewSpeakerRepository(db), Segments: postgres.NewSegmentRepository(db),
		Scenes: postgres.NewSceneRepository(db), Notes: postgres.NewNotesRepository(db), Tasks: postgres.NewTaskRepository(db),
		FollowUps: postgres.NewFollowUpRepository(db), Clips: postgres.NewClipRepository(db), Search: postgres.NewSearchRepository(db),
		Store: filesystem.NewStore(root), Root: root, Queue: &Queue{}, Processor: NewProcessor(), Diarizer: &Diarizer{}, Transcriber: &Transcriber{},
		Describer: &Describer{}, Writer: &Writer{}, Finder: &Finder{}, Answerer: &Answerer{}, Now: BaseTime,
	}
}

func (e *Env) Break(t *testing.T, table string) {
	t.Helper()
	if _, err := e.DB.Conn(context.Background()).Exec(context.Background(), "DROP TABLE "+table+" CASCADE"); err != nil {
		t.Fatal(err)
	}
}
