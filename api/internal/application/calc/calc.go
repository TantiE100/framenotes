package calc

import (
	"context"
	"errors"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

type Service struct {
	datasets ports.DatasetRepository
	querier  ports.DataQuerier
}

func New(datasets ports.DatasetRepository, querier ports.DataQuerier) *Service {
	return &Service{datasets: datasets, querier: querier}
}

type Catalog map[int64]domain.Dataset

func (s *Service) Catalog(ctx context.Context, presentationID int64) (Catalog, error) {
	datasets, err := s.datasets.List(ctx, presentationID)
	if err != nil {
		return nil, err
	}
	catalog := Catalog{}
	for _, dataset := range datasets {
		catalog[dataset.ID] = dataset
	}
	return catalog, nil
}

func (c Catalog) ColumnsOf(id int64) ([]domain.Column, bool) {
	dataset, found := c[id]
	return dataset.Columns, found
}

func (c Catalog) Describe(query domain.DataQuery) string {
	dataset, found := c[query.DatasetID]
	if !found {
		return "tabla eliminada"
	}
	return domain.SourceLabel(query, dataset.Columns, dataset.DisplayName())
}

func (s *Service) Run(ctx context.Context, catalog Catalog, query domain.DataQuery) (domain.QueryResult, error) {
	dataset, found := catalog[query.DatasetID]
	if !found {
		return domain.QueryResult{}, domain.ErrDatasetNotFound
	}
	if err := query.Validate(dataset.Columns); err != nil {
		return domain.QueryResult{}, err
	}
	return s.querier.Run(ctx, query, dataset.Columns)
}

func (s *Service) Scalar(ctx context.Context, catalog Catalog, query domain.DataQuery) (*float64, error) {
	result, err := s.Run(ctx, catalog, query)
	if err != nil {
		return nil, err
	}
	if len(result.Rows) == 0 || len(result.Rows[0]) == 0 {
		return nil, nil
	}
	value, ok := result.Rows[0][0].(float64)
	if !ok {
		return nil, nil
	}
	return &value, nil
}

func (s *Service) Evaluate(ctx context.Context, catalog Catalog, formula domain.Formula) (float64, error) {
	if err := formula.Validate(catalog.ColumnsOf); err != nil {
		return 0, err
	}
	values := make([]float64, len(formula.Operands))
	for index, operand := range formula.Operands {
		value, err := s.Scalar(ctx, catalog, operand)
		if err != nil {
			return 0, err
		}
		if value == nil {
			return 0, domain.ErrFormulaEmpty
		}
		values[index] = *value
	}
	return formula.Compute(values)
}

func (s *Service) BuildChart(ctx context.Context, catalog Catalog, element *domain.Element) error {
	if element.Query == nil {
		return domain.ErrChartQuery
	}
	result, err := s.Run(ctx, catalog, *element.Query)
	if err != nil {
		return err
	}
	dataset := catalog[element.Query.DatasetID]
	data, err := domain.BuildChartData(*element, result, dataset.Columns, dataset.DisplayName())
	if err != nil {
		return err
	}
	element.Data, element.Status = data, domain.StatusOK
	return nil
}

func (s *Service) BuildTable(ctx context.Context, catalog Catalog, element *domain.Element) error {
	if element.Query == nil {
		return domain.ErrTableQuery
	}
	result, err := s.Run(ctx, catalog, *element.Query)
	if err != nil {
		return err
	}
	header, rows, err := domain.BuildTable(*element.Query, result, catalog[element.Query.DatasetID].Columns)
	if err != nil {
		return err
	}
	element.Header, element.Rows, element.Status = header, rows, domain.StatusOK
	return nil
}

type Pending struct {
	SlideID        int64
	ElementID      string
	MissingColumns []string
}

type Recalculation struct {
	Slides       []domain.Slide
	Recalculated int
	NeedsReview  []Pending
}

func (s *Service) Recalculate(ctx context.Context, catalog Catalog, slides []domain.Slide, datasetID int64) (Recalculation, error) {
	result := Recalculation{Slides: make([]domain.Slide, len(slides))}
	for index, original := range slides {
		slide := original.Clone()
		for position := range slide.Content.Elements {
			element := &slide.Content.Elements[position]
			if element.Query == nil || element.Query.DatasetID != datasetID {
				continue
			}
			dataset := catalog[datasetID]
			if missing := element.Query.MissingColumns(dataset.Columns); len(missing) > 0 {
				element.Status = domain.StatusNeedsReview
				result.NeedsReview = append(result.NeedsReview, Pending{SlideID: slide.ID, ElementID: element.ID, MissingColumns: missing})
				continue
			}
			var err error
			if element.Type == domain.ElementChart {
				err = s.BuildChart(ctx, catalog, element)
			} else {
				err = s.BuildTable(ctx, catalog, element)
			}
			if err != nil {
				if isDomainInvalid(err) {
					element.Status = domain.StatusNeedsReview
					result.NeedsReview = append(result.NeedsReview, Pending{SlideID: slide.ID, ElementID: element.ID})
					continue
				}
				return Recalculation{}, err
			}
			result.Recalculated++
		}
		for key, figure := range slide.Content.Figures {
			if figure.Formula == nil || !usesDataset(*figure.Formula, datasetID) {
				continue
			}
			missing := false
			for _, operand := range figure.Formula.Operands {
				if operand.DatasetID == datasetID && len(operand.MissingColumns(catalog[datasetID].Columns)) > 0 {
					missing = true
				}
			}
			if missing {
				figure.Status = domain.StatusNeedsReview
				slide.Content.Figures[key] = figure
				result.NeedsReview = append(result.NeedsReview, Pending{SlideID: slide.ID, ElementID: figureOwner(slide, key), MissingColumns: nil})
				continue
			}
			value, err := s.Evaluate(ctx, catalog, *figure.Formula)
			if err != nil {
				if isDomainInvalid(err) || errors.Is(err, domain.ErrFormulaZero) || errors.Is(err, domain.ErrFormulaEmpty) {
					figure.Status = domain.StatusNeedsReview
					slide.Content.Figures[key] = figure
					continue
				}
				return Recalculation{}, err
			}
			figure.Value, figure.Status = &value, domain.StatusOK
			figure.Text = domain.FormatFigure(value, figure.Format)
			slide.Content.Figures[key] = figure
			result.Recalculated++
		}
		result.Slides[index] = slide.Refresh()
	}
	return result, nil
}

func figureOwner(slide domain.Slide, key string) string {
	for _, element := range slide.Content.Elements {
		if element.Type == domain.ElementStat && element.Figure == key {
			return element.ID
		}
	}
	if len(slide.Content.Elements) > 0 {
		return slide.Content.Elements[0].ID
	}
	return ""
}

func usesDataset(formula domain.Formula, datasetID int64) bool {
	for _, operand := range formula.Operands {
		if operand.DatasetID == datasetID {
			return true
		}
	}
	return false
}

func isDomainInvalid(err error) bool {
	var failure *domain.Error
	return errors.As(err, &failure)
}

func (s *Service) Describe(catalog Catalog, formula domain.Formula) string {
	return domain.ExplainFormula(formula, catalog.Describe)
}

func Position(slides []domain.Slide, id int64) int {
	for _, slide := range slides {
		if slide.ID == id {
			return slide.Position
		}
	}
	return 0
}
