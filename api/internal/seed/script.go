package seed

import (
	"context"
	"encoding/json"
	"fmt"

	"framenotes/api/internal/app"
	"framenotes/api/internal/application/calc"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

type Filter struct {
	Column string   `json:"column"`
	Op     string   `json:"op"`
	Values []string `json:"values"`
}

type Group struct {
	Column string `json:"column"`
	Bucket string `json:"bucket"`
}

type Measure struct {
	Column    string `json:"column"`
	Aggregate string `json:"aggregate"`
}

type Order struct {
	Output    int    `json:"output"`
	Direction string `json:"direction"`
}

type Q struct {
	DatasetID int64     `json:"dataset_id"`
	Filters   []Filter  `json:"filters"`
	GroupBy   []Group   `json:"group_by"`
	Measures  []Measure `json:"measures"`
	OrderBy   []Order   `json:"order_by"`
	Limit     int       `json:"limit"`
}

func (q Q) Domain() domain.DataQuery {
	query := domain.DataQuery{DatasetID: q.DatasetID}
	for _, item := range q.Filters {
		query.Filters = append(query.Filters, domain.Filter{Column: item.Column, Op: domain.FilterOp(item.Op), Values: item.Values})
	}
	for _, item := range q.GroupBy {
		query.GroupBy = append(query.GroupBy, domain.GroupBy{Column: item.Column, Bucket: domain.Bucket(item.Bucket)})
	}
	for _, item := range q.Measures {
		query.Measures = append(query.Measures, domain.Measure{Column: item.Column, Aggregate: domain.Aggregate(item.Aggregate)})
	}
	for _, item := range q.OrderBy {
		query.OrderBy = append(query.OrderBy, domain.Order{Output: item.Output, Direction: item.Direction})
	}
	if q.Limit > 0 {
		limit := q.Limit
		query.Limit = &limit
	}
	return query
}

type Env struct {
	ctx     context.Context
	app     *app.App
	handler ports.TurnHandler
	catalog calc.Catalog
}

func (e *Env) Call(name string, input any) error {
	raw, err := json.Marshal(input)
	if err != nil {
		return err
	}
	result := e.handler.Tool(e.ctx, ports.ToolCall{ID: name, Name: name, Input: raw})
	if result.IsError {
		return fmt.Errorf("%s: %s", name, result.Output)
	}
	return nil
}

func (e *Env) Value(q Q) (float64, error) {
	return e.app.Calc.Evaluate(e.ctx, e.catalog, domain.Formula{Op: domain.FormulaValue, Operands: []domain.DataQuery{q.Domain()}})
}

func (e *Env) Change(from, to Q) (float64, error) {
	return e.app.Calc.Evaluate(e.ctx, e.catalog, domain.Formula{Op: domain.FormulaPctChange, Operands: []domain.DataQuery{from.Domain(), to.Domain()}})
}

type Play func(env *Env) (string, error)

type Script struct {
	app            *app.App
	play           Play
	presentationID int64
	summary        map[string]ports.SourceSummary
	findings       map[string][]ports.ProposedFinding
}

func NewScript() *Script {
	return &Script{summary: sourceSummaries(), findings: map[string][]ports.ProposedFinding{}}
}

func (s *Script) Bind(application *app.App) {
	s.app = application
}

func (s *Script) Name() string {
	return "seed"
}

func (s *Script) Turn(ctx context.Context, request ports.AgentRequest, handler ports.TurnHandler) (ports.TurnResult, error) {
	catalog, err := s.app.Calc.Catalog(ctx, s.presentationID)
	if err != nil {
		return ports.TurnResult{}, err
	}
	text, err := s.play(&Env{ctx: ctx, app: s.app, handler: handler, catalog: catalog})
	if err != nil {
		return ports.TurnResult{}, err
	}
	if err := handler.Text(text); err != nil {
		return ports.TurnResult{}, err
	}
	return ports.TurnResult{Stop: ports.StopEnd}, nil
}

func (s *Script) Summarize(ctx context.Context, name, text string) (ports.SourceSummary, error) {
	summary, found := s.summary[name]
	if !found {
		return ports.SourceSummary{}, fmt.Errorf("the seed has no summary for %s", name)
	}
	return summary, nil
}

func (s *Script) Findings(ctx context.Context, dataset domain.Dataset, profiles []ports.ColumnProfile) ([]ports.ProposedFinding, error) {
	items, found := s.findings[dataset.Name]
	if !found {
		return nil, fmt.Errorf("the seed has no findings for %s", dataset.Name)
	}
	for index := range items {
		for operand := range items[index].Formula.Operands {
			items[index].Formula.Operands[operand].DatasetID = dataset.ID
		}
		if items[index].Query != nil {
			items[index].Query.DatasetID = dataset.ID
		}
	}
	return items, nil
}

var (
	_ ports.AgentModel = (*Script)(nil)
	_ ports.Summarizer = (*Script)(nil)
	_ ports.Analyst    = (*Script)(nil)
)

func sourceSummaries() map[string]ports.SourceSummary {
	page := func(n int) *int { return &n }
	return map[string]ports.SourceSummary{
		"plan-comercial.pdf": {Line: "Plan comercial 2026 de una distribuidora: metas por región, iniciativas y riesgos.", Outline: []domain.OutlineEntry{
			{Title: "Propósito", Page: page(1)}, {Title: "Contexto del mercado", Page: page(1)}, {Title: "Objetivos de la gestión 2026", Page: page(2)}, {Title: "Iniciativas", Page: page(3)},
		}},
		"perfil-proyecto.docx": {Line: "Perfil de un proyecto de separación de residuos en el campus: problema, objetivos, alcance y presupuesto.", Outline: []domain.OutlineEntry{
			{Title: "Problema", Page: page(1)}, {Title: "Objetivos", Page: page(2)}, {Title: "Alcance", Page: page(3)}, {Title: "Presupuesto", Page: page(4)},
		}},
	}
}
