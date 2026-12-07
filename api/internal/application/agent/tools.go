package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"framenotes/api/internal/domain"
)

func (e *execution) dispatch(ctx context.Context, tool domain.Tool, input json.RawMessage) (toolOutcome, error) {
	if err := e.rules.CheckTool(tool); err != nil {
		return toolOutcome{}, err
	}
	switch tool {
	case domain.ToolReadSource:
		return e.readSource(ctx, input)
	case domain.ToolSearchSources:
		return e.searchSources(ctx, input)
	case domain.ToolQueryData:
		return e.queryData(ctx, input)
	case domain.ToolCalculate:
		return e.calculate(ctx, input)
	case domain.ToolSetOutline:
		return e.setOutline(ctx, input)
	case domain.ToolCreateSlide:
		return e.createSlide(ctx, input)
	case domain.ToolUpdateSlide:
		return e.updateSlide(ctx, input)
	case domain.ToolSetLayout:
		return e.setLayout(ctx, input)
	case domain.ToolMoveSlide:
		return e.moveSlide(ctx, input)
	case domain.ToolDeleteSlides:
		return e.deleteSlides(ctx, input)
	case domain.ToolApplyTemplate:
		return e.applyTemplate(ctx, input)
	case domain.ToolProposePreference:
		return e.proposePreference(ctx, input)
	case domain.ToolAskConfirmation:
		return e.askConfirmation(ctx, input)
	case domain.ToolSuggestNext:
		return e.suggestNext(input)
	}
	return toolOutcome{}, rejection("La herramienta «%s» no existe.", tool)
}

type readInput struct {
	SourceID int64  `json:"source_id"`
	Page     int    `json:"page"`
	Section  string `json:"section"`
}

func (e *execution) sourceByID(id int64) (domain.Source, error) {
	for _, source := range e.sources {
		if source.ID == id {
			return source, nil
		}
	}
	return domain.Source{}, rejection("La fuente %d no existe. Las fuentes son: %s.", id, e.sourceNames())
}

func (e *execution) sourceNames() string {
	if len(e.sources) == 0 {
		return "ninguna"
	}
	names := make([]string, len(e.sources))
	for index, source := range e.sources {
		names[index] = fmt.Sprintf("%d «%s»", source.ID, source.Name)
	}
	return strings.Join(names, ", ")
}

func (e *execution) readSource(ctx context.Context, raw json.RawMessage) (toolOutcome, error) {
	input, err := decodeInput[readInput](raw)
	if err != nil {
		return toolOutcome{}, err
	}
	source, err := e.sourceByID(input.SourceID)
	if err != nil {
		return toolOutcome{}, err
	}
	var page *int
	if input.Page > 0 {
		page = &input.Page
	}
	output, err := e.service.Source.Read(ctx, e.presentation.ID, source.ID, page, input.Section)
	if err != nil {
		return toolOutcome{}, err
	}
	summary := "Leyó " + source.Name
	if page != nil {
		summary += fmt.Sprintf(", página %d", *page)
	} else if input.Section != "" {
		summary += ", sección «" + input.Section + "»"
	}
	return toolOutcome{output: output, summary: summary}, nil
}

type searchInput struct {
	Query string `json:"query"`
}

func (e *execution) searchSources(ctx context.Context, raw json.RawMessage) (toolOutcome, error) {
	input, err := decodeInput[searchInput](raw)
	if err != nil {
		return toolOutcome{}, err
	}
	passages, err := e.service.Source.Search(ctx, e.presentation.ID, input.Query)
	if err != nil {
		return toolOutcome{}, err
	}
	summary := "Buscó «" + strings.TrimSpace(input.Query) + "» en las fuentes"
	if len(passages) == 0 {
		return toolOutcome{output: "No hay pasajes con esas palabras.", summary: summary}, nil
	}
	var builder strings.Builder
	for _, passage := range passages {
		place := passage.Section
		if passage.Page != nil {
			place = fmt.Sprintf("p. %d", *passage.Page)
		}
		fmt.Fprintf(&builder, "[fuente %d «%s» · %s]\n%s\n\n", passage.SourceID, passage.SourceName, place, passage.Text)
	}
	return toolOutcome{output: builder.String(), summary: summary}, nil
}

type toolQuery struct {
	DatasetID int64 `json:"dataset_id"`
	Filters   []struct {
		Column string   `json:"column"`
		Op     string   `json:"op"`
		Values []string `json:"values"`
	} `json:"filters"`
	GroupBy []struct {
		Column string `json:"column"`
		Bucket string `json:"bucket"`
	} `json:"group_by"`
	Measures []struct {
		Column    string `json:"column"`
		Aggregate string `json:"aggregate"`
	} `json:"measures"`
	OrderBy []struct {
		Output    int    `json:"output"`
		Direction string `json:"direction"`
	} `json:"order_by"`
	Limit int `json:"limit"`
}

