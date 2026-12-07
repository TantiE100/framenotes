package dataset

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"framenotes/api/internal/application/calc"
	"framenotes/api/internal/application/editing"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

type Service struct {
	datasets ports.DatasetRepository
	slides   ports.SlideRepository
	store    ports.FileStore
	sheets   ports.SpreadsheetReader
	analyst  ports.Analyst
	jobs     ports.JobQueue
	calc     *calc.Service
	editing  *editing.Service
}

func New(datasets ports.DatasetRepository, slides ports.SlideRepository, store ports.FileStore, sheets ports.SpreadsheetReader, analyst ports.Analyst, jobs ports.JobQueue, calculator *calc.Service, editor *editing.Service) *Service {
	return &Service{datasets: datasets, slides: slides, store: store, sheets: sheets, analyst: analyst, jobs: jobs, calc: calculator, editing: editor}
}

type ElementRef struct {
	SlideID   int64
	ElementID string
}

type View struct {
	Dataset domain.Dataset
	UsedBy  []ElementRef
}

type Change struct {
	View         View
	Recalculated int
	NeedsReview  []calc.Pending
	Revision     int64
}

func singleSheet(extension string) bool {
	return extension == "csv" || extension == "tsv"
}

func (s *Service) table(ctx context.Context, path, fileName string, sheet *string, overrides map[string]domain.ColumnType) (domain.Table, []domain.SheetInfo, *string, error) {
	extension := domain.Extension(fileName)
	raw, err := s.sheets.Sheets(ctx, path, extension)
	if err != nil || len(raw) == 0 {
		return domain.Table{}, nil, nil, domain.ErrFileUnreadable
	}
	infos := make([]domain.SheetInfo, len(raw))
	for index, item := range raw {
		infos[index] = domain.InspectSheet(item)
		if infos[index].Name == "" {
			infos[index].Name = strings.TrimSuffix(fileName, "."+extension)
		}
	}
	var selected domain.RawSheet
	var name *string
	if singleSheet(extension) {
		selected = raw[0]
	} else {
		selected, err = domain.FindSheet(raw, sheet)
		if err != nil {
			return domain.Table{}, nil, nil, err
		}
		chosen := selected.Name
		name = &chosen
	}
	table, err := domain.ReadTable(selected, overrides)
	return table, infos, name, err
}

func (s *Service) Attach(ctx context.Context, presentation domain.Presentation, upload domain.Upload, sheet *string) (domain.Dataset, error) {
	if upload.Kind != domain.UploadDataset {
		return domain.Dataset{}, domain.ErrUploadKind
	}
	count, err := s.datasets.Count(ctx, presentation.ID)
	if err != nil {
		return domain.Dataset{}, err
	}
	if count >= domain.MaxDatasetsPerPresentation {
		return domain.Dataset{}, domain.ErrDatasetLimit
	}
	table, infos, name, err := s.table(ctx, upload.Path, upload.Name, sheet, nil)
	if err != nil {
		return domain.Dataset{}, err
	}
	path, err := s.store.Adopt(ctx, upload.Path, "datasets", upload.ID, domain.Extension(upload.Name))
	if err != nil {
		return domain.Dataset{}, err
	}
	created, err := s.datasets.Create(ctx, domain.Dataset{
		PresentationID: presentation.ID, Name: domain.DatasetName(upload.Name, name), FileName: upload.Name, MediaType: upload.MediaType, Path: path,
		Sheet: name, Sheets: infos, Columns: table.Columns, FindingsStatus: domain.FindingsPending,
	}, table.Rows)
	if err != nil {
		return domain.Dataset{}, err
	}
	return created, nil
}

func (s *Service) EnqueueFindings(ctx context.Context, id int64) {
	s.jobs.Enqueue(ctx, domain.Job{Kind: domain.JobKindFindings, ID: id})
}

func (s *Service) usage(slides []domain.Slide, datasetID int64) []ElementRef {
	refs := []ElementRef{}
	for _, slide := range slides {
		for _, element := range slide.Content.Elements {
			switch {
			case element.Query != nil && element.Query.DatasetID == datasetID:
				refs = append(refs, ElementRef{SlideID: slide.ID, ElementID: element.ID})
			case element.Type == domain.ElementStat:
				if figure, found := slide.Content.Figures[element.Figure]; found && figure.Formula != nil && formulaUses(*figure.Formula, datasetID) {
					refs = append(refs, ElementRef{SlideID: slide.ID, ElementID: element.ID})
				}
			}
		}
	}
	return refs
}

func formulaUses(formula domain.Formula, datasetID int64) bool {
	for _, operand := range formula.Operands {
		if operand.DatasetID == datasetID {
			return true
		}
	}
	return false
}

