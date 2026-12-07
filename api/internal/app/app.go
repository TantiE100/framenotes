package app

import (
	"context"
	"io"
	"net/http"

	"framenotes/api/internal/application/assistant"
	"framenotes/api/internal/application/comment"
	"framenotes/api/internal/application/editor"
	"framenotes/api/internal/application/project"
	"framenotes/api/internal/application/task"
	"framenotes/api/internal/application/verification"
	"framenotes/api/internal/application/version"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
	"framenotes/api/internal/infrastructure/inbound/rest"
	"framenotes/api/internal/infrastructure/outbound/bcrypt"
	"framenotes/api/internal/infrastructure/outbound/postgres"
	"framenotes/api/internal/platform/database"
	"framenotes/api/internal/platform/httpx"
	"framenotes/api/internal/platform/jobs"
	"framenotes/api/internal/platform/session"
)

type Dependencies struct {
	DB          *database.DB
	Media       ports.MediaStore
	Processor   ports.MediaProcessor
	Transcriber ports.Transcriber
	Writer      ports.TaskWriter
	Verifier    ports.ChangeVerifier
	Assistant   ports.Assistant
	BcryptCost  int
	Random      io.Reader
}

type App struct {
	router   *httpx.Router
	queue    *jobs.Queue
	versions *version.UseCase
	tasks    *task.UseCase
	checks   *verification.UseCase
}

func New(dependencies Dependencies) (*App, error) {
	db := dependencies.DB
	editorRepository := postgres.NewEditorRepository(db)
	sessionRepository := postgres.NewSessionRepository(db)
	projectRepository := postgres.NewProjectRepository(db)
	versionRepository := postgres.NewVersionRepository(db)
	commentRepository := postgres.NewCommentRepository(db)
	taskRepository := postgres.NewTaskRepository(db)
	verificationRepository := postgres.NewVerificationRepository(db)
	transcriptRepository := postgres.NewTranscriptRepository(db)
	queue := jobs.New()

	editors, err := editor.NewUseCase(editorRepository, bcrypt.NewHasher(dependencies.BcryptCost), dependencies.Random)
	if err != nil {
		return nil, err
	}
	projects := project.NewUseCase(projectRepository, versionRepository, dependencies.Random)
	versions := version.NewUseCase(version.Dependencies{
		Transactor: db, Projects: projectRepository, Versions: versionRepository, Comments: commentRepository,
		Tasks: taskRepository, Verifications: verificationRepository, Transcripts: transcriptRepository,
		Media: dependencies.Media, Processor: dependencies.Processor, Transcriber: dependencies.Transcriber, Queue: queue,
	})
	comments := comment.NewUseCase(comment.Dependencies{
		Transactor: db, Projects: projectRepository, Versions: versionRepository, Comments: commentRepository,
	})
	tasks := task.NewUseCase(task.Dependencies{
		Transactor: db, Projects: projectRepository, Versions: versionRepository, Comments: commentRepository,
		Tasks: taskRepository, Verifications: verificationRepository, Media: dependencies.Media,
		Processor: dependencies.Processor, Writer: dependencies.Writer, Queue: queue,
	})
	checks := verification.NewUseCase(verification.Dependencies{
		Transactor: db, Versions: versionRepository, Comments: commentRepository, Tasks: taskRepository,
		Verifications: verificationRepository, Transcripts: transcriptRepository, Media: dependencies.Media,
		Processor: dependencies.Processor, Verifier: dependencies.Verifier, Queue: queue,
	})
	assistants := assistant.NewUseCase(assistant.Dependencies{
		Projects: projectRepository, Versions: versionRepository, Comments: commentRepository, Tasks: taskRepository,
		Verifications: verificationRepository, Transcripts: transcriptRepository, Assistant: dependencies.Assistant,
	})

	queue.Handle(domain.JobKindProcessVersion, jobs.LaneMedia, versions.Process)
	queue.Handle(domain.JobKindGenerateTasks, jobs.LaneAI, tasks.Generate)
	queue.Handle(domain.JobKindVerifyTask, jobs.LaneAI, checks.Verify)

	sessions := session.NewManager(sessionRepository, rest.NewSessionLookup(editors))
	limiters := rest.NewLimiters()
	router := httpx.NewRouter()
	router.TranslateErrors(rest.TranslateFailures)
	rest.RegisterRoutes(router, rest.NewAccess(sessions, limiters, projects), rest.Handlers{
		Health:    rest.NewHealthHandler(),
		Ready:     rest.NewReadyHandler(db),
		Auth:      rest.NewAuthHandler(editors, sessions, limiters.Logins),
		Project:   rest.NewProjectHandler(projects),
		Version:   rest.NewVersionHandler(versions),
		Comment:   rest.NewCommentHandler(comments),
		Task:      rest.NewTaskHandler(tasks, checks),
		Assistant: rest.NewAssistantHandler(assistants),
	})
	return &App{router: router, queue: queue, versions: versions, tasks: tasks, checks: checks}, nil
}

func (a *App) Start(ctx context.Context) error {
	a.queue.Start(ctx)
	for _, recover := range []func(context.Context) error{a.versions.Recover, a.tasks.Recover, a.checks.Recover} {
		if err := recover(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (a *App) Stop() {
	a.queue.Stop()
}

func (a *App) Handler() http.Handler {
	return a.router.Handler()
}