func (q toolQuery) toDomain() domain.DataQuery {
	query := domain.DataQuery{DatasetID: q.DatasetID}
	for _, filter := range q.Filters {
		query.Filters = append(query.Filters, domain.Filter{Column: filter.Column, Op: domain.FilterOp(filter.Op), Values: filter.Values})
	}
	for _, group := range q.GroupBy {
		query.GroupBy = append(query.GroupBy, domain.GroupBy{Column: group.Column, Bucket: domain.Bucket(group.Bucket)})
	}
	for _, measure := range q.Measures {
		query.Measures = append(query.Measures, domain.Measure{Column: measure.Column, Aggregate: domain.Aggregate(measure.Aggregate)})
	}
	for _, order := range q.OrderBy {
		query.OrderBy = append(query.OrderBy, domain.Order{Output: order.Output, Direction: order.Direction})
	}
	if q.Limit > 0 {
		limit := q.Limit
		query.Limit = &limit
	}
	return query
}

func (e *execution) datasetFor(query domain.DataQuery) (domain.Dataset, error) {
	dataset, found := e.catalog[query.DatasetID]
	if !found {
		ids := make([]string, 0, len(e.catalog))
		for _, item := range sortedDatasets(e.catalog) {
			ids = append(ids, fmt.Sprintf("%d «%s»", item.ID, item.DisplayName()))
		}
		known := "ninguna"
		if len(ids) > 0 {
			known = strings.Join(ids, ", ")
		}
		return domain.Dataset{}, rejection("La tabla %d no existe. Las tablas son: %s.", query.DatasetID, known)
	}
	return dataset, nil
}