func (s *Service) View(ctx context.Context, dataset domain.Dataset) (View, error) {
	slides, err := s.slides.List(ctx, dataset.PresentationID)
	if err != nil {
		return View{}, err
	}
	preview, err := s.datasets.Preview(ctx, dataset.ID, dataset.Columns)
	if err != nil {
		return View{}, err
	}
	dataset.Preview = preview
	return View{Dataset: dataset, UsedBy: s.usage(slides, dataset.ID)}, nil
}

func (s *Service) List(ctx context.Context, presentationID int64) ([]View, error) {
	datasets, err := s.datasets.List(ctx, presentationID)
	if err != nil {
		return nil, err
	}
	views := make([]View, 0, len(datasets))
	for _, dataset := range datasets {
		view, err := s.View(ctx, dataset)
		if err != nil {
			return nil, err
		}
		views = append(views, view)
	}
	return views, nil
}

func (s *Service) Find(ctx context.Context, presentationID, id int64) (domain.Dataset, error) {
	return s.datasets.Find(ctx, presentationID, id)
}

func (s *Service) Patch(ctx context.Context, presentation domain.Presentation, id int64, revision int64, sheet *string, patch []domain.ColumnTypePatch) (Change, error) {
	if err := s.editing.Check(presentation, revision); err != nil {
		return Change{}, err
	}
	dataset, err := s.datasets.Find(ctx, presentation.ID, id)
	if err != nil {
		return Change{}, err
	}
	overrides, err := domain.ApplyColumnTypes(dataset.Columns, patch)
	if err != nil {
		return Change{}, err
	}
	slides, err := s.slides.List(ctx, presentation.ID)
	if err != nil {
		return Change{}, err
	}
	for key, chosen := range overrides {
		current := domain.ColumnsByKey(dataset.Columns)[key]
		if chosen == domain.ColumnText && current.Type != domain.ColumnText && s.columnUsed(slides, id, key) {
			return Change{}, domain.ErrColumnType
		}
	}
	merged := domain.CurrentOverrides(dataset.Columns)
	for key, chosen := range overrides {
		merged[key] = chosen
	}
	target := dataset.Sheet
	if sheet != nil {
		target = sheet
	}
	return s.rewrite(ctx, presentation, dataset, dataset.Path, dataset.FileName, target, merged, "Cambió la lectura de la tabla "+dataset.Name)
}

func (s *Service) columnUsed(slides []domain.Slide, datasetID int64, key string) bool {
	for _, slide := range slides {
		for _, element := range slide.Content.Elements {
			if element.Query != nil && element.Query.DatasetID == datasetID && slices.Contains(element.Query.UsedColumns(), key) {
				return true
			}
		}
		for _, figure := range slide.Content.Figures {
			if figure.Formula == nil {
				continue
			}
			for _, operand := range figure.Formula.Operands {
				if operand.DatasetID == datasetID && slices.Contains(operand.UsedColumns(), key) {
					return true
				}
			}
		}
	}
	return false
}

func (s *Service) Replace(ctx context.Context, presentation domain.Presentation, id int64, revision int64, upload domain.Upload, sheet *string) (Change, error) {
	if err := s.editing.Check(presentation, revision); err != nil {
		return Change{}, err
	}
	if upload.Kind != domain.UploadDataset {
		return Change{}, domain.ErrUploadKind
	}
	dataset, err := s.datasets.Find(ctx, presentation.ID, id)
	if err != nil {
		return Change{}, err
	}
	overrides := domain.CurrentOverrides(dataset.Columns)
	path, err := s.store.Adopt(ctx, upload.Path, "datasets", upload.ID, domain.Extension(upload.Name))
	if err != nil {
		return Change{}, err
	}
	change, err := s.rewrite(ctx, presentation, dataset, path, upload.Name, sheet, overrides, "Reemplazó la tabla "+dataset.Name)
	if err != nil {
		return Change{}, errors.Join(err, s.store.Remove(ctx, path))
	}
	if path != dataset.Path {
		if err := s.store.Remove(ctx, dataset.Path); err != nil {
			return Change{}, err
		}
	}
	return change, nil
}

