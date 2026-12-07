package presentation

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"

	"framenotes/api/internal/application/asset"
	"framenotes/api/internal/application/calc"
	"framenotes/api/internal/application/dataset"
	"framenotes/api/internal/application/editing"
	"framenotes/api/internal/application/source"
	"framenotes/api/internal/application/template"
	"framenotes/api/internal/application/upload"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

type Runs interface {
	Create(ctx context.Context, presentation domain.Presentation, kind domain.RunKind, request string, selection *domain.Selection, confirmed bool) (domain.Run, error)
	Dispatch(ctx context.Context, run domain.Run)
}

type Service struct {
	tx            ports.Transactor
	presentations ports.PresentationRepository
	slides        ports.SlideRepository
	agent         ports.AgentRepository
	sources       ports.SourceRepository
	datasets      ports.DatasetRepository
	assets        ports.AssetRepository
	exports       ports.ExportRepository
	templates     ports.TemplateRepository
	store         ports.FileStore
	revisionsRepo ports.RevisionRepository
	editing       *editing.Service
	calc          *calc.Service
	uploadSvc     *upload.Service
	sourceSvc     *source.Service
	datasetSvc    *dataset.Service
	assetSvc      *asset.Service
	templateSvc   *template.Service
	runs          Runs
	now           func() time.Time
}

type Dependencies struct {
	Tx            ports.Transactor
	Presentations ports.PresentationRepository
	Slides        ports.SlideRepository
	Agent         ports.AgentRepository
	Sources       ports.SourceRepository
	Datasets      ports.DatasetRepository
	Assets        ports.AssetRepository
	Exports       ports.ExportRepository
	Templates     ports.TemplateRepository
	Store         ports.FileStore
	Revisions     ports.RevisionRepository
	Editing       *editing.Service
	Calc          *calc.Service
	Upload        *upload.Service
	Source        *source.Service
	Dataset       *dataset.Service
	Asset         *asset.Service
	Template      *template.Service
	Runs          Runs
	Now           func() time.Time
}

func New(d Dependencies) *Service {
	return &Service{
		tx: d.Tx, presentations: d.Presentations, slides: d.Slides, agent: d.Agent, sources: d.Sources, datasets: d.Datasets, assets: d.Assets, exports: d.Exports, templates: d.Templates,
		store: d.Store, revisionsRepo: d.Revisions, editing: d.Editing, calc: d.Calc, uploadSvc: d.Upload, sourceSvc: d.Source, datasetSvc: d.Dataset, assetSvc: d.Asset, templateSvc: d.Template, runs: d.Runs, now: d.Now,
	}
}

type View struct {
	Presentation domain.Presentation
	Slides       []domain.Slide
	Can          domain.Can
	UndoLabel    *string
	RedoLabel    *string
	ActiveRun    *domain.Run
}

func (s *Service) View(ctx context.Context, presentation domain.Presentation) (View, error) {
	slides, err := s.slides.List(ctx, presentation.ID)
	if err != nil {
		return View{}, err
	}
	active, err := s.agent.ActiveRun(ctx, presentation.ID)
	if err != nil {
		return View{}, err
	}
	undo, redo, err := s.editing.Labels(ctx, presentation.ID)
	if err != nil {
		return View{}, err
	}
	return View{Presentation: presentation, Slides: slides, Can: domain.ComputeCan(active, undo != nil, redo != nil), UndoLabel: undo, RedoLabel: redo, ActiveRun: active}, nil
}

func (s *Service) Get(ctx context.Context, accountID, id int64) (View, error) {
	presentation, err := s.presentations.Find(ctx, accountID, id)
	if err != nil {
		return View{}, err
	}
	return s.View(ctx, presentation)
}

func (s *Service) Find(ctx context.Context, accountID, id int64) (domain.Presentation, error) {
	return s.presentations.Find(ctx, accountID, id)
}

type UploadRef struct {
	UploadID int64
	Sheet    *string
}

type attached struct {
	sources  []int64
	datasets []int64
}

func (s *Service) attach(ctx context.Context, presentation domain.Presentation, refs []UploadRef) (attached, error) {
	var result attached
	for _, ref := range refs {
		found, err := s.uploadSvc.Find(ctx, presentation.AccountID, ref.UploadID)
		if err != nil {
			return attached{}, err
		}
		switch found.Kind {
		case domain.UploadSource:
			created, err := s.sourceSvc.Attach(ctx, presentation, found)
			if err != nil {
				return attached{}, err
			}
			result.sources = append(result.sources, created.ID)
		case domain.UploadDataset:
			created, err := s.datasetSvc.Attach(ctx, presentation, found, ref.Sheet)
			if err != nil {
				return attached{}, err
			}
			result.datasets = append(result.datasets, created.ID)
			continue
		case domain.UploadImage:
			if _, err := s.assetSvc.Attach(ctx, presentation, found); err != nil {
				return attached{}, err
			}
			continue
		default:
			return attached{}, domain.ErrUploadKind
		}
		if err := s.uploadSvc.Consume(ctx, found); err != nil {
			return attached{}, err
		}
	}
	return result, nil
}

