package wire

import (
	"encoding/json"

	"framenotes/api/internal/domain"
)

type Filter struct {
	Column string   `json:"column"`
	Op     string   `json:"op"`
	Values []string `json:"values"`
}

type GroupBy struct {
	Column string  `json:"column"`
	Bucket *string `json:"bucket"`
}

type Measure struct {
	Column    *string `json:"column"`
	Aggregate string  `json:"aggregate"`
}

type Order struct {
	Output    int    `json:"output"`
	Direction string `json:"direction"`
}

type Query struct {
	DatasetID int64     `json:"dataset_id"`
	Filters   []Filter  `json:"filters"`
	GroupBy   []GroupBy `json:"group_by"`
	Measures  []Measure `json:"measures"`
	OrderBy   []Order   `json:"order_by"`
	Limit     *int      `json:"limit"`
}

func QueryFrom(q domain.DataQuery) Query {
	wire := Query{DatasetID: q.DatasetID, Filters: []Filter{}, GroupBy: []GroupBy{}, Measures: []Measure{}, OrderBy: []Order{}, Limit: q.Limit}
	for _, filter := range q.Filters {
		wire.Filters = append(wire.Filters, Filter{Column: filter.Column, Op: string(filter.Op), Values: filter.Values})
	}
	for _, group := range q.GroupBy {
		var bucket *string
		if group.Bucket != domain.BucketNone {
			value := string(group.Bucket)
			bucket = &value
		}
		wire.GroupBy = append(wire.GroupBy, GroupBy{Column: group.Column, Bucket: bucket})
	}
	for _, measure := range q.Measures {
		var column *string
		if measure.Column != "" {
			value := measure.Column
			column = &value
		}
		wire.Measures = append(wire.Measures, Measure{Column: column, Aggregate: string(measure.Aggregate)})
	}
	for _, order := range q.OrderBy {
		wire.OrderBy = append(wire.OrderBy, Order{Output: order.Output, Direction: order.Direction})
	}
	return wire
}

func (q Query) ToDomain() domain.DataQuery {
	query := domain.DataQuery{DatasetID: q.DatasetID, Limit: q.Limit}
	for _, filter := range q.Filters {
		query.Filters = append(query.Filters, domain.Filter{Column: filter.Column, Op: domain.FilterOp(filter.Op), Values: filter.Values})
	}
	for _, group := range q.GroupBy {
		bucket := domain.BucketNone
		if group.Bucket != nil {
			bucket = domain.Bucket(*group.Bucket)
		}
		query.GroupBy = append(query.GroupBy, domain.GroupBy{Column: group.Column, Bucket: bucket})
	}
	for _, measure := range q.Measures {
		column := ""
		if measure.Column != nil {
			column = *measure.Column
		}
		query.Measures = append(query.Measures, domain.Measure{Column: column, Aggregate: domain.Aggregate(measure.Aggregate)})
	}
	for _, order := range q.OrderBy {
		query.OrderBy = append(query.OrderBy, domain.Order{Output: order.Output, Direction: order.Direction})
	}
	return query
}

type Formula struct {
	Op       string  `json:"op"`
	Operands []Query `json:"operands"`
}

func FormulaFrom(f domain.Formula) Formula {
	wire := Formula{Op: string(f.Op), Operands: []Query{}}
	for _, operand := range f.Operands {
		wire.Operands = append(wire.Operands, QueryFrom(operand))
	}
	return wire
}

func (f Formula) ToDomain() domain.Formula {
	formula := domain.Formula{Op: domain.FormulaOp(f.Op)}
	for _, operand := range f.Operands {
		formula.Operands = append(formula.Operands, operand.ToDomain())
	}
	return formula
}

type Format struct {
	Style    string  `json:"style"`
	Decimals int     `json:"decimals"`
	Scale    string  `json:"scale"`
	Unit     *string `json:"unit"`
}

type Figure struct {
	Text        string   `json:"text"`
	Value       *float64 `json:"value"`
	Explanation *string  `json:"explanation"`
	Formula     *Formula `json:"formula"`
	Format      Format   `json:"format"`
	Status      string   `json:"status"`
}

func FormatFrom(f domain.FigureFormat) Format {
	return Format{Style: string(f.Style), Decimals: f.Decimals, Scale: string(f.Scale), Unit: f.Unit}
}

func (f Format) ToDomain() domain.FigureFormat {
	return domain.FigureFormat{Style: domain.FigureStyle(f.Style), Decimals: f.Decimals, Scale: domain.FigureScale(f.Scale), Unit: f.Unit}
}

