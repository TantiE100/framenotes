package app

import (
	"context"
	"errors"
	"net/http"
	"time"

	"framenotes/api/internal/application/account"
	"framenotes/api/internal/application/agent"
	"framenotes/api/internal/application/asset"
	"framenotes/api/internal/application/calc"
	"framenotes/api/internal/application/dataset"
	"framenotes/api/internal/application/editing"
	"framenotes/api/internal/application/example"
	"framenotes/api/internal/application/export"
	"framenotes/api/internal/application/preference"
	"framenotes/api/internal/application/presentation"
	"framenotes/api/internal/application/shared"
	"framenotes/api/internal/application/source"
	"framenotes/api/internal/application/template"
	"framenotes/api/internal/application/upload"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
	"framenotes/api/internal/infrastructure/inbound/rest"
	"framenotes/api/internal/infrastructure/outbound/postgres"
	"framenotes/api/internal/platform/database"
	"framenotes/api/internal/platform/events"
	"framenotes/api/internal/platform/jobs"
	"framenotes/api/internal/platform/session"
)

const cleanupInterval = time.Hour

type Dependencies struct {
	DB            *database.DB
	Store         ports.FileStore
	PDF           ports.PDFReader
	DOCX          ports.DOCXReader
	Sheets        ports.SpreadsheetReader
	PPTX          ports.PresentationReader
	Renderer      ports.Renderer
	Model         ports.AgentModel
	Summarizer    ports.Summarizer
	Analyst       ports.Analyst
	Hasher        ports.PasswordHasher
	Examples      []example.Deck
	RelaxedLimits bool
	Now           func() time.Time
}

type Repositories struct {
	Accounts      *postgres.AccountRepository
	Presentations *postgres.PresentationRepository
	Slides        *postgres.SlideRepository
	Datasets      *postgres.DatasetRepository
	Sources       *postgres.SourceRepository
	Assets        *postgres.AssetRepository
	Uploads       *postgres.UploadRepository
	Templates     *postgres.TemplateRepository
	Preferences   *postgres.PreferenceRepository
	Revisions     *postgres.RevisionRepository
	Agent         *postgres.AgentRepository
}

type App struct {
	Queue         *jobs.Queue
	Hub           *events.Hub
	Accounts      *account.Service
	Presentations *presentation.Service
	Agent         *agent.Service
	Uploads       *upload.Service
	Sources       *source.Service
	Datasets      *dataset.Service
	Assets        *asset.Service
	Templates     *template.Service
	Preferences   *preference.Service
	Exports       *export.Service
	Editing       *editing.Service
	Calc          *calc.Service
	Repositories  Repositories
	handler       http.Handler
}