func (s *Service) afterAttach(ctx context.Context, items attached) {
	for _, id := range items.sources {
		s.sourceSvc.Enqueue(ctx, id)
	}
	for _, id := range items.datasets {
		s.datasetSvc.EnqueueFindings(ctx, id)
	}
}

func (s *Service) Create(ctx context.Context, accountID int64, prompt string, templateID int64, refs []UploadRef) (View, error) {
	prompt, err := domain.NormalizePrompt(prompt)
	if err != nil {
		return View{}, err
	}
	var created domain.Presentation
	var run domain.Run
	var items attached
	err = s.tx.InTx(ctx, func(ctx context.Context) error {
		chosen, err := s.templates.Find(ctx, accountID, templateID)
		if err != nil {
			return err
		}
		theme := chosen.Theme
		theme.LogoAssetID = nil
		title := domain.TitleFromPrompt(prompt)
		created, err = s.presentations.Create(ctx, domain.Presentation{AccountID: accountID, Title: title, TemplateID: &chosen.ID, Theme: theme, Prompt: prompt, SearchText: prompt})
		if err != nil {
			return err
		}
		if chosen.LogoAssetID != nil {
			if err := s.templateSvc.SeatLogo(ctx, created, chosen); err != nil {
				return err
			}
			if created, err = s.presentations.FindByID(ctx, created.ID); err != nil {
				return err
			}
		}
		if _, err := s.slides.CreateInitial(ctx, created.ID, []domain.Slide{domain.EmptyCover(title)}); err != nil {
			return err
		}
		if items, err = s.attach(ctx, created, refs); err != nil {
			return err
		}
		run, err = s.runs.Create(ctx, created, domain.RunGenerate, prompt, nil, false)
		return err
	})
	if err != nil {
		return View{}, err
	}
	s.afterAttach(ctx, items)
	s.runs.Dispatch(ctx, run)
	return s.Get(ctx, accountID, created.ID)
}

type Summary struct {
	Presentation domain.Presentation
	Cover        domain.Slide
	SlideCount   int
	Generating   bool
}

type Page struct {
	Items []Summary
	Next  *string
}

func encodeCursor(updated time.Time, id int64) string {
	return base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprintf("%d:%d", updated.UnixMicro(), id)))
}

func decodeCursor(cursor string) (*ports.PresentationCursor, error) {
	if cursor == "" {
		return nil, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return nil, domain.ErrCursorInvalid
	}
	left, right, found := strings.Cut(string(raw), ":")
	micro, errLeft := strconv.ParseInt(left, 10, 64)
	id, errRight := strconv.ParseInt(right, 10, 64)
	if !found || errLeft != nil || errRight != nil {
		return nil, domain.ErrCursorInvalid
	}
	return &ports.PresentationCursor{UpdatedAt: time.UnixMicro(micro).UTC(), ID: id}, nil
}

func (s *Service) List(ctx context.Context, accountID int64, search, cursor string) (Page, error) {
	search, err := domain.NormalizeSearch(search)
	if err != nil {
		return Page{}, err
	}
	before, err := decodeCursor(cursor)
	if err != nil {
		return Page{}, err
	}
	items, err := s.presentations.List(ctx, ports.PresentationFilter{AccountID: accountID, Words: domain.SearchWords(search), Before: before, Limit: domain.PageSizePresentations + 1})
	if err != nil {
		return Page{}, err
	}
	page := Page{}
	if len(items) > domain.PageSizePresentations {
		items = items[:domain.PageSizePresentations]
		last := items[len(items)-1].Presentation
		next := encodeCursor(last.UpdatedAt, last.ID)
		page.Next = &next
	}
	for _, item := range items {
		page.Items = append(page.Items, Summary{Presentation: item.Presentation, Cover: item.Cover, SlideCount: item.SlideCount, Generating: item.Generating})
	}
	return page, nil
}

func (s *Service) writable(ctx context.Context, accountID, id int64) (domain.Presentation, error) {
	presentation, err := s.presentations.FindForUpdate(ctx, accountID, id)
	if err != nil {
		return domain.Presentation{}, err
	}
	active, err := s.agent.ActiveRun(ctx, id)
	if err != nil {
		return domain.Presentation{}, err
	}
	if active != nil && active.Status == domain.RunRunning {
		return domain.Presentation{}, domain.ErrPresentationAgentRunning
	}
	return presentation, nil
}