func FigureFrom(f domain.Figure) Figure {
	figure := Figure{Text: f.Text, Value: f.Value, Format: FormatFrom(f.Format), Status: string(f.Status)}
	if f.Explanation != "" {
		explanation := f.Explanation
		figure.Explanation = &explanation
	}
	if f.Formula != nil {
		formula := FormulaFrom(*f.Formula)
		figure.Formula = &formula
	}
	return figure
}

func (f Figure) ToDomain() domain.Figure {
	figure := domain.Figure{Text: f.Text, Value: f.Value, Format: f.Format.ToDomain(), Status: domain.FigureStatus(f.Status)}
	if f.Explanation != nil {
		figure.Explanation = *f.Explanation
	}
	if f.Formula != nil {
		formula := f.Formula.ToDomain()
		figure.Formula = &formula
	}
	return figure
}

type Series struct {
	Name   string     `json:"name"`
	Values []*float64 `json:"values"`
}

type ChartData struct {
	Categories   []string `json:"categories"`
	Series       []Series `json:"series"`
	MeasureLabel string   `json:"measure_label"`
	SourceLabel  string   `json:"source_label"`
}

func ChartDataFrom(d domain.ChartData) ChartData {
	wire := ChartData{Categories: d.Categories, Series: []Series{}, MeasureLabel: d.MeasureLabel, SourceLabel: d.SourceLabel}
	if wire.Categories == nil {
		wire.Categories = []string{}
	}
	for _, series := range d.Series {
		values := series.Values
		if values == nil {
			values = []*float64{}
		}
		wire.Series = append(wire.Series, Series{Name: series.Name, Values: values})
	}
	return wire
}

func (d ChartData) ToDomain() domain.ChartData {
	data := domain.ChartData{Categories: d.Categories, MeasureLabel: d.MeasureLabel, SourceLabel: d.SourceLabel}
	for _, series := range d.Series {
		data.Series = append(data.Series, domain.ChartSeries{Name: series.Name, Values: series.Values})
	}
	return data
}

type Element struct {
	ID         string     `json:"id"`
	Type       string     `json:"type"`
	Slot       string     `json:"slot"`
	Text       string     `json:"text,omitempty"`
	Heading    *string    `json:"heading,omitempty"`
	Items      []string   `json:"items,omitempty"`
	ChartType  string     `json:"chart_type,omitempty"`
	Query      *Query     `json:"query,omitempty"`
	Category   string     `json:"category,omitempty"`
	Series     *string    `json:"series,omitempty"`
	Unit       *string    `json:"unit,omitempty"`
	Data       *ChartData `json:"data,omitempty"`
	Status     string     `json:"status,omitempty"`
	Figure     string     `json:"figure,omitempty"`
	Label      string     `json:"label,omitempty"`
	Comparison *string    `json:"comparison,omitempty"`
	Header     []string   `json:"header,omitempty"`
	Rows       [][]string `json:"rows,omitempty"`
	Author     *string    `json:"author,omitempty"`
	AssetID    int64      `json:"asset_id,omitempty"`
	Alt        string     `json:"alt,omitempty"`
	Name       string     `json:"name,omitempty"`
}

func (e Element) MarshalJSON() ([]byte, error) {
	base := map[string]any{"id": e.ID, "type": e.Type, "slot": e.Slot}
	switch domain.ElementType(e.Type) {
	case domain.ElementTitle, domain.ElementText:
		base["text"] = e.Text
	case domain.ElementBullets:
		base["heading"] = e.Heading
		base["items"] = nonNil(e.Items)
	case domain.ElementChart:
		base["chart_type"], base["query"], base["category"], base["series"], base["unit"], base["data"], base["status"] = e.ChartType, e.Query, e.Category, e.Series, e.Unit, e.Data, e.Status
	case domain.ElementStat:
		base["figure"], base["label"], base["comparison"] = e.Figure, e.Label, e.Comparison
	case domain.ElementTable:
		base["query"], base["header"], base["rows"], base["status"] = e.Query, nonNil(e.Header), nonNilRows(e.Rows), e.Status
	case domain.ElementQuote:
		base["text"], base["author"] = e.Text, e.Author
	case domain.ElementImage:
		base["asset_id"], base["alt"] = e.AssetID, e.Alt
	case domain.ElementIcon:
		base["name"] = e.Name
	}
	return json.Marshal(base)
}

func nonNil(items []string) []string {
	if items == nil {
		return []string{}
	}
	return items
}

