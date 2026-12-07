package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"framenotes/api/internal/application/calc"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

type execution struct {
	service      *Service
	run          domain.Run
	presentation domain.Presentation
	rules        *domain.RunRules
	catalog      calc.Catalog
	sources      []domain.Source
	ledger       []domain.LedgerValue
	free         []float64
	sourceFacts  []domain.SourceNumber
	factsLoaded  bool
	templates    map[int64]domain.Template
	placeholder  int64
	text         strings.Builder
	fatal        error
	asked        bool
}

func (s *Service) Execute(ctx context.Context, runID int64) error {
	run, err := s.Agent.FindRunByID(ctx, runID)
	if err != nil {
		return err
	}
	if run.Status != domain.RunRunning {
		return nil
	}
	ctx, cancel := context.WithCancelCause(ctx)
	ctx, stop := context.WithTimeoutCause(ctx, runTimeout, errRunTimeout)
	s.mu.Lock()
	s.cancels[runID] = cancel
	s.mu.Unlock()
	defer func() {
		stop()
		cancel(nil)
		s.mu.Lock()
		delete(s.cancels, runID)
		s.mu.Unlock()
	}()
	presentation, err := s.Presentations.FindByID(ctx, run.PresentationID)
	if err != nil {
		return err
	}
	s.Events.Open(run)
	defer s.Events.Close(runID)
	e, err := s.prepare(ctx, run, presentation)
	if err != nil {
		return s.finish(context.WithoutCancel(ctx), e, err, context.Cause(ctx))
	}
	loopErr := s.loop(ctx, e)
	return s.finish(context.WithoutCancel(ctx), e, loopErr, context.Cause(ctx))
}

var errRunTimeout = errors.New("run timed out")

func (s *Service) prepare(ctx context.Context, run domain.Run, presentation domain.Presentation) (*execution, error) {
	e := &execution{service: s, run: run, presentation: presentation, templates: map[int64]domain.Template{}}
	var err error
	if e.catalog, err = s.Calc.Catalog(ctx, presentation.ID); err != nil {
		return e, err
	}
	if e.sources, err = s.Sources.List(ctx, presentation.ID); err != nil {
		return e, err
	}
	slides, err := s.Slides.List(ctx, presentation.ID)
	if err != nil {
		return e, err
	}
	ids := make([]int64, len(slides))
	for index, slide := range slides {
		ids[index] = slide.ID
	}
	e.rules = domain.NewRunRules(run.Kind, run.Confirmed, ids)
	if run.Kind == domain.RunGenerate && len(slides) == 1 && isPlaceholder(slides[0]) {
		e.placeholder = slides[0].ID
	}
	e.free = domain.FreeNumbers(run.Request, presentation.Prompt)
	return e, nil
}

func isPlaceholder(slide domain.Slide) bool {
	return slide.Layout == domain.LayoutCover && len(slide.Content.Elements) == 1 && slide.Content.Notes == ""
}

func (s *Service) loop(ctx context.Context, e *execution) error {
	request, err := s.buildContext(ctx, e)
	if err != nil {
		return err
	}
	messages := request.Messages
	for turn := 1; turn <= domain.MaxRunTurns; turn++ {
		request.Messages = messages
		result, err := s.Model.Turn(ctx, request, handler{e: e, ctx: ctx})
		e.run.Turns = turn
		e.run.Usage = e.run.Usage.Add(result.Usage)
		if e.fatal != nil {
			return e.fatal
		}
		if err != nil {
			return err
		}
		if result.Stop != ports.StopToolUse {
			return nil
		}
		messages = append(messages, result.Message, ports.AgentMessage{Role: "user", Blocks: result.Results})
		if e.asked {
			return nil
		}
	}
	return errTurnLimit
}

var errTurnLimit = errors.New("the run reached its turn limit")

type handler struct {
	e   *execution
	ctx context.Context
}

func (h handler) Text(delta string) error {
	h.e.text.WriteString(delta)
	h.e.service.Events.Update(h.e.run.ID, func(run *domain.Run) { run.Text += delta }, &domain.RunEvent{Name: domain.EventText, Data: domain.TextEvent{Text: delta}})
	return nil
}

func (h handler) Tool(ctx context.Context, call ports.ToolCall) ports.ToolResult {
	return h.e.runTool(ctx, call)
}

