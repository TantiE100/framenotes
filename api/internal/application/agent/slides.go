package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"framenotes/api/internal/domain"
)

type toolElement struct {
	ID         string     `json:"id"`
	Type       string     `json:"type"`
	Slot       string     `json:"slot"`
	Text       string     `json:"text"`
	Author     string     `json:"author"`
	Heading    string     `json:"heading"`
	Items      []string   `json:"items"`
	ChartType  string     `json:"chart_type"`
	Query      toolQuery  `json:"query"`
	Category   string     `json:"category"`
	Series     string     `json:"series"`
	Unit       string     `json:"unit"`
	Value      string     `json:"value"`
	Label      string     `json:"label"`
	Comparison string     `json:"comparison"`
	Header     []string   `json:"header"`
	Rows       [][]string `json:"rows"`
	AssetID    int64      `json:"asset_id"`
	Alt        string     `json:"alt"`
	Name       string     `json:"name"`
}

type toolCitation struct {
	SourceID int64  `json:"source_id"`
	Page     int    `json:"page"`
	Section  string `json:"section"`
	Quote    string `json:"quote"`
	Claim    string `json:"claim"`
}

type createInput struct {
	Position  int            `json:"position"`
	Layout    string         `json:"layout"`
	Elements  []toolElement  `json:"elements"`
	Notes     string         `json:"notes"`
	Citations []toolCitation `json:"citations"`
}

type updateInput struct {
	SlideID   int64          `json:"slide_id"`
	Layout    string         `json:"layout"`
	Elements  []toolElement  `json:"elements"`
	Notes     string         `json:"notes"`
	Citations []toolCitation `json:"citations"`
}

func (e *execution) loadFacts(ctx context.Context) error {
	if e.factsLoaded {
		return nil
	}
	for _, source := range e.sources {
		chunks, err := e.service.Source.Chunks(ctx, source.ID)
		if err != nil {
			return err
		}
		for _, chunk := range chunks {
			var section *string
			if chunk.Section != "" {
				value := chunk.Section
				section = &value
			}
			e.sourceFacts = append(e.sourceFacts, domain.SourceNumbers(source.ID, source.Name, chunk.Page, section, chunk.Text)...)
		}
	}
	e.factsLoaded = true
	return nil
}

func (e *execution) origins(ctx context.Context, slides []domain.Slide) (domain.Origins, error) {
	if err := e.loadFacts(ctx); err != nil {
		return domain.Origins{}, err
	}
	var known []domain.Figure
	for _, slide := range slides {
		for _, figure := range slide.Content.Figures {
			known = append(known, figure)
		}
	}
	return domain.Origins{
		Ledger: e.ledger, Known: known, Sources: e.sourceFacts, Free: e.free,
		Explain: func(formula domain.Formula) string { return domain.ExplainFormula(formula, e.catalog.Describe) },
	}, nil
}

type builder struct {
	e       *execution
	ctx     context.Context
	origins domain.Origins
	content *domain.Content
	problem []string
}

func (b *builder) resolve(text string) string {
	replaced, unbacked := b.origins.Resolve(text, b.content)
	b.problem = append(b.problem, unbacked...)
	return replaced
}

func (b *builder) check(text string) string {
	_, unbacked := b.origins.Resolve(text, &domain.Content{Figures: map[string]domain.Figure{}})
	for _, item := range unbacked {
		if !strings.HasPrefix(item, "{{") {
			b.problem = append(b.problem, item)
		}
	}
	return text
}

func optional(text string) *string {
	if strings.TrimSpace(text) == "" {
		return nil
	}
	value := text
	return &value
}