func nonNilRows(rows [][]string) [][]string {
	if rows == nil {
		return [][]string{}
	}
	return rows
}

func ElementFrom(e domain.Element) Element {
	wire := Element{ID: e.ID, Type: string(e.Type), Slot: string(e.Slot), Text: e.Text, Heading: e.Heading, Items: e.Items, Category: e.Category, Series: e.Series, Unit: e.Unit,
		Figure: e.Figure, Label: e.Label, Comparison: e.Comparison, Header: e.Header, Rows: e.Rows, Author: e.Author, AssetID: e.AssetID, Alt: e.Alt, Name: e.Name}
	if e.Type == domain.ElementChart {
		wire.ChartType = string(e.ChartType)
		data := ChartDataFrom(e.Data)
		wire.Data = &data
	}
	if e.Type == domain.ElementChart || e.Type == domain.ElementTable {
		wire.Status = string(e.Status)
		if wire.Status == "" {
			wire.Status = string(domain.StatusOK)
		}
	}
	if e.Query != nil {
		query := QueryFrom(*e.Query)
		wire.Query = &query
	}
	return wire
}

func (e Element) ToDomain() domain.Element {
	element := domain.Element{ID: e.ID, Type: domain.ElementType(e.Type), Slot: domain.Slot(e.Slot), Text: e.Text, Heading: e.Heading, Items: e.Items, ChartType: domain.ChartType(e.ChartType),
		Category: e.Category, Series: e.Series, Unit: e.Unit, Status: domain.FigureStatus(e.Status), Figure: e.Figure, Label: e.Label, Comparison: e.Comparison,
		Header: e.Header, Rows: e.Rows, Author: e.Author, AssetID: e.AssetID, Alt: e.Alt, Name: e.Name}
	if e.Query != nil {
		query := e.Query.ToDomain()
		element.Query = &query
	}
	if e.Data != nil {
		element.Data = e.Data.ToDomain()
	}
	return element
}

type Citation struct {
	ID         string  `json:"id"`
	SourceID   *int64  `json:"source_id"`
	SourceName string  `json:"source_name"`
	Page       *int    `json:"page"`
	Section    *string `json:"section"`
	Quote      string  `json:"quote"`
	Claim      string  `json:"claim"`
}

type Review struct {
	Code      string  `json:"code"`
	Message   string  `json:"message"`
	ElementID *string `json:"element_id"`
}

type Content struct {
	Elements  []Element         `json:"elements"`
	Figures   map[string]Figure `json:"figures"`
	Notes     string            `json:"notes"`
	Citations []Citation        `json:"citations"`
	Review    []Review          `json:"review"`
}

func ContentFrom(c domain.Content) Content {
	wire := Content{Elements: []Element{}, Figures: map[string]Figure{}, Notes: c.Notes, Citations: []Citation{}, Review: []Review{}}
	for _, element := range c.Elements {
		wire.Elements = append(wire.Elements, ElementFrom(element))
	}
	for key, figure := range c.Figures {
		wire.Figures[key] = FigureFrom(figure)
	}
	for _, citation := range c.Citations {
		wire.Citations = append(wire.Citations, Citation{ID: citation.ID, SourceID: citation.SourceID, SourceName: citation.SourceName, Page: citation.Page, Section: citation.Section, Quote: citation.Quote, Claim: citation.Claim})
	}
	for _, review := range c.Review {
		var elementID *string
		if review.ElementID != "" {
			id := review.ElementID
			elementID = &id
		}
		wire.Review = append(wire.Review, Review{Code: string(review.Code), Message: review.Message, ElementID: elementID})
	}
	return wire
}

func (c Content) ToDomain() domain.Content {
	content := domain.Content{Figures: map[string]domain.Figure{}, Notes: c.Notes}
	for _, element := range c.Elements {
		content.Elements = append(content.Elements, element.ToDomain())
	}
	for key, figure := range c.Figures {
		content.Figures[key] = figure.ToDomain()
	}
	for _, citation := range c.Citations {
		content.Citations = append(content.Citations, domain.Citation{ID: citation.ID, SourceID: citation.SourceID, SourceName: citation.SourceName, Page: citation.Page, Section: citation.Section, Quote: citation.Quote, Claim: citation.Claim})
	}
	for _, review := range c.Review {
		element := ""
		if review.ElementID != nil {
			element = *review.ElementID
		}
		content.Review = append(content.Review, domain.Review{Code: domain.ReviewCode(review.Code), Message: review.Message, ElementID: element})
	}
	return content
}

