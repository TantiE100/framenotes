package domain

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

type FilterOp string

const (
	OpEq       FilterOp = "eq"
	OpNe       FilterOp = "ne"
	OpIn       FilterOp = "in"
	OpGt       FilterOp = "gt"
	OpGte      FilterOp = "gte"
	OpLt       FilterOp = "lt"
	OpLte      FilterOp = "lte"
	OpBetween  FilterOp = "between"
	OpContains FilterOp = "contains"
)

var filterOps = []FilterOp{OpEq, OpNe, OpIn, OpGt, OpGte, OpLt, OpLte, OpBetween, OpContains}

type Bucket string

const (
	BucketNone    Bucket = ""
	BucketYear    Bucket = "year"
	BucketQuarter Bucket = "quarter"
	BucketMonth   Bucket = "month"
	BucketDay     Bucket = "day"
)

var bucketNames = map[Bucket]string{BucketYear: "año", BucketQuarter: "trimestre", BucketMonth: "mes", BucketDay: "día"}

type Aggregate string

const (
	AggSum           Aggregate = "sum"
	AggAvg           Aggregate = "avg"
	AggMin           Aggregate = "min"
	AggMax           Aggregate = "max"
	AggCount         Aggregate = "count"
	AggCountDistinct Aggregate = "count_distinct"
)

var aggregateLabels = map[Aggregate]string{
	AggSum: "Suma de", AggAvg: "Promedio de", AggMin: "Mínimo de", AggMax: "Máximo de", AggCount: "Conteo de filas", AggCountDistinct: "Valores distintos de",
}

type Filter struct {
	Column string
	Op     FilterOp
	Values []string
}

type GroupBy struct {
	Column string
	Bucket Bucket
}

type Measure struct {
	Column    string
	Aggregate Aggregate
}

type Order struct {
	Output    int
	Direction string
}

type DataQuery struct {
	DatasetID int64
	Filters   []Filter
	GroupBy   []GroupBy
	Measures  []Measure
	OrderBy   []Order
	Limit     *int
}

type QueryResult struct {
	Rows [][]any
}

func (q DataQuery) Outputs() int {
	return len(q.GroupBy) + len(q.Measures)
}

func (q DataQuery) Validate(columns []Column) error {
	byKey := ColumnsByKey(columns)
	if len(q.Measures) < 1 || len(q.Measures) > MaxMeasures {
		return invalid(fmt.Sprintf("La consulta necesita de 1 a %d medidas.", MaxMeasures))
	}
	if len(q.GroupBy) > MaxGroupBy || len(q.Filters) > MaxFilters || len(q.OrderBy) > MaxOrderBy {
		return invalid("La consulta pasa los límites de filtros, agrupaciones u órdenes.")
	}
	if q.Limit != nil && (*q.Limit < 1 || *q.Limit > MaxQueryLimit) {
		return invalid(fmt.Sprintf("El límite debe estar entre 1 y %d.", MaxQueryLimit))
	}
	for _, filter := range q.Filters {
		if err := filter.validate(byKey, columns); err != nil {
			return err
		}
	}
	for _, group := range q.GroupBy {
		column, found := byKey[group.Column]
		if !found {
			return unknownColumn(group.Column, columns)
		}
		if group.Bucket != BucketNone && column.Type != ColumnDate {
			return invalid("Solo una columna de fechas se agrupa por año, trimestre, mes o día; «" + column.Label + "» no lo es.")
		}
		if group.Bucket != BucketNone && bucketNames[group.Bucket] == "" {
			return invalid("La agrupación «" + string(group.Bucket) + "» no existe; usa year, quarter, month o day.")
		}
	}
	for _, measure := range q.Measures {
		if err := measure.validate(byKey, columns); err != nil {
			return err
		}
	}
	for _, order := range q.OrderBy {
		if order.Output < 0 || order.Output >= q.Outputs() {
			return invalid(fmt.Sprintf("El orden usa la columna de salida %d, pero la consulta tiene %d.", order.Output, q.Outputs()))
		}
		if order.Direction != "asc" && order.Direction != "desc" {
			return invalid("La dirección del orden es asc o desc.")
		}
	}
	return nil
}