func (b *builder) element(in toolElement, existing map[string]bool) (domain.Element, error) {
	element := domain.Element{ID: in.ID, Type: domain.ElementType(in.Type), Slot: domain.Slot(in.Slot)}
	if element.ID != "" && !existing[element.ID] {
		return element, rejection("El elemento %s no existe en la diapositiva; deja el id vacío para uno nuevo.", element.ID)
	}
	if element.ID == "" {
		element.ID = b.content.NextElementID()
		b.content.Elements = append(b.content.Elements, domain.Element{ID: element.ID})
	}
	switch element.Type {
	case domain.ElementTitle, domain.ElementText:
		element.Text = b.resolve(in.Text)
	case domain.ElementQuote:
		element.Text, element.Author = b.resolve(in.Text), optional(in.Author)
	case domain.ElementBullets:
		element.Heading = optional(in.Heading)
		for _, item := range in.Items {
			element.Items = append(element.Items, b.resolve(item))
		}
	case domain.ElementChart:
		query := in.Query.toDomain()
		if _, err := b.e.datasetFor(query); err != nil {
			return element, err
		}
		element.ChartType, element.Query, element.Category, element.Series, element.Unit = domain.ChartType(in.ChartType), &query, in.Category, optional(in.Series), optional(in.Unit)
		if err := element.Validate(); err != nil {
			return element, err
		}
		if err := b.e.service.Calc.BuildChart(b.ctx, b.e.catalog, &element); err != nil {
			return element, err
		}
	case domain.ElementStat:
		replaced := strings.TrimSpace(b.resolve(in.Value))
		if !strings.HasPrefix(replaced, "{{") || !strings.HasSuffix(replaced, "}}") || strings.Count(replaced, "{{") != 1 {
			return element, rejection("La cifra «%s» tiene que ser un valor devuelto por query_data o calculate, sin texto alrededor.", in.Value)
		}
		element.Figure = replaced[2 : len(replaced)-2]
		element.Label, element.Comparison = b.resolve(in.Label), optionalResolved(in.Comparison, b)
	case domain.ElementTable:
		if in.Query.DatasetID != 0 {
			query := in.Query.toDomain()
			if _, err := b.e.datasetFor(query); err != nil {
				return element, err
			}
			element.Query = &query
			if err := b.e.service.Calc.BuildTable(b.ctx, b.e.catalog, &element); err != nil {
				return element, err
			}
		} else {
			element.Header, element.Rows = in.Header, in.Rows
			for _, cell := range in.Header {
				b.check(cell)
			}
			for _, row := range in.Rows {
				for _, cell := range row {
					b.check(cell)
				}
			}
		}
	case domain.ElementImage:
		if _, err := b.e.service.Assets.Find(b.ctx, b.e.presentation.ID, in.AssetID); err != nil {
			return element, rejection("La imagen %d no existe en la presentación.", in.AssetID)
		}
		element.AssetID, element.Alt = in.AssetID, in.Alt
	case domain.ElementIcon:
		element.Name = in.Name
	default:
		return element, rejection("El tipo de elemento «%s» no existe.", in.Type)
	}
	if err := element.Validate(); err != nil {
		return element, err
	}
	return element, nil
}

func optionalResolved(text string, b *builder) *string {
	if strings.TrimSpace(text) == "" {
		return nil
	}
	value := b.resolve(text)
	return &value
}

func (b *builder) citations(items []toolCitation) error {
	for _, item := range items {
		source, err := b.e.sourceByID(item.SourceID)
		if err != nil {
			return err
		}
		chunks, err := b.e.service.Source.Chunks(b.ctx, source.ID)
		if err != nil {
			return err
		}
		var page *int
		if item.Page > 0 {
			page = &item.Page
		}
		if !quoteAppears(chunks, page, item.Section, item.Quote) {
			return rejection("La cita «%s» no aparece en la fuente %d%s. Copia un fragmento exacto del texto.", truncate(item.Quote, 60), source.ID, where(page, item.Section))
		}
		if len([]rune(item.Quote)) > 300 || len([]rune(item.Claim)) > 300 || strings.TrimSpace(item.Claim) == "" {
			return rejection("La cita y lo que afirma deben tener hasta 300 caracteres y no estar vacíos.")
		}
		id := source.ID
		b.content.Citations = append(b.content.Citations, domain.Citation{ID: b.content.NextCitationID(), SourceID: &id, SourceName: source.Name, Page: page, Section: optional(item.Section), Quote: item.Quote, Claim: item.Claim})
	}
	return nil
}

func where(page *int, section string) string {
	switch {
	case page != nil:
		return fmt.Sprintf(" en la página %d", *page)
	case section != "":
		return " en la sección «" + section + "»"
	}
	return ""
}

func quoteAppears(chunks []domain.Chunk, page *int, section, quote string) bool {
	needle := domain.Fold(strings.Join(strings.Fields(quote), " "))
	if needle == "" {
		return false
	}
	for _, chunk := range chunks {
		if page != nil && (chunk.Page == nil || *chunk.Page != *page) {
			continue
		}
		if section != "" && !strings.Contains(domain.Fold(chunk.Section), domain.Fold(section)) {
			continue
		}
		if strings.Contains(domain.Fold(strings.Join(strings.Fields(chunk.Text), " ")), needle) {
			return true
		}
	}
	return false
}

func (b *builder) failure() error {
	if len(b.problem) == 0 {
		return nil
	}
	unique := slices.Compact(b.problem)
	return rejection("Estas cifras no tienen origen: %s. Consúltalas con query_data, calcúlalas con calculate o cítalas de una fuente; si no tienes el dato, escribe [Pendiente: qué falta].", strings.Join(unique, ", "))
}

