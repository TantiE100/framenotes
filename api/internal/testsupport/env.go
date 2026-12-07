package testsupport

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"framenotes/api/internal/app"
	"framenotes/api/internal/application/example"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
	"framenotes/api/internal/infrastructure/outbound/bcrypt"
	"framenotes/api/internal/infrastructure/outbound/docx"
	"framenotes/api/internal/infrastructure/outbound/filesystem"
	"framenotes/api/internal/infrastructure/outbound/poppler"
	"framenotes/api/internal/infrastructure/outbound/pptx"
	"framenotes/api/internal/infrastructure/outbound/spreadsheet"
	"framenotes/api/internal/platform/database"
	"framenotes/api/internal/platform/database/databasetest"
)

type Call struct {
	Name  string
	Input any
}

type Play func(ctx context.Context, handler ports.TurnHandler) (string, error)

type Step func(ctx context.Context, handler ports.TurnHandler) (ports.TurnResult, error)

type Model struct {
	mu    sync.Mutex
	plays []Step
	Seen  []ports.AgentRequest
}

func (m *Model) Name() string {
	return "fake"
}

func (m *Model) Queue(play Play) {
	m.QueueStep(func(ctx context.Context, handler ports.TurnHandler) (ports.TurnResult, error) {
		text, err := play(ctx, handler)
		if err != nil {
			return ports.TurnResult{}, err
		}
		if text != "" {
			if err := handler.Text(text); err != nil {
				return ports.TurnResult{}, err
			}
		}
		return ports.TurnResult{Stop: ports.StopEnd, Usage: domain.Usage{Input: 100, Output: 50}}, nil
	})
}

func (m *Model) QueueStep(step Step) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.plays = append(m.plays, step)
}

func (m *Model) Turn(ctx context.Context, request ports.AgentRequest, handler ports.TurnHandler) (ports.TurnResult, error) {
	m.mu.Lock()
	m.Seen = append(m.Seen, request)
	if len(m.plays) == 0 {
		m.mu.Unlock()
		return ports.TurnResult{}, errors.New("the fake model has no play queued")
	}
	play := m.plays[0]
	m.plays = m.plays[1:]
	m.mu.Unlock()
	return play(ctx, handler)
}

func Continue(calls ...Call) Step {
	return func(ctx context.Context, handler ports.TurnHandler) (ports.TurnResult, error) {
		var results []ports.Block
		for _, call := range calls {
			raw, err := json.Marshal(call.Input)
			if err != nil {
				return ports.TurnResult{}, err
			}
			outcome := handler.Tool(ctx, ports.ToolCall{ID: call.Name, Name: call.Name, Input: raw})
			results = append(results, ports.Block{Kind: ports.BlockToolResult, ToolID: call.Name, Text: outcome.Output, IsError: outcome.IsError})
		}
		return ports.TurnResult{Stop: ports.StopToolUse, Results: results, Message: ports.AgentMessage{Role: "assistant"}, Usage: domain.Usage{Input: 10, Output: 5}}, nil
	}
}

func Calls(calls ...Call) Play {
	return func(ctx context.Context, handler ports.TurnHandler) (string, error) {
		for _, call := range calls {
			raw, err := json.Marshal(call.Input)
			if err != nil {
				return "", err
			}
			handler.Tool(ctx, ports.ToolCall{ID: call.Name, Name: call.Name, Input: raw})
		}
		return "Listo.", nil
	}
}

func Fail(err error) Play {
	return func(context.Context, ports.TurnHandler) (string, error) {
		return "", err
	}
}

type Analyst struct {
	Proposals []ports.ProposedFinding
	Err       error
}

func (a *Analyst) Findings(ctx context.Context, dataset domain.Dataset, profiles []ports.ColumnProfile) ([]ports.ProposedFinding, error) {
	if a.Err != nil {
		return nil, a.Err
	}
	return a.Proposals, nil
}

type Summarizer struct {
	Err error
}

func (s *Summarizer) Summarize(ctx context.Context, name, text string) (ports.SourceSummary, error) {
	if s.Err != nil {
		return ports.SourceSummary{}, s.Err
	}
	return ports.SourceSummary{Line: "Resumen de " + name}, nil
}

type Renderer struct {
	mu     sync.Mutex
	Err    error
	Last   ports.RenderDocument
	Output []byte
}

func (r *Renderer) Render(ctx context.Context, document ports.RenderDocument) ([]byte, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Last = document
	if r.Err != nil {
		return nil, r.Err
	}
	return r.Output, nil
}

type Env struct {
	T        *testing.T
	DB       *database.DB
	App      *app.App
	Model    *Model
	Analyst  *Analyst
	Summary  *Summarizer
	Renderer *Renderer
	Root     string
	Now      time.Time
	clock    sync.Mutex
	Server   *httptest.Server
	cancel   context.CancelFunc
}

func (e *Env) Clock() time.Time {
	e.clock.Lock()
	defer e.clock.Unlock()
	return e.Now
}

func (e *Env) Advance(by time.Duration) {
	e.clock.Lock()
	defer e.clock.Unlock()
	e.Now = e.Now.Add(by)
}

func NewEnv(t *testing.T, decks ...example.Deck) *Env {
	t.Helper()
	db := databasetest.NewDB(t)
	root := t.TempDir()
	env := &Env{T: t, DB: db, Model: &Model{}, Analyst: &Analyst{}, Summary: &Summarizer{}, Renderer: &Renderer{Output: []byte("%PDF-1.7 fake")}, Root: root, Now: time.Now()}
	application, err := app.New(app.Dependencies{
		DB: db, Store: filesystem.NewStore(root), PDF: poppler.NewReader(), DOCX: docx.NewReader(), Sheets: spreadsheet.NewReader(), PPTX: pptx.NewReader(),
		Renderer: env.Renderer, Model: env.Model, Summarizer: env.Summary, Analyst: env.Analyst, Hasher: bcrypt.NewHasher(bcrypt.MinCost), Examples: decks, RelaxedLimits: true, Now: env.Clock,
	})
	if err != nil {
		t.Fatal(err)
	}
	env.App = application
	ctx, cancel := context.WithCancel(context.Background())
	env.cancel = cancel
	if err := application.Start(ctx); err != nil {
		t.Fatal(err)
	}
	env.Server = httptest.NewServer(application.Handler())
	t.Cleanup(func() {
		env.Server.Close()
		cancel()
		application.Stop()
	})
	return env
}