func (f Filter) validate(byKey map[string]Column, columns []Column) error {
	column, found := byKey[f.Column]
	if !found {
		return unknownColumn(f.Column, columns)
	}
	if !slices.Contains(filterOps, f.Op) {
		return invalid("El filtro «" + string(f.Op) + "» no existe.")
	}
	if len(f.Values) < 1 || len(f.Values) > MaxFilterValues {
		return invalid("Cada filtro necesita de 1 a 50 valores.")
	}
	if f.Op == OpBetween && len(f.Values) != 2 {
		return invalid("El filtro between necesita dos valores.")
	}
	if f.Op != OpIn && f.Op != OpBetween && len(f.Values) != 1 {
		return invalid("El filtro " + string(f.Op) + " necesita un solo valor.")
	}
	if f.Op == OpContains && column.Type != ColumnText {
		return invalid("El filtro contains solo sirve con columnas de texto.")
	}
	for _, value := range f.Values {
		switch column.Type {
		case ColumnNumber:
			if _, ok := parseSimpleNumber(value); !ok {
				return invalid("«" + value + "» no es un número para la columna «" + column.Label + "».")
			}
		case ColumnDate:
			if _, err := time.Parse(dateLayout, value); err != nil {
				return invalid("«" + value + "» no es una fecha AAAA-MM-DD para la columna «" + column.Label + "».")
			}
		}
	}
	return nil
}

func (m Measure) validate(byKey map[string]Column, columns []Column) error {
	if aggregateLabels[m.Aggregate] == "" {
		return invalid("La medida «" + string(m.Aggregate) + "» no existe.")
	}
	if m.Aggregate == AggCount {
		return nil
	}
	column, found := byKey[m.Column]
	if !found {
		return unknownColumn(m.Column, columns)
	}
	if m.Aggregate != AggCountDistinct && column.Type != ColumnNumber {
		return invalid("«" + column.Label + "» no es numérica; " + string(m.Aggregate) + " solo sirve con columnas numéricas.")
	}
	return nil
}

var ErrQueryColumn = invalid("La consulta usa una columna que no existe.")

func unknownColumn(key string, columns []Column) error {
	message := "La columna «" + key + "» no existe en la tabla."
	if len(columns) > 0 {
		keys := make([]string, len(columns))
		for index, column := range columns {
			keys[index] = column.Key
		}
		message += " Las columnas son: " + strings.Join(keys, ", ") + "."
	}
	return invalid(message)
}

func (q DataQuery) MissingColumns(columns []Column) []string {
	byKey := ColumnsByKey(columns)
	var missing []string
	add := func(key string) {
		if key == "" {
			return
		}
		if _, found := byKey[key]; !found && !slices.Contains(missing, key) {
			missing = append(missing, key)
		}
	}
	for _, filter := range q.Filters {
		add(filter.Column)
	}
	for _, group := range q.GroupBy {
		add(group.Column)
	}
	for _, measure := range q.Measures {
		add(measure.Column)
	}
	return missing
}

func (q DataQuery) Scalar(groupValues []string, measureIndex int, columns []Column) (DataQuery, error) {
	scalar := DataQuery{DatasetID: q.DatasetID, Filters: slices.Clone(q.Filters), Measures: []Measure{q.Measures[measureIndex]}}
	byKey := ColumnsByKey(columns)
	for index, group := range q.GroupBy {
		if index >= len(groupValues) {
			break
		}
		filter, err := groupFilter(group, byKey[group.Column], groupValues[index])
		if err != nil {
			return DataQuery{}, err
		}
		scalar.Filters = append(scalar.Filters, filter)
	}
	return scalar, nil
}

func groupFilter(group GroupBy, column Column, value string) (Filter, error) {
	if column.Type != ColumnDate {
		return Filter{Column: group.Column, Op: OpEq, Values: []string{value}}, nil
	}
	from, to, err := BucketRange(group.Bucket, value)
	if err != nil {
		return Filter{}, err
	}
	if from == to {
		return Filter{Column: group.Column, Op: OpEq, Values: []string{from}}, nil
	}
	return Filter{Column: group.Column, Op: OpBetween, Values: []string{from, to}}, nil
}