func (s *Service) buildContext(ctx context.Context, e *execution) (ports.AgentRequest, error) {
	preferences, err := s.Preferences.List(ctx, e.presentation.AccountID)
	if err != nil {
		return ports.AgentRequest{}, err
	}
	datasets := make([]DatasetContext, 0, len(e.catalog))
	for _, dataset := range sortedDatasets(e.catalog) {
		profiles, err := s.Datasets.Profile(ctx, dataset)
		if err != nil {
			return ports.AgentRequest{}, err
		}
		datasets = append(datasets, DatasetContext{Dataset: dataset, Profiles: profiles})
	}
	slides, err := s.Slides.List(ctx, e.presentation.ID)
	if err != nil {
		return ports.AgentRequest{}, err
	}
	history, err := s.Agent.RecentRuns(ctx, e.presentation.ID, e.run.ID, domain.MaxConversationMessages/2)
	if err != nil {
		return ports.AgentRequest{}, err
	}
	var messages []ports.AgentMessage
	for _, previous := range history {
		messages = append(messages, textMessage("user", previous.Request), textMessage("assistant", previousReply(previous)))
		e.free = append(e.free, domain.FreeNumbers(previous.Request, previous.Text)...)
	}
	messages = append(messages, textMessage("user", userTurn(e, slides)))
	e.free = append(e.free, selectionNumbers(e, slides)...)
	for _, dataset := range e.catalog {
		values, err := s.Datasets.TextValues(ctx, dataset.ID, dataset.Columns)
		if err != nil {
			return ports.AgentRequest{}, err
		}
		e.free = append(e.free, domain.FreeNumbers(values...)...)
	}
	return ports.AgentRequest{
		System: []ports.SystemBlock{
			{Text: rulesText},
			{Text: preferencesBlock(preferences, e.presentation.Theme), Cache: true},
			{Text: sourcesBlock(e.sources, datasets), Cache: true},
		},
		Tools:    toolSpecs(),
		Messages: messages,
	}, nil
}

func toolSpecs() []ports.ToolSpec {
	return Tools()
}

func previousReply(run domain.Run) string {
	reply := strings.TrimSpace(run.Text)
	if run.Confirmation != nil {
		reply += "\n[Pedí confirmación: " + run.Confirmation.Summary + "]"
	}
	if run.Failure != nil {
		reply += "\n[La respuesta falló: " + run.Failure.Message + "]"
	}
	if strings.TrimSpace(reply) == "" {
		reply = "(sin texto)"
	}
	return reply
}

func textMessage(role, text string) ports.AgentMessage {
	return ports.AgentMessage{Role: role, Blocks: []ports.Block{{Kind: ports.BlockText, Text: text}}}
}

func selectionNumbers(e *execution, slides []domain.Slide) []float64 {
	var values []float64
	for _, slide := range slides {
		for _, element := range slide.Content.Elements {
			values = append(values, domain.FreeNumbers(element.Texts()...)...)
		}
	}
	return values
}

func (s *Service) finish(ctx context.Context, e *execution, runErr, cause error) error {
	if e == nil {
		return runErr
	}
	run := e.run
	run.Text = e.fullText()
	now := s.Now()
	run.FinishedAt = &now
	switch {
	case runErr == nil && e.asked && run.Confirmation != nil:
		run.Status = domain.RunAwaitingConfirmation
		run.FinishedAt = nil
	case runErr == nil:
		run.Status = domain.RunCompleted
	case errors.Is(cause, errCancelled):
		run.Status = domain.RunCancelled
	case errors.Is(cause, errRunTimeout):
		run.Status = domain.RunFailed
		run.Failure = failureOf(errRunTimeout)
	default:
		run.Status = domain.RunFailed
		run.Failure = failureOf(runErr)
		slog.ErrorContext(ctx, "agent run failed", "run", run.ID, "error", runErr)
	}
	if err := s.Agent.UpdateRun(ctx, run); err != nil {
		return errors.Join(runErr, err)
	}
	canUndo := false
	if run.RevisionID != nil && run.Status != domain.RunFailed {
		head, err := s.Revisions.Head(ctx, run.PresentationID)
		if err != nil {
			return err
		}
		canUndo = head != nil && head.ID == *run.RevisionID
	}
	number := e.presentation.Revision
	if current, err := s.Presentations.FindByID(ctx, run.PresentationID); err == nil {
		number = current.Revision
	}
	event := domain.RunEvent{Name: domain.EventDone, Data: domain.DoneEvent{Status: run.Status, Revision: number, CanUndo: canUndo}}
	if run.Status == domain.RunFailed {
		event = domain.RunEvent{Name: domain.EventError, Data: *run.Failure}
	}
	s.Events.Update(run.ID, func(live *domain.Run) { *live = run }, &event)
	return nil
}

func (e *execution) fullText() string {
	return e.text.String()
}

func failureOf(err error) *domain.Failure {
	switch {
	case errors.Is(err, ports.ErrAIRefused):
		return &domain.Failure{Message: "La IA no pudo atender este pedido. Reformúlalo e intenta de nuevo.", Code: "ai_refused"}
	case errors.Is(err, ports.ErrAIInvalid):
		return &domain.Failure{Message: "La IA no logró una respuesta válida después de tres intentos. Intenta de nuevo.", Code: "ai_invalid_output"}
	case errors.Is(err, ports.ErrAIUnavailable):
		return &domain.Failure{Message: failureMessageAI, Code: "ai_unavailable"}
	case errors.Is(err, errRunTimeout), errors.Is(err, context.DeadlineExceeded):
		return &domain.Failure{Message: "La respuesta tardó demasiado y se detuvo. Intenta de nuevo con un pedido más acotado.", Code: "run_timeout"}
	case errors.Is(err, errTurnLimit):
		return &domain.Failure{Message: "El agente no terminó en el número de pasos permitido. Intenta con un pedido más acotado.", Code: "run_timeout"}
	}
	return &domain.Failure{Message: "Algo salió mal al preparar tu respuesta. Intenta de nuevo.", Code: "internal_error"}
}