func New(d Dependencies) (*App, error) {
	db := d.DB
	accounts := postgres.NewAccountRepository(db)
	presentations := postgres.NewPresentationRepository(db)
	slides := postgres.NewSlideRepository(db)
	revisions := postgres.NewRevisionRepository(db)
	sourcesRepo := postgres.NewSourceRepository(db)
	datasets := postgres.NewDatasetRepository(db)
	assets := postgres.NewAssetRepository(db)
	uploads := postgres.NewUploadRepository(db)
	exports := postgres.NewExportRepository(db)
	templates := postgres.NewTemplateRepository(db)
	preferences := postgres.NewPreferenceRepository(db)
	agentRepo := postgres.NewAgentRepository(db)
	querier := postgres.NewDataQuerier(db)

	queue := jobs.New()
	hub := events.NewHub()
	editor := editing.New(presentations, slides, revisions, d.Now)
	calculator := calc.New(datasets, querier)
	uploadSvc := upload.New(uploads, d.Store, d.PDF, d.DOCX, d.Sheets, d.PPTX, d.Now)
	assetSvc := asset.New(assets, d.Store)
	sourceSvc := source.New(sourcesRepo, slides, d.Store, d.PDF, d.DOCX, d.Summarizer, queue, editor)
	datasetSvc := dataset.New(datasets, slides, d.Store, d.Sheets, d.Analyst, queue, calculator, editor)
	templateSvc := template.New(templates, assets, accounts, d.Store, d.PPTX, presentations, editor)
	preferenceSvc := preference.New(preferences, agentRepo, presentations)
	exportSvc := &export.Service{Presentations: presentations, Slides: slides, Accounts: accounts, Exports: exports, Assets: assetSvc, Store: d.Store, Renderer: d.Renderer, Jobs: queue, Now: d.Now}
	agentSvc := agent.New(agent.Dependencies{
		Tx: db, Presentations: presentations, Slides: slides, Agent: agentRepo, Sources: sourcesRepo, Datasets: datasets, Preferences: preferences, Templates: templates,
		Revisions: revisions, Assets: assets, Model: d.Model, Events: hub, Jobs: queue, Editing: editor, Calc: calculator, Source: sourceSvc, Template: templateSvc, Now: d.Now,
	})
	presentationSvc := presentation.New(presentation.Dependencies{
		Tx: db, Presentations: presentations, Slides: slides, Agent: agentRepo, Sources: sourcesRepo, Datasets: datasets, Assets: assets, Exports: exports, Templates: templates,
		Store: d.Store, Revisions: revisions, Editing: editor, Calc: calculator, Upload: uploadSvc, Source: sourceSvc, Dataset: datasetSvc, Asset: assetSvc, Template: templateSvc, Runs: agentSvc, Now: d.Now,
	})
	accountSvc := account.New(accounts, d.Hasher)

	queue.Handle(domain.JobKindRun, jobs.LaneAgent, agentSvc.Execute)
	queue.Handle(domain.JobKindFindings, jobs.LaneAgent, datasetSvc.Findings)
	queue.Handle(domain.JobKindSummary, jobs.LaneIngest, sourceSvc.Summarize)
	queue.Handle(domain.JobKindExport, jobs.LaneExports, exportSvc.Render)

	lookup := func(ctx context.Context, id int64) (session.Identity, bool, error) {
		if _, err := accounts.Find(ctx, id); err != nil {
			if errors.Is(err, domain.ErrAccountNotFound) {
				return session.Identity{}, false, nil
			}
			return session.Identity{}, false, err
		}
		return session.Identity{AccountID: id}, true, nil
	}
	api := &rest.API{
		RelaxedLimits: d.RelaxedLimits, Pinger: db, Sessions: session.NewManager(postgres.NewSessionRepository(db), lookup), Accounts: accountSvc, Uploads: uploadSvc, Presentations: presentationSvc,
		Agent: agentSvc, Hub: hub, Sources: sourceSvc, Datasets: datasetSvc, Assets: assetSvc, Templates: templateSvc, Preferences: preferenceSvc, Exports: exportSvc,
		Shared:   &shared.Service{Presentations: presentations, Slides: slides, Assets: assetSvc},
		Examples: example.New(d.Examples, presentations, slides, templates, db),
	}
	return &App{
		Queue: queue, Hub: hub, Accounts: accountSvc, Presentations: presentationSvc, Agent: agentSvc, Uploads: uploadSvc, Sources: sourceSvc, Datasets: datasetSvc, Assets: assetSvc,
		Templates: templateSvc, Preferences: preferenceSvc, Exports: exportSvc, Editing: editor, Calc: calculator,
		Repositories: Repositories{Accounts: accounts, Presentations: presentations, Slides: slides, Datasets: datasets, Sources: sourcesRepo, Assets: assets, Uploads: uploads, Templates: templates, Preferences: preferences, Revisions: revisions, Agent: agentRepo},
		handler:      api.Handler(),
	}, nil
}

func (a *App) Handler() http.Handler {
	return a.handler
}

func (a *App) Start(ctx context.Context) error {
	if err := a.Templates.SyncBuiltin(ctx); err != nil {
		return err
	}
	if err := a.Agent.Recover(ctx); err != nil {
		return err
	}
	a.Queue.Start(ctx)
	if err := a.resume(ctx); err != nil {
		return err
	}
	go a.clean(ctx)
	return nil
}

func (a *App) resume(ctx context.Context) error {
	pending := map[domain.JobKind]func(context.Context) ([]int64, error){
		domain.JobKindSummary:  a.Sources.Pending,
		domain.JobKindFindings: a.Datasets.Pending,
		domain.JobKindExport:   a.Exports.Pending,
	}
	for kind, list := range pending {
		ids, err := list(ctx)
		if err != nil {
			return err
		}
		for _, id := range ids {
			a.Queue.Enqueue(ctx, domain.Job{Kind: kind, ID: id})
		}
	}
	return nil
}

func (a *App) clean(ctx context.Context) {
	ticker := time.NewTicker(cleanupInterval)
	defer ticker.Stop()
	for {
		_ = a.Uploads.CleanExpired(ctx)
		_ = a.Exports.CleanExpired(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (a *App) Stop() {
	a.Queue.Stop()
}