func (s *Service) Mutate(ctx context.Context, accountID, id, revision int64, change func(ctx context.Context, presentation domain.Presentation) error) (View, error) {
	err := s.tx.InTx(ctx, func(ctx context.Context) error {
		presentation, err := s.writable(ctx, accountID, id)
		if err != nil {
			return err
		}
		if err := s.editing.Check(presentation, revision); err != nil {
			return err
		}
		return change(ctx, presentation)
	})
	if err != nil {
		return View{}, err
	}
	return s.Get(ctx, accountID, id)
}

func (s *Service) Rename(ctx context.Context, accountID, id int64, title string, revision int64) (View, error) {
	title, err := domain.NormalizeTitle(title)
	if err != nil {
		return View{}, err
	}
	return s.Mutate(ctx, accountID, id, revision, func(ctx context.Context, presentation domain.Presentation) error {
		before := domain.PresentationState{Title: presentation.Title, TemplateID: presentation.TemplateID, Theme: presentation.Theme}
		after := before
		after.Title = title
		_, err := s.editing.Commit(ctx, editing.Commit{Presentation: presentation, Author: domain.AuthorUser, Summary: "Renombró la presentación", Changes: []domain.Change{{Kind: domain.ChangePresentationUpdated, BeforeState: &before, AfterState: &after}}})
		return err
	})
}

func (s *Service) ApplyTemplate(ctx context.Context, accountID, id, templateID, revision int64) (View, error) {
	return s.Mutate(ctx, accountID, id, revision, func(ctx context.Context, presentation domain.Presentation) error {
		return s.templateSvc.Apply(ctx, presentation, templateID, revision)
	})
}

func (s *Service) Delete(ctx context.Context, accountID, id int64) error {
	var paths []string
	err := s.tx.InTx(ctx, func(ctx context.Context) error {
		presentation, err := s.presentations.FindForUpdate(ctx, accountID, id)
		if err != nil {
			return err
		}
		active, err := s.agent.ActiveRun(ctx, id)
		if err != nil {
			return err
		}
		if active != nil && active.Status == domain.RunRunning {
			return domain.ErrPresentationAgentRunning
		}
		if paths, err = s.filesOf(ctx, presentation.ID); err != nil {
			return err
		}
		return s.presentations.Delete(ctx, presentation.ID)
	})
	if err != nil {
		return err
	}
	return s.removeFiles(ctx, paths)
}

func (s *Service) filesOf(ctx context.Context, presentationID int64) ([]string, error) {
	paths, err := s.assets.PathsOfPresentation(ctx, presentationID)
	if err != nil {
		return nil, err
	}
	datasets, err := s.datasets.List(ctx, presentationID)
	if err != nil {
		return nil, err
	}
	for _, item := range datasets {
		paths = append(paths, item.Path)
	}
	exported, err := s.exports.PathsOfPresentation(ctx, presentationID)
	if err != nil {
		return nil, err
	}
	return append(paths, exported...), nil
}

func (s *Service) removeFiles(ctx context.Context, paths []string) error {
	var first error
	for _, path := range paths {
		if err := s.store.Remove(ctx, path); err != nil && first == nil {
			first = err
		}
	}
	return first
}

func (s *Service) ToggleShare(ctx context.Context, accountID, id int64, enabled bool) (*string, error) {
	var token *string
	err := s.tx.InTx(ctx, func(ctx context.Context) error {
		presentation, err := s.presentations.FindForUpdate(ctx, accountID, id)
		if err != nil {
			return err
		}
		token = presentation.ShareToken
		switch {
		case enabled && token == nil:
			created, err := domain.NewShareToken(rand.Reader)
			if err != nil {
				return err
			}
			token = &created
		case !enabled:
			token = nil
		}
		return s.presentations.SetShareToken(ctx, id, token)
	})
	return token, err
}

func (s *Service) StartRun(ctx context.Context, accountID, id int64, message string, selection *domain.Selection, refs []UploadRef) (domain.Run, error) {
	message, err := domain.NormalizeMessage(message)
	if err != nil {
		return domain.Run{}, err
	}
	var run domain.Run
	var items attached
	err = s.tx.InTx(ctx, func(ctx context.Context) error {
		presentation, err := s.presentations.FindForUpdate(ctx, accountID, id)
		if err != nil {
			return err
		}
		if selection != nil {
			slides, err := s.slides.List(ctx, id)
			if err != nil {
				return err
			}
			if err := domain.CheckSelection(slides, *selection); err != nil {
				return err
			}
		}
		if items, err = s.attach(ctx, presentation, refs); err != nil {
			return err
		}
		run, err = s.runs.Create(ctx, presentation, domain.RunChat, message, selection, false)
		return err
	})
	if err != nil {
		return domain.Run{}, err
	}
	s.afterAttach(ctx, items)
	s.runs.Dispatch(ctx, run)
	return run, nil
}