func (s *Service) rewrite(ctx context.Context, presentation domain.Presentation, dataset domain.Dataset, path, fileName string, sheet *string, overrides map[string]domain.ColumnType, summary string) (Change, error) {
	table, infos, name, err := s.table(ctx, path, fileName, sheet, overrides)
	if err != nil {
		return Change{}, err
	}
	updated := dataset
	updated.FileName, updated.Path, updated.Sheet, updated.Sheets, updated.Columns = fileName, path, name, infos, table.Columns
	updated.Name = domain.DatasetName(fileName, name)
	updated.RowCount = len(table.Rows)
	updated.MediaType = domain.MediaTypeOf(fileName)
	updated.FindingsStatus, updated.Findings = domain.FindingsPending, nil
	if err := s.datasets.Replace(ctx, updated, table.Rows); err != nil {
		return Change{}, err
	}
	updated.Version++
	slides, err := s.slides.List(ctx, presentation.ID)
	if err != nil {
		return Change{}, err
	}
	catalog, err := s.calc.Catalog(ctx, presentation.ID)
	if err != nil {
		return Change{}, err
	}
	recalculated, err := s.calc.Recalculate(ctx, catalog, slides, dataset.ID)
	if err != nil {
		return Change{}, err
	}
	outcome, err := s.editing.Commit(ctx, editing.Commit{Presentation: presentation, Author: domain.AuthorUser, Summary: summary, Changes: domain.Diff(slides, recalculated.Slides)})
	if err != nil {
		return Change{}, err
	}
	if len(outcome.Changes) == 0 {
		number, err := s.editing.Touch(ctx, presentation.ID)
		if err != nil {
			return Change{}, err
		}
		outcome.Number = number
	}
	s.EnqueueFindings(ctx, dataset.ID)
	view, err := s.View(ctx, updated)
	if err != nil {
		return Change{}, err
	}
	return Change{View: view, Recalculated: recalculated.Recalculated, NeedsReview: recalculated.NeedsReview, Revision: outcome.Number}, nil
}

func (s *Service) Remove(ctx context.Context, presentation domain.Presentation, id int64) (int64, error) {
	dataset, err := s.datasets.Find(ctx, presentation.ID, id)
	if err != nil {
		return 0, err
	}
	slides, err := s.slides.List(ctx, presentation.ID)
	if err != nil {
		return 0, err
	}
	var changes []domain.Change
	for _, slide := range slides {
		next := slide.Clone()
		touched := false
		for index := range next.Content.Elements {
			element := &next.Content.Elements[index]
			if element.Query != nil && element.Query.DatasetID == id {
				element.Status, touched = domain.StatusNeedsReview, true
				next.Content.Review = append(next.Content.Review, domain.Review{Code: domain.ReviewDatasetRemoved, Message: fmt.Sprintf("Se eliminó la tabla «%s» que alimentaba este elemento.", dataset.Name), ElementID: element.ID})
			}
		}
		for key, figure := range next.Content.Figures {
			if figure.Formula != nil && formulaUses(*figure.Formula, id) {
				figure.Status, touched = domain.StatusNeedsReview, true
				next.Content.Figures[key] = figure
				next.Content.Review = append(next.Content.Review, domain.Review{Code: domain.ReviewDatasetRemoved, Message: fmt.Sprintf("Se eliminó la tabla «%s» de esta cifra.", dataset.Name), ElementID: figureOwner(next, key)})
			}
		}
		if touched {
			changes = append(changes, domain.Change{Kind: domain.ChangeSlideUpdated, SlideID: slide.ID, Before: &slide, After: &next})
		}
	}
	if err := s.datasets.Delete(ctx, id); err != nil {
		return 0, err
	}
	if err := s.store.Remove(ctx, dataset.Path); err != nil {
		return 0, err
	}
	outcome, err := s.editing.Commit(ctx, editing.Commit{Presentation: presentation, Author: domain.AuthorUser, Summary: "Eliminó la tabla " + dataset.Name, Changes: changes})
	if err != nil {
		return 0, err
	}
	return outcome.Number, nil
}

func figureOwner(slide domain.Slide, key string) string {
	for _, element := range slide.Content.Elements {
		if element.Type == domain.ElementStat && element.Figure == key {
			return element.ID
		}
	}
	return ""
}

func (s *Service) Pending(ctx context.Context) ([]int64, error) {
	return s.datasets.PendingFindings(ctx)
}

