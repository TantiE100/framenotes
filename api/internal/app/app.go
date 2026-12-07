package app

import (
	"context"
	"errors"
	"io"
	"net/http"
	"time"

	"framenotes/api/internal/application/account"
	"framenotes/api/internal/application/ask"
	"framenotes/api/internal/application/clip"
	"framenotes/api/internal/application/meeting"
	"framenotes/api/internal/application/notes"
	"framenotes/api/internal/application/processing"
	"framenotes/api/internal/application/search"
	"framenotes/api/internal/application/shared"
	"framenotes/api/internal/application/task"
	"framenotes/api/internal/application/transcript"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
	"framenotes/api/internal/infrastructure/inbound/rest"
	"framenotes/api/internal/infrastructure/outbound/postgres"
	"framenotes/api/internal/platform/database"
	"framenotes/api/internal/platform/jobs"
	"framenotes/api/internal/platform/session"
)

type Dependencies struct {
	DB          *database.DB
	Store       ports.MediaStore
	Processor   ports.MediaProcessor
	Diarizer    ports.Diarizer
	Transcriber ports.Transcriber
	Describer   ports.SceneDescriber
	Writer      ports.NoteWriter
	Finder      ports.FollowUpFinder
	Answerer    ports.Answerer
	Hasher      ports.PasswordHasher
	Random      io.Reader
	Now         func() time.Time
}

type App struct {
	queue      *jobs.Queue
	processing *processing.Service
	handler    http.Handler
}

func New(dependencies Dependencies) (*App, error) {
	db := dependencies.DB
	accounts := postgres.NewAccountRepository(db)
	meetings := postgres.NewMeetingRepository(db)
	speakers := postgres.NewSpeakerRepository(db)
	segments := postgres.NewSegmentRepository(db)
	scenes := postgres.NewSceneRepository(db)
	notesRepository := postgres.NewNotesRepository(db)
	tasks := postgres.NewTaskRepository(db)
	followUps := postgres.NewFollowUpRepository(db)
	clips := postgres.NewClipRepository(db)
	searchRepository := postgres.NewSearchRepository(db)
	queue := jobs.New()

	processor := processing.NewService(processing.Dependencies{
		Meetings: meetings, Speakers: speakers, Segments: segments, Scenes: scenes, Notes: notesRepository, Tasks: tasks, FollowUps: followUps, Clips: clips,
		Store: dependencies.Store, Processor: dependencies.Processor, Diarizer: dependencies.Diarizer, Transcriber: dependencies.Transcriber,
		Describer: dependencies.Describer, Writer: dependencies.Writer, Finder: dependencies.Finder, Queue: queue, Tx: db, Now: dependencies.Now,
	})
	bind(queue, processor)

	lookup := func(ctx context.Context, id int64) (session.Identity, bool, error) {
		if _, err := accounts.Find(ctx, id); err != nil {
			if errors.Is(err, domain.ErrAccountNotFound) {
				return session.Identity{}, false, nil
			}
			return session.Identity{}, false, err
		}
		return session.Identity{AccountID: id}, true, nil
	}

	handler := rest.NewRouter(rest.Dependencies{
		Accounts: account.NewService(accounts, dependencies.Hasher),
		Meetings: meeting.NewService(meeting.Dependencies{
			Meetings: meetings, Speakers: speakers, Scenes: scenes, Store: dependencies.Store, Processor: dependencies.Processor,
			Queue: queue, Tx: db, Now: dependencies.Now, Random: dependencies.Random,
		}),
		Transcript: transcript.NewService(transcript.Dependencies{Meetings: meetings, Speakers: speakers, Segments: segments, Tx: db, Now: dependencies.Now}),
		Notes: notes.NewService(notes.Dependencies{
			Meetings: meetings, Speakers: speakers, Notes: notesRepository, Tasks: tasks, FollowUps: followUps, Queue: queue, Tx: db,
		}),
		Tasks:  task.NewService(task.Dependencies{Meetings: meetings, Speakers: speakers, Tasks: tasks, FollowUps: followUps, Tx: db, Now: dependencies.Now}),
		Search: search.NewService(searchRepository, meetings, speakers),
		Ask: ask.NewService(ask.Dependencies{
			Meetings: meetings, Speakers: speakers, Segments: segments, Scenes: scenes, Notes: notesRepository, Tasks: tasks, Search: searchRepository, Answerer: dependencies.Answerer,
		}),
		Clips: clip.NewService(clip.Dependencies{
			Meetings: meetings, Segments: segments, Clips: clips, Store: dependencies.Store, Queue: queue, Tx: db, Random: dependencies.Random,
		}),
		Shared:   shared.NewService(meetings, clips),
		Sessions: session.NewManager(postgres.NewSessionRepository(db), lookup),
		Database: db,
	})
	return &App{queue: queue, processing: processor, handler: handler}, nil
}

func bind(queue *jobs.Queue, processor *processing.Service) {
	lanes := map[domain.Step]jobs.Lane{
		domain.StepPrepare:        jobs.LaneMedia,
		domain.StepDiarize:        jobs.LaneMedia,
		domain.StepTranscribe:     jobs.LaneMedia,
		domain.StepDetectScenes:   jobs.LaneMedia,
		domain.StepDescribeScenes: jobs.LaneAI,
		domain.StepWriteNotes:     jobs.LaneAI,
		domain.StepFollowUp:       jobs.LaneAI,
	}
	for step, lane := range lanes {
		queue.Handle(domain.JobKind(step), lane, processor.Handler(step))
	}
	queue.Handle(domain.JobKindRenderClip, jobs.LaneClips, processor.RenderClip)
}

func (a *App) Handler() http.Handler {
	return a.handler
}

func (a *App) Start(ctx context.Context) error {
	a.queue.Start(ctx)
	return a.processing.Resume(ctx)
}

func (a *App) Stop() {
	a.queue.Stop()
}