func (e *execution) createSlide(ctx context.Context, raw json.RawMessage) (toolOutcome, error) {
	input, err := decodeInput[createInput](raw)
	if err != nil {
		return toolOutcome{}, err
	}
	layout := domain.Layout(input.Layout)
	if !layout.Valid() {
		return toolOutcome{}, rejection("El diseño «%s» no existe.", input.Layout)
	}
	var created domain.Slide
	outcome, slides, err := e.commit(ctx, func(slides []domain.Slide) ([]domain.Slide, error) {
		origins, err := e.origins(ctx, slides)
		if err != nil {
			return nil, err
		}
		build := &builder{e: e, ctx: ctx, origins: origins, content: &domain.Content{Figures: map[string]domain.Figure{}}}
		var built []domain.Element
		for _, item := range input.Elements {
			if item.ID != "" {
				return nil, rejection("Una diapositiva nueva no lleva ids de elementos; déjalos vacíos.")
			}
			element, err := build.element(item, nil)
			if err != nil {
				return nil, err
			}
			built = append(built, element)
			build.content.Elements = built
		}
		build.content.Elements = built
		build.content.Notes = build.check(input.Notes)
		if err := build.citations(input.Citations); err != nil {
			return nil, err
		}
		if err := build.failure(); err != nil {
			return nil, err
		}
		build.content.PruneFigures()
		slide := domain.NewSlide(layout, *build.content)
		if len([]rune(slide.Content.Notes)) > domain.MaxAgentNotesLength {
			return nil, rejection("Las notas pasan de %d caracteres; acórtalas.", domain.MaxAgentNotesLength)
		}
		if err := slide.ValidateStructure(true); err != nil {
			return nil, err
		}
		slide = slide.Refresh()
		created = slide
		position := input.Position
		if e.placeholder != 0 && position <= 1 {
			for index := range slides {
				if slides[index].ID == e.placeholder {
					slide.ID, slide.Position = e.placeholder, 1
					created = slide
					e.placeholder = 0
					return replaceSlide(slides, slide), nil
				}
			}
		}
		if position < 1 || position > len(slides)+1 {
			position = len(slides) + 1
		}
		return domain.InsertSlide(slides, position, slide)
	}, nil)
	if err != nil {
		return toolOutcome{}, err
	}
	var ids []int64
	number := 0
	for _, change := range outcome.Changes {
		if change.Kind == domain.ChangeSlideCreated || (change.Kind == domain.ChangeSlideUpdated && len(ids) == 0) {
			ids = []int64{change.SlideID}
		}
	}
	for _, slide := range slides {
		if len(ids) == 1 && slide.ID == ids[0] {
			number = slide.Position
		}
	}
	return toolOutcome{output: fmt.Sprintf("Diapositiva creada en la posición %d.", number), summary: fmt.Sprintf("Creó la diapositiva %d: «%s»", number, truncate(created.Content.Title(), 50)), slideIDs: ids}, nil
}

func (e *execution) updateSlide(ctx context.Context, raw json.RawMessage) (toolOutcome, error) {
	input, err := decodeInput[updateInput](raw)
	if err != nil {
		return toolOutcome{}, err
	}
	if err := e.rules.CheckChange([]int64{input.SlideID}); err != nil {
		return toolOutcome{}, err
	}
	var position int
	var title string
	_, _, err = e.commit(ctx, func(slides []domain.Slide) ([]domain.Slide, error) {
		target, err := e.slideByID(slides, input.SlideID)
		if err != nil {
			return nil, err
		}
		position = target.Position
		next := target.Clone()
		if input.Layout != "" && domain.Layout(input.Layout) != next.Layout {
			if !domain.Layout(input.Layout).Valid() {
				return nil, rejection("El diseño «%s» no existe.", input.Layout)
			}
			next = next.WithLayout(domain.Layout(input.Layout))
		}
		origins, err := e.origins(ctx, slides)
		if err != nil {
			return nil, err
		}
		build := &builder{e: e, ctx: ctx, origins: origins, content: &next.Content}
		if len(input.Elements) > 0 {
			existing := map[string]bool{}
			for _, element := range next.Content.Elements {
				existing[element.ID] = true
			}
			previous := next.Content.Elements
			build.content.Elements = slices.Clone(previous)
			var built []domain.Element
			for _, item := range input.Elements {
				element, err := build.element(item, existing)
				if err != nil {
					return nil, err
				}
				built = append(built, element)
			}
			build.content.Elements = built
		}
		if input.Notes != "" {
			build.content.Notes = build.check(input.Notes)
			if len([]rune(build.content.Notes)) > domain.MaxAgentNotesLength {
				return nil, rejection("Las notas pasan de %d caracteres; acórtalas.", domain.MaxAgentNotesLength)
			}
		}
		if err := build.citations(input.Citations); err != nil {
			return nil, err
		}
		if err := build.failure(); err != nil {
			return nil, err
		}
		build.content.PruneFigures()
		if err := next.ValidateStructure(true); err != nil {
			return nil, err
		}
		next = next.Refresh()
		title = next.Content.Title()
		return replaceSlide(slides, next), nil
	}, nil)
	if err != nil {
		return toolOutcome{}, err
	}
	e.rules.NoteChange([]int64{input.SlideID})
	return toolOutcome{output: "Diapositiva actualizada.", summary: fmt.Sprintf("Actualizó la diapositiva %d: «%s»", position, truncate(title, 50)), slideIDs: []int64{input.SlideID}}, nil
}