func (s *Service) Findings(ctx context.Context, id int64) error {
	dataset, err := s.datasets.FindByID(ctx, id)
	if errors.Is(err, domain.ErrDatasetNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	profiles, err := s.datasets.Profile(ctx, dataset)
	if err != nil {
		return err
	}
	proposed, analystErr := s.analyst.Findings(ctx, dataset, profiles)
	if analystErr != nil {
		if err := s.datasets.SetFindings(ctx, id, nil, domain.FindingsFailed); err != nil {
			return err
		}
		return analystErr
	}
	catalog := calc.Catalog{dataset.ID: dataset}
	var findings []domain.Finding
	for _, item := range proposed {
		if len(findings) == domain.MaxFindings {
			break
		}
		finding, ok := s.verify(ctx, catalog, item, len(findings)+1)
		if ok {
			findings = append(findings, finding)
		}
	}
	return s.datasets.SetFindings(ctx, id, findings, domain.FindingsReady)
}

func (s *Service) verify(ctx context.Context, catalog calc.Catalog, item ports.ProposedFinding, number int) (domain.Finding, bool) {
	if !strings.Contains(item.Text, "{{f1}}") || len([]rune(item.Text)) > domain.MaxFindingTextLength {
		return domain.Finding{}, false
	}
	if item.Format.Validate() != nil {
		return domain.Finding{}, false
	}
	value, err := s.calc.Evaluate(ctx, catalog, item.Formula)
	if err != nil {
		return domain.Finding{}, false
	}
	finding := domain.Finding{ID: fmt.Sprintf("h%d", number), Text: item.Text, Layout: item.Layout}
	stored := value
	finding.Figure = domain.Figure{Text: domain.FormatFigure(value, item.Format), Value: &stored, Explanation: s.calc.Describe(catalog, item.Formula), Formula: &item.Formula, Format: item.Format, Status: domain.StatusOK}
	if item.Layout == domain.FindingChart {
		if item.Query == nil {
			return domain.Finding{}, false
		}
		element := domain.Element{Type: domain.ElementChart, ChartType: domain.ChartBar, Query: item.Query}
		if len(item.Query.GroupBy) > 0 {
			element.Category = item.Query.GroupBy[0].Column
		}
		if s.calc.BuildChart(ctx, catalog, &element) != nil {
			return domain.Finding{}, false
		}
		finding.Query = item.Query
	}
	return finding, true
}

func (s *Service) ToSlide(ctx context.Context, presentation domain.Presentation, datasetID int64, findingID string, revision int64, position *int) (domain.Slide, int64, error) {
	if err := s.editing.Check(presentation, revision); err != nil {
		return domain.Slide{}, 0, err
	}
	dataset, err := s.datasets.Find(ctx, presentation.ID, datasetID)
	if err != nil {
		return domain.Slide{}, 0, err
	}
	var finding *domain.Finding
	for index := range dataset.Findings {
		if dataset.Findings[index].ID == findingID {
			finding = &dataset.Findings[index]
		}
	}
	if finding == nil {
		return domain.Slide{}, 0, domain.ErrFindingNotFound
	}
	slides, err := s.slides.List(ctx, presentation.ID)
	if err != nil {
		return domain.Slide{}, 0, err
	}
	slide := domain.NewSlide(domain.LayoutStat, domain.Content{Figures: map[string]domain.Figure{"f1": finding.Figure}})
	title := domain.Element{ID: "e1", Type: domain.ElementTitle, Slot: domain.SlotTitle, Text: "Hallazgo de " + dataset.Name}
	title.Text = truncate(title.Text, domain.TitleMaxLength)
	label := truncate(slide.Content.ResolveMarks(finding.Text), domain.StatLabelMaxLength)
	if finding.Layout == domain.FindingChart && finding.Query != nil {
		slide.Layout = domain.LayoutChart
		chart := domain.Element{ID: "e2", Type: domain.ElementChart, Slot: domain.SlotChart, ChartType: domain.ChartBar, Query: finding.Query, Category: finding.Query.GroupBy[0].Column}
		catalog := calc.Catalog{dataset.ID: dataset}
		if err := s.calc.BuildChart(ctx, catalog, &chart); err != nil {
			return domain.Slide{}, 0, err
		}
		caption := domain.Element{ID: "e3", Type: domain.ElementText, Slot: domain.SlotCaption, Text: truncate(finding.Text, domain.CaptionMaxLength)}
		slide.Content.Elements = []domain.Element{title, chart, caption}
	} else {
		stat := domain.Element{ID: "e2", Type: domain.ElementStat, Slot: domain.SlotStat, Figure: "f1", Label: label}
		slide.Content.Elements = []domain.Element{title, stat}
	}
	inserted, err := domain.InsertSlide(slides, valueOr(position, len(slides)+1), slide)
	if err != nil {
		return domain.Slide{}, 0, err
	}
	changes := domain.Diff(slides, inserted)
	outcome, err := s.editing.Commit(ctx, editing.Commit{Presentation: presentation, Author: domain.AuthorUser, Summary: "Creó una diapositiva con un hallazgo de " + dataset.Name, Changes: changes})
	if err != nil {
		return domain.Slide{}, 0, err
	}
	for _, change := range outcome.Changes {
		if change.Kind == domain.ChangeSlideCreated {
			return *change.After, outcome.Number, nil
		}
	}
	return domain.Slide{}, 0, errors.New("finding slide was not created")
}

func valueOr(value *int, fallback int) int {
	if value == nil {
		return fallback
	}
	return *value
}

func truncate(text string, limit int) string {
	runes := []rune(strings.Join(strings.Fields(text), " "))
	if len(runes) <= limit {
		return string(runes)
	}
	return strings.TrimSpace(string(runes[:limit-1])) + "…"
}