func plain(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func cellText(value any) string {
	switch typed := value.(type) {
	case nil:
		return "(sin dato)"
	case float64:
		return plain(roundTo(typed, 4))
	case string:
		return typed
	}
	return fmt.Sprint(value)
}

func roundTo(value float64, decimals int) float64 {
	scale := 1.0
	for range decimals {
		scale *= 10
	}
	return float64(int64(value*scale+copySign(0.5, value))) / scale
}

func copySign(magnitude, sign float64) float64 {
	if sign < 0 {
		return -magnitude
	}
	return magnitude
}

func (e *execution) queryData(ctx context.Context, raw json.RawMessage) (toolOutcome, error) {
	input, err := decodeInput[toolQuery](raw)
	if err != nil {
		return toolOutcome{}, err
	}
	query := input.toDomain()
	dataset, err := e.datasetFor(query)
	if err != nil {
		return toolOutcome{}, err
	}
	result, err := e.service.Calc.Run(ctx, e.catalog, query)
	if err != nil {
		return toolOutcome{}, err
	}
	summary := "Consultó " + domain.SourceLabel(query, dataset.Columns, dataset.DisplayName())
	if len(result.Rows) == 0 {
		return toolOutcome{output: "La consulta no devolvió filas; revisa los filtros.", summary: summary}, nil
	}
	rows := result.Rows
	truncated := false
	if len(rows) > domain.MaxQueryRowsForAgent {
		rows, truncated = rows[:domain.MaxQueryRowsForAgent], true
	}
	var builder strings.Builder
	builder.WriteString(strings.Join(domain.OutputLabels(query, dataset.Columns), " | ") + "\n")
	groups := len(query.GroupBy)
	for _, row := range rows {
		cells := make([]string, len(row))
		groupValues := make([]string, 0, groups)
		complete := true
		for index, value := range row {
			cells[index] = cellText(value)
			if index < groups {
				if value == nil {
					complete = false
				}
				groupValues = append(groupValues, groupKey(value))
			}
		}
		builder.WriteString(strings.Join(cells, " | ") + "\n")
		if !complete {
			continue
		}
		for measure := range query.Measures {
			value, ok := row[groups+measure].(float64)
			if !ok {
				continue
			}
			scalar, err := query.Scalar(groupValues, measure, dataset.Columns)
			if err != nil {
				continue
			}
			e.ledger = append(e.ledger, domain.LedgerValue{ID: fmt.Sprintf("v%d", len(e.ledger)+1), Value: value, Label: summary, Formula: domain.Formula{Op: domain.FormulaValue, Operands: []domain.DataQuery{scalar}}})
		}
	}
	if truncated {
		fmt.Fprintf(&builder, "(se muestran las primeras %d filas; agrega un límite u orden para ver las que importan)\n", domain.MaxQueryRowsForAgent)
	}
	return toolOutcome{output: builder.String(), summary: summary}, nil
}

func groupKey(value any) string {
	if number, ok := value.(float64); ok {
		return plain(number)
	}
	return fmt.Sprint(value)
}

type calculateInput struct {
	Op       string      `json:"op"`
	Operands []toolQuery `json:"operands"`
}

var operationLabels = map[domain.FormulaOp]string{
	domain.FormulaValue: "un valor", domain.FormulaPctChange: "una variación porcentual", domain.FormulaDifference: "una diferencia",
	domain.FormulaRatio: "una razón", domain.FormulaShare: "una participación", domain.FormulaSum: "una suma",
}

func (e *execution) calculate(ctx context.Context, raw json.RawMessage) (toolOutcome, error) {
	input, err := decodeInput[calculateInput](raw)
	if err != nil {
		return toolOutcome{}, err
	}
	formula := domain.Formula{Op: domain.FormulaOp(input.Op)}
	for _, operand := range input.Operands {
		formula.Operands = append(formula.Operands, operand.toDomain())
	}
	value, err := e.service.Calc.Evaluate(ctx, e.catalog, formula)
	if err != nil {
		if err == domain.ErrFormulaZero {
			return toolOutcome{}, rejection("El cálculo divide entre cero.")
		}
		return toolOutcome{}, err
	}
	e.ledger = append(e.ledger, domain.LedgerValue{ID: fmt.Sprintf("v%d", len(e.ledger)+1), Value: value, Label: input.Op, Formula: formula})
	summary := "Calculó " + operationLabels[formula.Op]
	return toolOutcome{output: fmt.Sprintf("Resultado: %s", plain(roundTo(value, 4))), summary: summary}, nil
}

type outlineInput struct {
	Title  string `json:"title"`
	Slides []struct {
		Title  string `json:"title"`
		Layout string `json:"layout"`
		Brief  string `json:"brief"`
	} `json:"slides"`
}

func (e *execution) setOutline(ctx context.Context, raw json.RawMessage) (toolOutcome, error) {
	input, err := decodeInput[outlineInput](raw)
	if err != nil {
		return toolOutcome{}, err
	}
	title, err := domain.NormalizeTitle(input.Title)
	if err != nil {
		return toolOutcome{}, err
	}
	outline := domain.Outline{Title: title}
	for index, item := range input.Slides {
		outline.Slides = append(outline.Slides, domain.OutlineSlide{Position: index + 1, Title: item.Title, Layout: domain.Layout(item.Layout), Brief: item.Brief})
	}
	if err := domain.ValidateOutline(outline); err != nil {
		return toolOutcome{}, err
	}
	preferences, err := e.service.Preferences.List(ctx, e.presentation.AccountID)
	if err != nil {
		return toolOutcome{}, err
	}
	for _, preference := range preferences {
		outline.Preferences = append(outline.Preferences, domain.AppliedPreference{ID: preference.ID, Text: preference.Text})
	}
	e.rules.OutlineSet = true
	e.run.Outline = &outline
	before := domain.PresentationState{Title: e.presentation.Title, TemplateID: e.presentation.TemplateID, Theme: e.presentation.Theme}
	after := before
	after.Title = title
	outcome, _, err := e.commit(ctx, nil, []domain.Change{{Kind: domain.ChangePresentationUpdated, BeforeState: &before, AfterState: &after}})
	if err != nil {
		return toolOutcome{}, err
	}
	e.service.Events.Update(e.run.ID, func(run *domain.Run) { run.Outline = &outline }, &domain.RunEvent{Name: domain.EventOutline, Data: outline})
	e.publishPresentation(outcome.Number)
	return toolOutcome{output: fmt.Sprintf("Esquema fijado: %d diapositivas. Crea cada una con create_slide.", len(outline.Slides)), summary: fmt.Sprintf("Planeó %d diapositivas", len(outline.Slides))}, nil
}

type slideIDsInput struct {
	SlideIDs []int64 `json:"slide_ids"`
}

type layoutInput struct {
	SlideID int64  `json:"slide_id"`
	Layout  string `json:"layout"`
}

type moveInput struct {
	SlideID  int64 `json:"slide_id"`
	Position int   `json:"position"`
}

func (e *execution) slideByID(slides []domain.Slide, id int64) (domain.Slide, error) {
	for _, slide := range slides {
		if slide.ID == id {
			return slide, nil
		}
	}
	ids := make([]string, len(slides))
	for index, slide := range slides {
		ids[index] = fmt.Sprintf("%d (posición %d)", slide.ID, slide.Position)
	}
	return domain.Slide{}, rejection("La diapositiva %d no existe. Las diapositivas son: %s.", id, strings.Join(ids, ", "))
}

func (e *execution) setLayout(ctx context.Context, raw json.RawMessage) (toolOutcome, error) {
	input, err := decodeInput[layoutInput](raw)
	if err != nil {
		return toolOutcome{}, err
	}
	layout := domain.Layout(input.Layout)
	if !layout.Valid() {
		return toolOutcome{}, rejection("El diseño «%s» no existe.", input.Layout)
	}
	if err := e.rules.CheckChange([]int64{input.SlideID}); err != nil {
		return toolOutcome{}, err
	}
	var position int
	_, slides, err := e.commit(ctx, func(slides []domain.Slide) ([]domain.Slide, error) {
		target, err := e.slideByID(slides, input.SlideID)
		if err != nil {
			return nil, err
		}
		position = target.Position
		next := target.WithLayout(layout)
		if err := next.ValidateStructure(false); err != nil {
			return nil, err
		}
		return replaceSlide(slides, next.Refresh()), nil
	}, nil)
	if err != nil {
		return toolOutcome{}, err
	}
	e.rules.NoteChange([]int64{input.SlideID})
	_ = slides
	return toolOutcome{output: "Diseño cambiado.", summary: fmt.Sprintf("Cambió el diseño de la diapositiva %d a %s", position, layout), slideIDs: []int64{input.SlideID}}, nil
}

func replaceSlide(slides []domain.Slide, replacement domain.Slide) []domain.Slide {
	result := slices.Clone(slides)
	for index := range result {
		if result[index].ID == replacement.ID {
			result[index] = replacement
		}
	}
	return result
}

func (e *execution) moveSlide(ctx context.Context, raw json.RawMessage) (toolOutcome, error) {
	input, err := decodeInput[moveInput](raw)
	if err != nil {
		return toolOutcome{}, err
	}
	if err := e.rules.CheckChange([]int64{input.SlideID}); err != nil {
		return toolOutcome{}, err
	}
	_, _, err = e.commit(ctx, func(slides []domain.Slide) ([]domain.Slide, error) {
		if _, err := e.slideByID(slides, input.SlideID); err != nil {
			return nil, err
		}
		return domain.MoveSlide(slides, input.SlideID, input.Position)
	}, nil)
	if err != nil {
		return toolOutcome{}, err
	}
	e.rules.NoteChange([]int64{input.SlideID})
	return toolOutcome{output: "Diapositiva movida.", summary: fmt.Sprintf("Movió una diapositiva a la posición %d", input.Position), slideIDs: []int64{input.SlideID}}, nil
}

func (e *execution) deleteSlides(ctx context.Context, raw json.RawMessage) (toolOutcome, error) {
	input, err := decodeInput[slideIDsInput](raw)
	if err != nil {
		return toolOutcome{}, err
	}
	if len(input.SlideIDs) == 0 {
		return toolOutcome{}, rejection("Indica al menos una diapositiva.")
	}
	if err := e.rules.CheckChange(input.SlideIDs); err != nil {
		return toolOutcome{}, err
	}
	var positions []int
	_, _, err = e.commit(ctx, func(slides []domain.Slide) ([]domain.Slide, error) {
		for _, id := range input.SlideIDs {
			target, err := e.slideByID(slides, id)
			if err != nil {
				return nil, err
			}
			positions = append(positions, target.Position)
		}
		return domain.DeleteSlides(slides, input.SlideIDs)
	}, nil)
	if err != nil {
		return toolOutcome{}, err
	}
	e.rules.NoteChange(input.SlideIDs)
	return toolOutcome{output: "Diapositivas eliminadas.", summary: "Eliminó " + domain.PluralSlides(positions), slideIDs: input.SlideIDs}, nil
}

type templateInput struct {
	TemplateID int64 `json:"template_id"`
}

func (e *execution) applyTemplate(ctx context.Context, raw json.RawMessage) (toolOutcome, error) {
	input, err := decodeInput[templateInput](raw)
	if err != nil {
		return toolOutcome{}, err
	}
	template, err := e.service.Templates.Find(ctx, e.presentation.AccountID, input.TemplateID)
	if err != nil {
		return toolOutcome{}, rejection("La plantilla %d no existe.", input.TemplateID)
	}
	var outcomeNumber int64
	err = e.service.Tx.InTx(ctx, func(ctx context.Context) error {
		presentation, err := e.service.Presentations.FindForUpdate(ctx, e.presentation.AccountID, e.presentation.ID)
		if err != nil {
			return err
		}
		theme, err := e.service.Template.ThemeFor(ctx, presentation, template)
		if err != nil {
			return err
		}
		before := domain.PresentationState{Title: presentation.Title, TemplateID: presentation.TemplateID, Theme: presentation.Theme}
		after := domain.PresentationState{Title: presentation.Title, TemplateID: &template.ID, Theme: theme}
		outcome, err := e.service.Editing.Commit(ctx, e.commitOf(presentation, []domain.Change{{Kind: domain.ChangePresentationUpdated, BeforeState: &before, AfterState: &after}}))
		if err != nil {
			return err
		}
		e.noteRevision(outcome.Revision)
		outcomeNumber = outcome.Number
		return nil
	})
	if err != nil {
		return toolOutcome{}, err
	}
	e.publishPresentation(outcomeNumber)
	return toolOutcome{output: "Plantilla cambiada.", summary: "Cambió la plantilla a " + template.Name}, nil
}

type preferenceInput struct {
	Category string `json:"category"`
	Text     string `json:"text"`
}

func (e *execution) proposePreference(ctx context.Context, raw json.RawMessage) (toolOutcome, error) {
	input, err := decodeInput[preferenceInput](raw)
	if err != nil {
		return toolOutcome{}, err
	}
	category, preferenceText, err := domain.NormalizePreference(domain.PreferenceCategory(input.Category), input.Text)
	if err != nil {
		return toolOutcome{}, err
	}
	existing, err := e.service.Preferences.List(ctx, e.presentation.AccountID)
	if err != nil {
		return toolOutcome{}, err
	}
	if domain.IsDuplicatePreference(preferenceText, existing, 0) {
		return toolOutcome{}, rejection("La persona ya tiene guardada esa preferencia.")
	}
	offer, err := e.service.Agent.CreateOffer(ctx, domain.Offer{RunID: e.run.ID, AccountID: e.presentation.AccountID, PresentationID: e.presentation.ID, Category: category, Text: preferenceText, Status: domain.OfferPending})
	if err != nil {
		return toolOutcome{}, err
	}
	e.rules.Proposed = true
	e.run.Offer = &offer
	e.service.Events.Update(e.run.ID, func(run *domain.Run) { run.Offer = &offer }, &domain.RunEvent{Name: domain.EventOffer, Data: offer})
	return toolOutcome{output: "Preferencia propuesta; la persona decide.", summary: "Propuso guardar una preferencia"}, nil
}

type confirmationInput struct {
	Summary  string  `json:"summary"`
	SlideIDs []int64 `json:"slide_ids"`
}

func (e *execution) askConfirmation(ctx context.Context, raw json.RawMessage) (toolOutcome, error) {
	input, err := decodeInput[confirmationInput](raw)
	if err != nil {
		return toolOutcome{}, err
	}
	summary := strings.TrimSpace(input.Summary)
	if summary == "" {
		return toolOutcome{}, rejection("Escribe qué cambiarías.")
	}
	slides, err := e.service.Slides.List(ctx, e.presentation.ID)
	if err != nil {
		return toolOutcome{}, err
	}
	for _, id := range input.SlideIDs {
		if _, err := e.slideByID(slides, id); err != nil {
			return toolOutcome{}, err
		}
	}
	ids := input.SlideIDs
	if ids == nil {
		ids = []int64{}
	}
	confirmation := domain.Confirmation{Summary: summary, SlideIDs: ids}
	e.rules.AskedConfirm, e.asked = true, true
	e.run.Confirmation = &confirmation
	e.service.Events.Update(e.run.ID, func(run *domain.Run) { run.Confirmation = &confirmation }, &domain.RunEvent{Name: domain.EventConfirmation, Data: confirmation})
	return toolOutcome{output: "Confirmación pedida. Termina tu respuesta.", summary: "Pidió confirmación", slideIDs: ids}, nil
}

type suggestionsInput struct {
	Items []string `json:"items"`
}

func (e *execution) suggestNext(raw json.RawMessage) (toolOutcome, error) {
	input, err := decodeInput[suggestionsInput](raw)
	if err != nil {
		return toolOutcome{}, err
	}
	items, err := domain.ValidateSuggestions(input.Items)
	if err != nil {
		return toolOutcome{}, err
	}
	e.run.Suggestions = items
	e.service.Events.Update(e.run.ID, func(run *domain.Run) { run.Suggestions = items }, &domain.RunEvent{Name: domain.EventSuggestions, Data: domain.SuggestionsEvent{Items: items}})
	return toolOutcome{output: "Sugerencias registradas.", summary: "Sugirió siguientes pasos"}, nil
}
