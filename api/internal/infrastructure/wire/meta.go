package wire

import "framenotes/api/internal/domain"

type Column struct {
	Key          string `json:"key"`
	Label        string `json:"label"`
	Type         string `json:"type"`
	DetectedType string `json:"detected_type"`
	EmptyCount   int    `json:"empty_count"`
}

func ColumnsFrom(columns []domain.Column) []Column {
	items := make([]Column, 0, len(columns))
	for _, c := range columns {
		items = append(items, Column{Key: c.Key, Label: c.Label, Type: string(c.Type), DetectedType: string(c.DetectedType), EmptyCount: c.EmptyCount})
	}
	return items
}

func ColumnsTo(columns []Column) []domain.Column {
	items := make([]domain.Column, 0, len(columns))
	for _, c := range columns {
		items = append(items, domain.Column{Key: c.Key, Label: c.Label, Type: domain.ColumnType(c.Type), DetectedType: domain.ColumnType(c.DetectedType), EmptyCount: c.EmptyCount})
	}
	return items
}

type Sheet struct {
	Name    string `json:"name"`
	Rows    int    `json:"rows"`
	Columns int    `json:"columns"`
}

func SheetsFrom(sheets []domain.SheetInfo) []Sheet {
	items := make([]Sheet, 0, len(sheets))
	for _, s := range sheets {
		items = append(items, Sheet{Name: s.Name, Rows: s.Rows, Columns: s.Columns})
	}
	return items
}

func SheetsTo(sheets []Sheet) []domain.SheetInfo {
	items := make([]domain.SheetInfo, 0, len(sheets))
	for _, s := range sheets {
		items = append(items, domain.SheetInfo{Name: s.Name, Rows: s.Rows, Columns: s.Columns})
	}
	return items
}

type Outline struct {
	Title string `json:"title"`
	Page  *int   `json:"page"`
}

func OutlineFrom(entries []domain.OutlineEntry) []Outline {
	items := make([]Outline, 0, len(entries))
	for _, e := range entries {
		items = append(items, Outline{Title: e.Title, Page: e.Page})
	}
	return items
}

func OutlineTo(entries []Outline) []domain.OutlineEntry {
	items := make([]domain.OutlineEntry, 0, len(entries))
	for _, e := range entries {
		items = append(items, domain.OutlineEntry{Title: e.Title, Page: e.Page})
	}
	return items
}

type Finding struct {
	ID     string `json:"id"`
	Text   string `json:"text"`
	Figure Figure `json:"figure"`
	Query  *Query `json:"query"`
	Layout string `json:"layout"`
}

func FindingsFrom(findings []domain.Finding) []Finding {
	items := make([]Finding, 0, len(findings))
	for _, f := range findings {
		item := Finding{ID: f.ID, Text: f.Text, Figure: FigureFrom(f.Figure), Layout: string(f.Layout)}
		if f.Query != nil {
			query := QueryFrom(*f.Query)
			item.Query = &query
		}
		items = append(items, item)
	}
	return items
}

func FindingsTo(findings []Finding) []domain.Finding {
	items := make([]domain.Finding, 0, len(findings))
	for _, f := range findings {
		item := domain.Finding{ID: f.ID, Text: f.Text, Figure: f.Figure.ToDomain(), Layout: domain.FindingLayout(f.Layout)}
		if f.Query != nil {
			query := f.Query.ToDomain()
			item.Query = &query
		}
		items = append(items, item)
	}
	return items
}

type Selection struct {
	SlideID   int64   `json:"slide_id"`
	ElementID *string `json:"element_id"`
}

type OutlineSlide struct {
	Position int    `json:"position"`
	Title    string `json:"title"`
	Layout   string `json:"layout"`
	Brief    string `json:"brief"`
}

type AppliedPreference struct {
	ID   int64  `json:"id"`
	Text string `json:"text"`
}

type RunOutline struct {
	Title       string              `json:"title"`
	Slides      []OutlineSlide      `json:"slides"`
	Preferences []AppliedPreference `json:"applied_preferences"`
}

func RunOutlineFrom(o domain.Outline) RunOutline {
	wire := RunOutline{Title: o.Title, Slides: []OutlineSlide{}, Preferences: []AppliedPreference{}}
	for _, s := range o.Slides {
		wire.Slides = append(wire.Slides, OutlineSlide{Position: s.Position, Title: s.Title, Layout: string(s.Layout), Brief: s.Brief})
	}
	for _, p := range o.Preferences {
		wire.Preferences = append(wire.Preferences, AppliedPreference{ID: p.ID, Text: p.Text})
	}
	return wire
}

func (o RunOutline) ToDomain() domain.Outline {
	outline := domain.Outline{Title: o.Title}
	for _, s := range o.Slides {
		outline.Slides = append(outline.Slides, domain.OutlineSlide{Position: s.Position, Title: s.Title, Layout: domain.Layout(s.Layout), Brief: s.Brief})
	}
	for _, p := range o.Preferences {
		outline.Preferences = append(outline.Preferences, domain.AppliedPreference{ID: p.ID, Text: p.Text})
	}
	return outline
}

type Confirmation struct {
	Summary  string  `json:"summary"`
	SlideIDs []int64 `json:"slide_ids"`
}

type ImportFont struct {
	Role     string `json:"role"`
	Original string `json:"original"`
	Web      string `json:"web"`
	Office   string `json:"office"`
	Match    string `json:"match"`
}

type ImportReport struct {
	ColorsFrom       string       `json:"colors_from"`
	Fonts            []ImportFont `json:"fonts"`
	LogoFound        bool         `json:"logo_found"`
	ContrastAdjusted bool         `json:"contrast_adjusted"`
	Notes            []string     `json:"notes"`
}

func ReportFrom(r domain.ImportReport) ImportReport {
	report := ImportReport{ColorsFrom: r.ColorsFrom, Fonts: []ImportFont{}, LogoFound: r.LogoFound, ContrastAdjusted: r.ContrastAdjusted, Notes: r.Notes}
	if report.Notes == nil {
		report.Notes = []string{}
	}
	for _, f := range r.Fonts {
		report.Fonts = append(report.Fonts, ImportFont{Role: string(f.Role), Original: f.Original, Web: f.Web, Office: f.Office, Match: string(f.Match)})
	}
	return report
}

func (r ImportReport) ToDomain() domain.ImportReport {
	report := domain.ImportReport{ColorsFrom: r.ColorsFrom, LogoFound: r.LogoFound, ContrastAdjusted: r.ContrastAdjusted, Notes: r.Notes}
	for _, f := range r.Fonts {
		report.Fonts = append(report.Fonts, domain.FontMatch{Role: domain.FontRole(f.Role), Original: f.Original, Web: f.Web, Office: f.Office, Match: domain.FontMatchKind(f.Match)})
	}
	return report
}