func (e *execution) runTool(ctx context.Context, call ports.ToolCall) ports.ToolResult {
	if e.fatal != nil {
		return ports.ToolResult{Output: "La respuesta se detuvo por un error interno.", IsError: true}
	}
	if ctx.Err() != nil {
		return ports.ToolResult{Output: "La respuesta se detuvo.", IsError: true}
	}
	tool := domain.Tool(call.Name)
	if describeCall(tool) == "" {
		return ports.ToolResult{Output: "La herramienta no existe.", IsError: true}
	}
	position := len(e.run.Steps) + 1
	step, err := e.service.Agent.CreateStep(ctx, domain.Step{RunID: e.run.ID, Position: position, Tool: tool, Summary: describeCall(tool), Status: domain.StepRunning})
	if err != nil {
		e.fatal = err
		return ports.ToolResult{Output: "Error interno.", IsError: true}
	}
	e.publishStep(step)
	outcome, toolErr := e.dispatch(ctx, tool, call.Input)
	finished := e.service.Now()
	step.FinishedAt = &finished
	step.SlideIDs = outcome.slideIDs
	if outcome.summary != "" {
		step.Summary = outcome.summary
	}
	result := ports.ToolResult{Output: outcome.output}
	if toolErr != nil {
		var known *domain.Error
		message := toolErr.Error()
		if !errors.As(toolErr, &known) && !isModelFacing(toolErr) {
			e.fatal = toolErr
			message = "Error interno."
		}
		step.Status, step.Error = domain.StepFailed, &message
		result = ports.ToolResult{Output: message, IsError: true}
	} else {
		step.Status = domain.StepDone
	}
	if err := e.service.Agent.UpdateStep(ctx, step); err != nil && e.fatal == nil {
		e.fatal = err
	}
	e.publishStep(step)
	return result
}

func isModelFacing(err error) bool {
	var failure modelError
	return errors.As(err, &failure)
}

type modelError struct{ message string }

func (m modelError) Error() string { return m.message }

func rejection(format string, args ...any) error {
	return modelError{message: fmt.Sprintf(format, args...)}
}

func (e *execution) publishStep(step domain.Step) {
	e.service.Events.Update(e.run.ID, func(run *domain.Run) {
		replaced := false
		for index := range run.Steps {
			if run.Steps[index].ID == step.ID {
				run.Steps[index], replaced = step, true
			}
		}
		if !replaced {
			run.Steps = append(run.Steps, step)
		}
	}, &domain.RunEvent{Name: domain.EventStep, Data: step})
	replaced := false
	for index := range e.run.Steps {
		if e.run.Steps[index].ID == step.ID {
			e.run.Steps[index], replaced = step, true
		}
	}
	if !replaced {
		e.run.Steps = append(e.run.Steps, step)
	}
}

func describeCall(tool domain.Tool) string {
	switch tool {
	case domain.ToolReadSource:
		return "Leyendo una fuente"
	case domain.ToolSearchSources:
		return "Buscando en las fuentes"
	case domain.ToolQueryData:
		return "Consultando los datos"
	case domain.ToolCalculate:
		return "Calculando una cifra"
	case domain.ToolSetOutline:
		return "Planeando la presentación"
	case domain.ToolCreateSlide:
		return "Creando una diapositiva"
	case domain.ToolUpdateSlide:
		return "Actualizando una diapositiva"
	case domain.ToolSetLayout:
		return "Cambiando un diseño"
	case domain.ToolMoveSlide:
		return "Moviendo una diapositiva"
	case domain.ToolDeleteSlides:
		return "Eliminando diapositivas"
	case domain.ToolApplyTemplate:
		return "Cambiando la plantilla"
	case domain.ToolProposePreference:
		return "Proponiendo una preferencia"
	case domain.ToolAskConfirmation:
		return "Pidiendo confirmación"
	}
	if tool == domain.ToolSuggestNext {
		return "Sugiriendo siguientes pasos"
	}
	return ""
}

type toolOutcome struct {
	output   string
	summary  string
	slideIDs []int64
}

func decodeInput[T any](raw json.RawMessage) (T, error) {
	var value T
	if err := json.Unmarshal(raw, &value); err != nil {
		return value, rejection("La entrada de la herramienta no tiene la forma pedida: %v", err)
	}
	return value, nil
}