type Slide struct {
	ID        int64             `json:"id"`
	Position  int               `json:"position"`
	Layout    string            `json:"layout"`
	Elements  []Element         `json:"elements"`
	Figures   map[string]Figure `json:"figures"`
	Notes     string            `json:"notes"`
	Citations []Citation        `json:"citations"`
	Review    []Review          `json:"review"`
}

func SlideFrom(s domain.Slide) Slide {
	content := ContentFrom(s.Content)
	return Slide{ID: s.ID, Position: s.Position, Layout: string(s.Layout), Elements: content.Elements, Figures: content.Figures, Notes: content.Notes, Citations: content.Citations, Review: content.Review}
}

func GuestSlide(s domain.Slide) Slide {
	slide := SlideFrom(s)
	slide.Notes = ""
	slide.Citations = []Citation{}
	slide.Review = []Review{}
	for key, figure := range slide.Figures {
		figure.Explanation, figure.Formula = nil, nil
		slide.Figures[key] = figure
	}
	for index := range slide.Elements {
		slide.Elements[index].Query = nil
	}
	return slide
}

type Snapshot struct {
	Position int     `json:"position"`
	Layout   string  `json:"layout"`
	Content  Content `json:"content"`
	ID       int64   `json:"id"`
}

func SnapshotFrom(s domain.Slide) Snapshot {
	return Snapshot{ID: s.ID, Position: s.Position, Layout: string(s.Layout), Content: ContentFrom(s.Content)}
}

func (s Snapshot) ToDomain() domain.Slide {
	return domain.Slide{ID: s.ID, Position: s.Position, Layout: domain.Layout(s.Layout), Content: s.Content.ToDomain()}
}

type Colors struct {
	Background string `json:"background"`
	Surface    string `json:"surface"`
	Text       string `json:"text"`
	Muted      string `json:"muted"`
	Primary    string `json:"primary"`
	OnPrimary  string `json:"on_primary"`
	Accent     string `json:"accent"`
	Grid       string `json:"grid"`
}

type FontPair struct {
	Web    string `json:"web"`
	Office string `json:"office"`
}

type Fonts struct {
	Heading FontPair `json:"heading"`
	Body    FontPair `json:"body"`
}

type Theme struct {
	Family      string   `json:"family"`
	Colors      Colors   `json:"colors"`
	Palette     []string `json:"palette"`
	Fonts       Fonts    `json:"fonts"`
	LogoAssetID *int64   `json:"logo_asset_id"`
	Transition  string   `json:"transition"`
}

func ThemeFrom(t domain.Theme) Theme {
	c := t.Colors
	return Theme{
		Family: string(t.Family), Palette: t.Palette, LogoAssetID: t.LogoAssetID, Transition: string(t.Transition),
		Colors: Colors{Background: c.Background, Surface: c.Surface, Text: c.Text, Muted: c.Muted, Primary: c.Primary, OnPrimary: c.OnPrimary, Accent: c.Accent, Grid: c.Grid},
		Fonts: Fonts{
			Heading: FontPair{Web: t.Fonts.Heading.Web, Office: t.Fonts.Heading.Office},
			Body:    FontPair{Web: t.Fonts.Body.Web, Office: t.Fonts.Body.Office},
		},
	}
}

func (t Theme) ToDomain() domain.Theme {
	c := t.Colors
	return domain.Theme{
		Family: domain.Family(t.Family), Palette: t.Palette, LogoAssetID: t.LogoAssetID, Transition: domain.Transition(t.Transition),
		Colors: domain.ThemeColors{Background: c.Background, Surface: c.Surface, Text: c.Text, Muted: c.Muted, Primary: c.Primary, OnPrimary: c.OnPrimary, Accent: c.Accent, Grid: c.Grid},
		Fonts: domain.ThemeFonts{
			Heading: domain.FontPair{Web: t.Fonts.Heading.Web, Office: t.Fonts.Heading.Office},
			Body:    domain.FontPair{Web: t.Fonts.Body.Web, Office: t.Fonts.Body.Office},
		},
	}
}

type PresentationState struct {
	Title      string `json:"title"`
	TemplateID *int64 `json:"template_id"`
	Theme      Theme  `json:"theme"`
}

func StateFrom(s domain.PresentationState) PresentationState {
	return PresentationState{Title: s.Title, TemplateID: s.TemplateID, Theme: ThemeFrom(s.Theme)}
}

func (s PresentationState) ToDomain() domain.PresentationState {
	return domain.PresentationState{Title: s.Title, TemplateID: s.TemplateID, Theme: s.Theme.ToDomain()}
}

type Failure struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}
