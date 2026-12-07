package agent

import (
	"context"
	"errors"
	"sync"
	"time"

	"framenotes/api/internal/application/calc"
	"framenotes/api/internal/application/editing"
	"framenotes/api/internal/application/source"
	"framenotes/api/internal/application/template"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

const (
	runTimeout       = 10 * time.Minute
	cancelWait       = 10 * time.Second
	cancelPoll       = 50 * time.Millisecond
	failureMessageAI = "No pudimos hablar con la IA. Intenta de nuevo en un momento."
)

type Dependencies struct {
	Tx            ports.Transactor
	Presentations ports.PresentationRepository
	Slides        ports.SlideRepository
	Agent         ports.AgentRepository
	Sources       ports.SourceRepository
	Datasets      ports.DatasetRepository
	Preferences   ports.PreferenceRepository
	Templates     ports.TemplateRepository
	Revisions     ports.RevisionRepository
	Assets        ports.AssetRepository
	Model         ports.AgentModel
	Events        ports.RunEvents
	Jobs          ports.JobQueue
	Editing       *editing.Service
	Calc          *calc.Service
	Source        *source.Service
	Template      *template.Service
	Now           func() time.Time
}

type Service struct {
	Dependencies
	mu      sync.Mutex
	cancels map[int64]context.CancelCauseFunc
}

func New(dependencies Dependencies) *Service {
	return &Service{Dependencies: dependencies, cancels: map[int64]context.CancelCauseFunc{}}
}

var errCancelled = errors.New("run cancelled by the user")

func (s *Service) Create(ctx context.Context, presentation domain.Presentation, kind domain.RunKind, request string, selection *domain.Selection, confirmed bool) (domain.Run, error) {
	active, err := s.Agent.ActiveRun(ctx, presentation.ID)
	if err != nil {
		return domain.Run{}, err
	}
	if active != nil && active.Status == domain.RunRunning {
		return domain.Run{}, domain.ErrPresentationAgentRunning
	}
	if err := s.Agent.CloseAwaiting(ctx, presentation.ID); err != nil {
		return domain.Run{}, err
	}
	preferences, err := s.Preferences.List(ctx, presentation.AccountID)
	if err != nil {
		return domain.Run{}, err
	}
	created, err := s.Agent.CreateRun(ctx, domain.Run{PresentationID: presentation.ID, Kind: kind, Status: domain.RunRunning, Request: request, Selection: selection, Confirmed: confirmed, Model: s.Model.Name()})
	if err != nil {
		return domain.Run{}, err
	}
	for _, preference := range preferences {
		created.Preferences = append(created.Preferences, preference.ID)
	}
	return created, s.Agent.UpdateRun(ctx, created)
}

func (s *Service) Dispatch(ctx context.Context, run domain.Run) {
	s.Jobs.Enqueue(ctx, domain.Job{Kind: domain.JobKindRun, ID: run.ID})
}

func (s *Service) Describe(ctx context.Context, run domain.Run) (domain.Run, error) {
	run.CanUndo = false
	if run.RevisionID == nil || run.Status.Active() {
		return run, nil
	}
	head, err := s.Revisions.Head(ctx, run.PresentationID)
	if err != nil {
		return domain.Run{}, err
	}
	run.CanUndo = head != nil && head.ID == *run.RevisionID
	return run, nil
}

func (s *Service) Get(ctx context.Context, presentationID, runID int64) (domain.Run, error) {
	run, err := s.Agent.FindRun(ctx, presentationID, runID)
	if err != nil {
		return domain.Run{}, err
	}
	return s.Describe(ctx, run)
}

func (s *Service) Cancel(ctx context.Context, presentationID, runID int64) (domain.Run, error) {
	run, err := s.Agent.FindRun(ctx, presentationID, runID)
	if err != nil {
		return domain.Run{}, err
	}
	if !run.Status.Active() {
		return domain.Run{}, domain.ErrRunNotActive
	}
	s.mu.Lock()
	cancel, live := s.cancels[runID]
	s.mu.Unlock()
	if !live {
		now := s.Now()
		run.Status, run.FinishedAt, run.Confirmation = domain.RunCancelled, &now, nil
		if err := s.Agent.UpdateRun(ctx, run); err != nil {
			return domain.Run{}, err
		}
		return s.Describe(ctx, run)
	}
	cancel(errCancelled)
	deadline := time.Now().Add(cancelWait)
	for time.Now().Before(deadline) {
		current, err := s.Agent.FindRun(ctx, presentationID, runID)
		if err != nil {
			return domain.Run{}, err
		}
		if !current.Status.Active() {
			return s.Describe(ctx, current)
		}
		time.Sleep(cancelPoll)
	}
	return domain.Run{}, errors.New("the run did not stop in time")
}

func (s *Service) Retry(ctx context.Context, presentation domain.Presentation, runID int64) (domain.Run, error) {
	var created domain.Run
	err := s.Tx.InTx(ctx, func(ctx context.Context) error {
		if _, err := s.Presentations.FindForUpdate(ctx, presentation.AccountID, presentation.ID); err != nil {
			return err
		}
		last, err := s.Agent.LastRun(ctx, presentation.ID)
		if err != nil {
			return err
		}
		target, err := s.Agent.FindRun(ctx, presentation.ID, runID)
		if err != nil {
			return err
		}
		if last == nil || last.ID != target.ID || (target.Status != domain.RunFailed && target.Status != domain.RunCancelled) {
			return domain.ErrRunNotRetryable
		}
		created, err = s.Create(ctx, presentation, target.Kind, target.Request, target.Selection, target.Confirmed)
		return err
	})
	if err != nil {
		return domain.Run{}, err
	}
	s.Dispatch(ctx, created)
	return created, nil
}

const confirmationRequest = "Confirmo los cambios propuestos."

func (s *Service) Confirm(ctx context.Context, presentation domain.Presentation, runID int64) (domain.Run, error) {
	var created domain.Run
	err := s.Tx.InTx(ctx, func(ctx context.Context) error {
		if _, err := s.Presentations.FindForUpdate(ctx, presentation.AccountID, presentation.ID); err != nil {
			return err
		}
		target, err := s.Agent.FindRun(ctx, presentation.ID, runID)
		if err != nil {
			return err
		}
		if target.Status != domain.RunAwaitingConfirmation {
			return domain.ErrRunNotAwaiting
		}
		created, err = s.Create(ctx, presentation, domain.RunChat, confirmationRequest, target.Selection, true)
		return err
	})
	if err != nil {
		return domain.Run{}, err
	}
	s.Dispatch(ctx, created)
	return created, nil
}

func (s *Service) Recover(ctx context.Context) error {
	_, err := s.Agent.FailInterrupted(ctx, domain.Failure{Message: "El servidor se reinició mientras el agente trabajaba. Intenta de nuevo.", Code: "server_restarted"})
	return err
}
