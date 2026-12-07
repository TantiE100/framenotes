package rest

import (
	"slices"
	"time"

	"framenotes/api/internal/application/dataset"
	"framenotes/api/internal/application/presentation"
	"framenotes/api/internal/application/source"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/infrastructure/wire"
)

func stamp(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

func stampOf(t *time.Time) *string {
	if t == nil {
		return nil
	}
	value := stamp(*t)
	return &value
}

func ids(items []int64) []int64 {
	if items == nil {
		return []int64{}
	}
	return items
}

type accountDTO struct {
	ID                 int64  `json:"id"`
	Name               string `json:"name"`
	Email              string `json:"email"`
	FavoriteTemplateID *int64 `json:"favorite_template_id"`
}

func accountOf(a domain.Account) accountDTO {
	return accountDTO{ID: a.ID, Name: a.Name, Email: a.Email, FavoriteTemplateID: a.FavoriteTemplateID}
}

type templateRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func templateRefOf(id *int64, name *string) *templateRef {
	if id == nil || name == nil {
		return nil
	}
	return &templateRef{ID: *id, Name: *name}
}

type canDTO struct {
	Edit     bool `json:"edit"`
	Undo     bool `json:"undo"`
	Redo     bool `json:"redo"`
	StartRun bool `json:"start_run"`
	Export   bool `json:"export"`
}

func canOf(c domain.Can) canDTO {
	return canDTO{Edit: c.Edit, Undo: c.Undo, Redo: c.Redo, StartRun: c.StartRun, Export: c.Export}
}

type shareDTO struct {
	Enabled bool    `json:"enabled"`
	Token   *string `json:"token"`
}

type presentationDTO struct {
	ID        int64        `json:"id"`
	Title     string       `json:"title"`
	Template  *templateRef `json:"template"`
	Theme     wire.Theme   `json:"theme"`
	Revision  int64        `json:"revision"`
	Slides    []wire.Slide `json:"slides"`
	Can       canDTO       `json:"can"`
	UndoLabel *string      `json:"undo_label"`
	RedoLabel *string      `json:"redo_label"`
	ActiveRun *runDTO      `json:"active_run"`
	Share     shareDTO     `json:"share"`
	CreatedAt string       `json:"created_at"`
	UpdatedAt string       `json:"updated_at"`
}

func slidesOf(slides []domain.Slide) []wire.Slide {
	items := make([]wire.Slide, len(slides))
	for index, slide := range slides {
		items[index] = wire.SlideFrom(slide)
	}
	return items
}

func presentationOf(v presentation.View) presentationDTO {
	p := v.Presentation
	dto := presentationDTO{
		ID: p.ID, Title: p.Title, Template: templateRefOf(p.TemplateID, p.TemplateName), Theme: wire.ThemeFrom(p.Theme), Revision: p.Revision,
		Slides: slidesOf(v.Slides), Can: canOf(v.Can), UndoLabel: v.UndoLabel, RedoLabel: v.RedoLabel,
		Share: shareDTO{Enabled: p.ShareToken != nil, Token: p.ShareToken}, CreatedAt: stamp(p.CreatedAt), UpdatedAt: stamp(p.UpdatedAt),
	}
	if v.ActiveRun != nil {
		run := runOf(*v.ActiveRun)
		dto.ActiveRun = &run
	}
	return dto
}

type summaryDTO struct {
	ID         int64        `json:"id"`
	Title      string       `json:"title"`
	Template   *templateRef `json:"template"`
	Theme      wire.Theme   `json:"theme"`
	Cover      wire.Slide   `json:"cover"`
	SlideCount int          `json:"slide_count"`
	Generating bool         `json:"generating"`
	CreatedAt  string       `json:"created_at"`
	UpdatedAt  string       `json:"updated_at"`
}

func summaryOf(s presentation.Summary) summaryDTO {
	p := s.Presentation
	return summaryDTO{ID: p.ID, Title: p.Title, Template: templateRefOf(p.TemplateID, p.TemplateName), Theme: wire.ThemeFrom(p.Theme), Cover: wire.SlideFrom(s.Cover), SlideCount: s.SlideCount, Generating: s.Generating, CreatedAt: stamp(p.CreatedAt), UpdatedAt: stamp(p.UpdatedAt)}
}

type stepDTO struct {
	ID       int64   `json:"id"`
	Position int     `json:"position"`
	Tool     string  `json:"tool"`
	Summary  string  `json:"summary"`
	Status   string  `json:"status"`
	SlideIDs []int64 `json:"slide_ids"`
	Error    *string `json:"error"`
}

func stepOf(s domain.Step) stepDTO {
	return stepDTO{ID: s.ID, Position: s.Position, Tool: string(s.Tool), Summary: s.Summary, Status: string(s.Status), SlideIDs: ids(s.SlideIDs), Error: s.Error}
}

type offerDTO struct {
	ID       int64  `json:"id"`
	Category string `json:"category"`
	Text     string `json:"text"`
	Status   string `json:"status"`
}

func offerOf(o domain.Offer) offerDTO {
	return offerDTO{ID: o.ID, Category: string(o.Category), Text: o.Text, Status: string(o.Status)}
}

type runDTO struct {
	ID                 int64                    `json:"id"`
	Kind               string                   `json:"kind"`
	Status             string                   `json:"status"`
	Text               string                   `json:"text"`
	Steps              []stepDTO                `json:"steps"`
	Outline            *outlineDTO              `json:"outline"`
	SlideIDs           []int64                  `json:"slide_ids"`
	AppliedPreferences []wire.AppliedPreference `json:"applied_preferences"`
	Offer              *offerDTO                `json:"offer"`
	Confirmation       *wire.Confirmation       `json:"confirmation"`
	Suggestions        []string                 `json:"suggestions"`
	Failure            *wire.Failure            `json:"failure"`
	RevisionID         *int64                   `json:"revision_id"`
	CanUndo            bool                     `json:"can_undo"`
	CreatedAt          string                   `json:"created_at"`
	FinishedAt         *string                  `json:"finished_at"`
}

func runOf(r domain.Run) runDTO {
	dto := runDTO{
		ID: r.ID, Kind: string(r.Kind), Status: string(r.Status), Text: r.Text, Steps: []stepDTO{}, SlideIDs: ids(r.SlideIDs),
		AppliedPreferences: []wire.AppliedPreference{}, Suggestions: r.Suggestions, RevisionID: r.RevisionID, CanUndo: r.CanUndo,
		CreatedAt: stamp(r.StartedAt), FinishedAt: stampOf(r.FinishedAt),
	}
	if dto.Suggestions == nil {
		dto.Suggestions = []string{}
	}
	for _, step := range r.Steps {
		dto.Steps = append(dto.Steps, stepOf(step))
	}
	if r.Outline != nil {
		outline := outlineOf(*r.Outline)
		dto.Outline = &outline
		dto.AppliedPreferences = outline.AppliedPreferences
	}
	if r.Offer != nil {
		offer := offerOf(*r.Offer)
		dto.Offer = &offer
	}
	if r.Confirmation != nil {
		dto.Confirmation = &wire.Confirmation{Summary: r.Confirmation.Summary, SlideIDs: ids(r.Confirmation.SlideIDs)}
	}
	if r.Failure != nil {
		dto.Failure = &wire.Failure{Error: r.Failure.Message, Code: r.Failure.Code}
	}
	return dto
}

type messageDTO struct {
	ID        int64           `json:"id"`
	Role      string          `json:"role"`
	Text      string          `json:"text"`
	Selection *wire.Selection `json:"selection"`
	Run       *runDTO         `json:"run"`
	CreatedAt string          `json:"created_at"`
}

func messageOf(m domain.Message) messageDTO {
	dto := messageDTO{ID: m.ID, Role: m.Role, Text: m.Text, CreatedAt: stamp(m.CreatedAt)}
	if m.Selection != nil {
		dto.Selection = &wire.Selection{SlideID: m.Selection.SlideID, ElementID: m.Selection.ElementID}
	}
	if m.Run != nil {
		run := runOf(*m.Run)
		dto.Run = &run
	}
	return dto
}

type revisionDTO struct {
	ID         int64   `json:"id"`
	Number     int64   `json:"number"`
	Author     string  `json:"author"`
	Summary    string  `json:"summary"`
	RunID      *int64  `json:"run_id"`
	SlideIDs   []int64 `json:"slide_ids"`
	CreatedAt  string  `json:"created_at"`
	UndoneAt   *string `json:"undone_at"`
	CanRestore bool    `json:"can_restore"`
	CanRevert  bool    `json:"can_revert"`
}

func revisionOf(r domain.Revision) revisionDTO {
	return revisionDTO{ID: r.ID, Number: r.Number, Author: string(r.Author), Summary: r.Summary, RunID: r.RunID, SlideIDs: touchedSlides(r.Changes), CreatedAt: stamp(r.CreatedAt), UndoneAt: stampOf(r.UndoneAt), CanRestore: r.CanRestore, CanRevert: r.CanRevert}
}

type sheetPreview struct {
	Name    string `json:"name"`
	Rows    int    `json:"rows"`
	Columns int    `json:"columns"`
}

func sheetsOf(items []domain.SheetInfo) []sheetPreview {
	result := make([]sheetPreview, len(items))
	for index, item := range items {
		result[index] = sheetPreview{Name: item.Name, Rows: item.Rows, Columns: item.Columns}
	}
	return result
}

type uploadDTO struct {
	ID             int64          `json:"id"`
	Kind           string         `json:"kind"`
	Name           string         `json:"name"`
	MediaType      string         `json:"media_type"`
	ByteSize       int64          `json:"byte_size"`
	Pages          *int           `json:"pages"`
	Sheets         []sheetPreview `json:"sheets"`
	SuggestedSheet *string        `json:"suggested_sheet"`
	Width          *int           `json:"width"`
	Height         *int           `json:"height"`
	ExpiresAt      string         `json:"expires_at"`
}

func uploadOf(u domain.Upload) uploadDTO {
	dto := uploadDTO{ID: u.ID, Kind: string(u.Kind), Name: u.Name, MediaType: u.MediaType, ByteSize: u.ByteSize, Pages: u.Pages, SuggestedSheet: u.Suggested, Width: u.Width, Height: u.Height, ExpiresAt: stamp(u.ExpiresAt)}
	if u.Kind == domain.UploadDataset {
		dto.Sheets = sheetsOf(u.Sheets)
	}
	return dto
}

type sourceDTO struct {
	ID        int64          `json:"id"`
	Name      string         `json:"name"`
	Kind      string         `json:"kind"`
	ByteSize  int64          `json:"byte_size"`
	Pages     *int           `json:"pages"`
	Summary   *string        `json:"summary"`
	Outline   []wire.Outline `json:"outline"`
	Status    string         `json:"status"`
	Failure   *wire.Failure  `json:"failure"`
	SlideIDs  []int64        `json:"slide_ids"`
	CreatedAt string         `json:"created_at"`
}

func sourceOf(v source.View) sourceDTO {
	s := v.Source
	dto := sourceDTO{ID: s.ID, Name: s.Name, Kind: string(s.Kind), ByteSize: s.ByteSize, Pages: s.PageCount, Summary: s.Summary, Outline: wire.OutlineFrom(s.Outline), Status: string(s.Status), SlideIDs: ids(v.SlideIDs), CreatedAt: stamp(s.CreatedAt)}
	if s.Failure != nil {
		dto.Failure = &wire.Failure{Error: *s.Failure, Code: "source_empty"}
	}
	return dto
}

type elementRefDTO struct {
	SlideID   int64  `json:"slide_id"`
	ElementID string `json:"element_id"`
}

type datasetDTO struct {
	ID             int64           `json:"id"`
	Name           string          `json:"name"`
	FileName       string          `json:"file_name"`
	Sheet          *string         `json:"sheet"`
	Sheets         []sheetPreview  `json:"sheets"`
	Columns        []wire.Column   `json:"columns"`
	RowCount       int             `json:"row_count"`
	Preview        [][]any         `json:"preview"`
	Version        int             `json:"version"`
	FindingsStatus string          `json:"findings_status"`
	Findings       []wire.Finding  `json:"findings"`
	UsedBy         []elementRefDTO `json:"used_by"`
	CreatedAt      string          `json:"created_at"`
	UpdatedAt      string          `json:"updated_at"`
}

func datasetOf(v dataset.View) datasetDTO {
	d := v.Dataset
	dto := datasetDTO{ID: d.ID, Name: d.Name, FileName: d.FileName, Sheet: d.Sheet, Sheets: sheetsOf(d.Sheets), Columns: wire.ColumnsFrom(d.Columns), RowCount: d.RowCount, Preview: d.Preview, Version: d.Version, FindingsStatus: string(d.FindingsStatus), Findings: wire.FindingsFrom(d.Findings), UsedBy: []elementRefDTO{}, CreatedAt: stamp(d.CreatedAt), UpdatedAt: stamp(d.UpdatedAt)}
	if dto.Preview == nil {
		dto.Preview = [][]any{}
	}
	for _, ref := range v.UsedBy {
		dto.UsedBy = append(dto.UsedBy, elementRefDTO{SlideID: ref.SlideID, ElementID: ref.ElementID})
	}
	return dto
}

type assetDTO struct {
	ID        int64  `json:"id"`
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	MediaType string `json:"media_type"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	ByteSize  int64  `json:"byte_size"`
	CreatedAt string `json:"created_at"`
}

func assetOf(a domain.Asset) assetDTO {
	return assetDTO{ID: a.ID, Kind: string(a.Kind), Name: a.Name, MediaType: a.MediaType, Width: a.Width, Height: a.Height, ByteSize: a.ByteSize, CreatedAt: stamp(a.CreatedAt)}
}

type exportDTO struct {
	ID         int64         `json:"id"`
	Format     string        `json:"format"`
	Status     string        `json:"status"`
	Revision   int64         `json:"revision"`
	FileName   string        `json:"file_name"`
	ByteSize   *int64        `json:"byte_size"`
	Failure    *wire.Failure `json:"failure"`
	CreatedAt  string        `json:"created_at"`
	FinishedAt *string       `json:"finished_at"`
	ExpiresAt  *string       `json:"expires_at"`
}

func exportOf(e domain.Export) exportDTO {
	dto := exportDTO{ID: e.ID, Format: string(e.Format), Status: string(e.Status), Revision: e.Revision, FileName: e.FileName, ByteSize: e.ByteSize, CreatedAt: stamp(e.CreatedAt), FinishedAt: stampOf(e.FinishedAt), ExpiresAt: stampOf(e.ExpiresAt)}
	if e.Failure != nil {
		dto.Failure = &wire.Failure{Error: *e.Failure, Code: "render_failed"}
	}
	return dto
}

type templateDTO struct {
	ID           int64              `json:"id"`
	Name         string             `json:"name"`
	Origin       string             `json:"origin"`
	BuiltinKey   *string            `json:"builtin_key"`
	Own          bool               `json:"own"`
	Theme        wire.Theme         `json:"theme"`
	ImportReport *wire.ImportReport `json:"import_report"`
	CreatedAt    string             `json:"created_at"`
	UpdatedAt    string             `json:"updated_at"`
}

func templateOf(t domain.Template) templateDTO {
	dto := templateDTO{ID: t.ID, Name: t.Name, Origin: string(t.Origin), Own: t.AccountID != nil, Theme: wire.ThemeFrom(t.Theme), CreatedAt: stamp(t.CreatedAt), UpdatedAt: stamp(t.UpdatedAt)}
	if t.BuiltinKey != nil {
		key := string(*t.BuiltinKey)
		dto.BuiltinKey = &key
	}
	if t.ImportReport != nil {
		report := wire.ReportFrom(*t.ImportReport)
		dto.ImportReport = &report
	}
	return dto
}

type presentationRefDTO struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

type preferenceDTO struct {
	ID           int64               `json:"id"`
	Category     string              `json:"category"`
	Text         string              `json:"text"`
	Origin       string              `json:"origin"`
	Presentation *presentationRefDTO `json:"presentation"`
	CreatedAt    string              `json:"created_at"`
	UpdatedAt    string              `json:"updated_at"`
}

func preferenceOf(p domain.Preference) preferenceDTO {
	dto := preferenceDTO{ID: p.ID, Category: string(p.Category), Text: p.Text, Origin: string(p.Origin), CreatedAt: stamp(p.CreatedAt), UpdatedAt: stamp(p.UpdatedAt)}
	if p.Presentation != nil {
		dto.Presentation = &presentationRefDTO{ID: p.Presentation.ID, Title: p.Presentation.Title}
	}
	return dto
}

type wireQuery = wire.Query

func wireSlide(s domain.Slide) wire.Slide {
	return wire.SlideFrom(s)
}

type slideChangeDTO struct {
	Slide     wire.Slide `json:"slide"`
	Revision  int64      `json:"revision"`
	Can       canDTO     `json:"can"`
	UndoLabel *string    `json:"undo_label"`
	RedoLabel *string    `json:"redo_label"`
}

func touchedSlides(changes []domain.Change) []int64 {
	touched := domain.ContentTouched(changes)
	result := make([]int64, 0, len(touched))
	for id := range touched {
		result = append(result, id)
	}
	slices.Sort(result)
	return result
}

type outlineSlideDTO struct {
	Position int    `json:"position"`
	Title    string `json:"title"`
	Layout   string `json:"layout"`
}

type outlineDTO struct {
	Title              string                   `json:"title"`
	Slides             []outlineSlideDTO        `json:"slides"`
	AppliedPreferences []wire.AppliedPreference `json:"applied_preferences"`
}

func outlineOf(o domain.Outline) outlineDTO {
	full := wire.RunOutlineFrom(o)
	dto := outlineDTO{Title: full.Title, Slides: []outlineSlideDTO{}, AppliedPreferences: full.Preferences}
	for _, slide := range full.Slides {
		dto.Slides = append(dto.Slides, outlineSlideDTO{Position: slide.Position, Title: slide.Title, Layout: slide.Layout})
	}
	return dto
}