func BucketRange(bucket Bucket, value string) (string, string, error) {
	switch bucket {
	case BucketYear:
		if parsed, err := time.Parse("2006", value); err == nil {
			return parsed.Format(dateLayout), parsed.AddDate(1, 0, -1).Format(dateLayout), nil
		}
	case BucketQuarter:
		var year, quarter int
		if _, err := fmt.Sscanf(value, "%d-T%d", &year, &quarter); err == nil && quarter >= 1 && quarter <= 4 {
			start := time.Date(year, time.Month(quarter*3-2), 1, 0, 0, 0, 0, time.UTC)
			return start.Format(dateLayout), start.AddDate(0, 3, -1).Format(dateLayout), nil
		}
	case BucketMonth:
		if parsed, err := time.Parse("2006-01", value); err == nil {
			return parsed.Format(dateLayout), parsed.AddDate(0, 1, -1).Format(dateLayout), nil
		}
	default:
		if _, err := time.Parse(dateLayout, value); err == nil {
			return value, value, nil
		}
	}
	return "", "", invalid("«" + value + "» no es un valor de fecha agrupado.")
}

func GroupLabel(group GroupBy, column Column) string {
	if group.Bucket == BucketNone {
		return column.Label
	}
	return bucketNames[group.Bucket]
}

func MeasureLabel(measure Measure, byKey map[string]Column) string {
	if measure.Aggregate == AggCount {
		return aggregateLabels[AggCount]
	}
	return aggregateLabels[measure.Aggregate] + " " + byKey[measure.Column].Label
}

func OutputLabels(q DataQuery, columns []Column) []string {
	byKey := ColumnsByKey(columns)
	var labels []string
	for _, group := range q.GroupBy {
		label := byKey[group.Column].Label
		if group.Bucket != BucketNone {
			label += " (" + bucketNames[group.Bucket] + ")"
		}
		labels = append(labels, label)
	}
	for _, measure := range q.Measures {
		labels = append(labels, MeasureLabel(measure, byKey))
	}
	return labels
}

func DescribeFilters(filters []Filter, columns []Column) string {
	byKey := ColumnsByKey(columns)
	var parts []string
	for _, filter := range filters {
		label := byKey[filter.Column].Label
		if label == "" {
			label = filter.Column
		}
		parts = append(parts, label+" "+describeFilter(filter))
	}
	return strings.Join(parts, " y ")
}

func describeFilter(filter Filter) string {
	switch filter.Op {
	case OpEq:
		return "es " + filter.Values[0]
	case OpNe:
		return "no es " + filter.Values[0]
	case OpIn:
		return "es uno de " + strings.Join(filter.Values, ", ")
	case OpGt:
		return "es mayor que " + filter.Values[0]
	case OpGte:
		return "es al menos " + filter.Values[0]
	case OpLt:
		return "es menor que " + filter.Values[0]
	case OpLte:
		return "es a lo más " + filter.Values[0]
	case OpContains:
		return "contiene " + filter.Values[0]
	}
	from, to := filter.Values[0], filter.Values[1]
	if len(from) == 10 && len(to) == 10 && from[:4] == to[:4] && from[4:] == "-01-01" && to[4:] == "-12-31" {
		return "está en " + from[:4]
	}
	return "está entre " + from + " y " + to
}

var (
	ErrChartQuery   = invalid("El gráfico necesita una consulta sobre una tabla.")
	ErrTableQuery   = invalid("La tabla necesita una consulta sobre una tabla de datos.")
	ErrFormulaEmpty = invalid("La consulta de la cifra no devolvió datos; revisa los filtros.")
)

func (q DataQuery) UsedColumns() []string {
	var used []string
	add := func(key string) {
		if key != "" && !slices.Contains(used, key) {
			used = append(used, key)
		}
	}
	for _, filter := range q.Filters {
		add(filter.Column)
	}
	for _, group := range q.GroupBy {
		add(group.Column)
	}
	for _, measure := range q.Measures {
		add(measure.Column)
	}
	return used
}
