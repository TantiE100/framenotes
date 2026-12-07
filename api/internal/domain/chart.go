package domain

import (
	"fmt"
	"math"
	"strings"
	"unicode"
)

const emptyGroupLabel = "(sin dato)"

func groupText(value any) string {
	switch typed := value.(type) {
	case nil:
		return emptyGroupLabel
	case string:
		if typed == "" {
			return emptyGroupLabel
		}
		return typed
	case float64:
		return formatSpanish(typed, 0)
	}
	return fmt.Sprint(value)
}

func measureValue(value any) *float64 {
	number, ok := value.(float64)
	if !ok || math.IsNaN(number) {
		return nil
	}
	return &number
}

func lowerFirst(text string) string {
	runes := []rune(text)
	if len(runes) > 0 {
		runes[0] = unicode.ToLower(runes[0])
	}
	return string(runes)
}

func SourceLabel(q DataQuery, columns []Column, datasetName string) string {
	byKey := ColumnsByKey(columns)
	measures := make([]string, len(q.Measures))
	for index, measure := range q.Measures {
		measures[index] = lowerFirst(MeasureLabel(measure, byKey))
	}
	label := datasetName + " · " + strings.Join(measures, " y ")
	if len(q.GroupBy) > 0 {
		groups := make([]string, len(q.GroupBy))
		for index, group := range q.GroupBy {
			groups[index] = GroupLabel(group, byKey[group.Column])
		}
		label += " por " + strings.Join(groups, " y ")
	}
	if len(q.Filters) > 0 {
		label += " (" + DescribeFilters(q.Filters, columns) + ")"
	}
	return label
}

func BuildChartData(e Element, result QueryResult, columns []Column, datasetName string) (ChartData, error) {
	q := *e.Query
	byKey := ColumnsByKey(columns)
	measureNames := make([]string, len(q.Measures))
	for index, measure := range q.Measures {
		measureNames[index] = MeasureLabel(measure, byKey)
	}
	data := ChartData{MeasureLabel: strings.Join(measureNames, " · "), SourceLabel: SourceLabel(q, columns, datasetName)}
	if len(q.GroupBy) == 0 {
		return data, invalid("El gráfico necesita al menos una agrupación en la consulta.")
	}
	categoryIndex := -1
	for index, group := range q.GroupBy {
		if group.Column == e.Category {
			categoryIndex = index
		}
	}
	if categoryIndex < 0 {
		return data, invalid("La categoría «" + e.Category + "» tiene que ser una de las agrupaciones de la consulta.")
	}
	seriesIndex := -1
	if e.Series != nil {
		for index, group := range q.GroupBy {
			if group.Column == *e.Series && index != categoryIndex {
				seriesIndex = index
			}
		}
		if seriesIndex < 0 {
			return data, invalid("La serie «" + *e.Series + "» tiene que ser la otra agrupación de la consulta.")
		}
	} else if len(q.GroupBy) == 2 {
		return data, invalid("La consulta tiene dos agrupaciones; indica cuál es la serie.")
	}
	switch {
	case e.ChartType == ChartScatter:
		if len(q.Measures) != 2 || seriesIndex >= 0 {
			return data, invalid("Un gráfico de dispersión necesita dos medidas y una sola agrupación.")
		}
	case e.ChartType == ChartPie:
		if len(q.Measures) != 1 || seriesIndex >= 0 {
			return data, invalid("Una torta necesita una medida y una sola agrupación.")
		}
	case seriesIndex >= 0 && len(q.Measures) != 1:
		return data, invalid("Con serie, el gráfico usa una sola medida.")
	}
	if seriesIndex >= 0 {
		return pivotChart(data, q, result, categoryIndex, seriesIndex)
	}
	categories := make([]string, 0, len(result.Rows))
	series := make([]ChartSeries, len(q.Measures))
	for index := range series {
		series[index] = ChartSeries{Name: measureNames[index]}
	}
	for _, row := range result.Rows {
		categories = append(categories, groupText(row[categoryIndex]))
		for index := range q.Measures {
			series[index].Values = append(series[index].Values, measureValue(row[len(q.GroupBy)+index]))
		}
	}
	data.Categories, data.Series = categories, series
	return data, checkChartSize(e, data)
}

func pivotChart(data ChartData, q DataQuery, result QueryResult, categoryIndex, seriesIndex int) (ChartData, error) {
	categoryPosition := map[string]int{}
	seriesPosition := map[string]int{}
	var categories, names []string
	for _, row := range result.Rows {
		category, name := groupText(row[categoryIndex]), groupText(row[seriesIndex])
		if _, found := categoryPosition[category]; !found {
			categoryPosition[category] = len(categories)
			categories = append(categories, category)
		}
		if _, found := seriesPosition[name]; !found {
			seriesPosition[name] = len(names)
			names = append(names, name)
		}
	}
	series := make([]ChartSeries, len(names))
	for index, name := range names {
		series[index] = ChartSeries{Name: name, Values: make([]*float64, len(categories))}
	}
	for _, row := range result.Rows {
		series[seriesPosition[groupText(row[seriesIndex])]].Values[categoryPosition[groupText(row[categoryIndex])]] = measureValue(row[len(q.GroupBy)])
	}
	data.Categories, data.Series = categories, series
	return data, checkChartSize(Element{ChartType: ChartBar}, data)
}

func checkChartSize(e Element, data ChartData) error {
	switch {
	case len(data.Categories) == 0:
		return invalid("La consulta no devolvió filas; revisa los filtros.")
	case e.ChartType == ChartPie && len(data.Categories) > MaxPieSlices:
		return invalid(fmt.Sprintf("La torta tiene %d porciones; admite hasta %d. Agrega un límite u orden a la consulta.", len(data.Categories), MaxPieSlices))
	case len(data.Categories) > MaxChartCategories:
		return invalid(fmt.Sprintf("El gráfico tiene %d categorías; admite hasta %d. Agrega un límite u orden a la consulta.", len(data.Categories), MaxChartCategories))
	case len(data.Series) > MaxChartSeries:
		return invalid(fmt.Sprintf("El gráfico tiene %d series; admite hasta %d.", len(data.Series), MaxChartSeries))
	}
	return nil
}

func BuildTable(q DataQuery, result QueryResult, columns []Column) ([]string, [][]string, error) {
	if len(result.Rows) == 0 {
		return nil, nil, invalid("La consulta no devolvió filas; revisa los filtros.")
	}
	if len(result.Rows) > MaxTableRows {
		return nil, nil, invalid(fmt.Sprintf("La consulta da %d filas; una tabla admite hasta %d. Agrega un límite.", len(result.Rows), MaxTableRows))
	}
	if q.Outputs() > MaxTableColumns {
		return nil, nil, invalid("La tabla admite hasta 6 columnas.")
	}
	header := OutputLabels(q, columns)
	rows := make([][]string, len(result.Rows))
	for index, row := range result.Rows {
		cells := make([]string, len(row))
		for position, value := range row {
			cells[position] = truncateRunes(tableCell(value), MaxTableCellLength)
		}
		rows[index] = cells
	}
	for index := range header {
		header[index] = truncateRunes(header[index], MaxTableCellLength)
	}
	return header, rows, nil
}

func tableCell(value any) string {
	if number, ok := value.(float64); ok {
		if number == math.Trunc(number) {
			return formatSpanish(number, 0)
		}
		return formatSpanish(number, 2)
	}
	return groupText(value)
}
