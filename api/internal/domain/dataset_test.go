package domain_test

import (
	"testing"

	"framenotes/api/internal/domain"
)

func TestDatasetNamesAndKeys(t *testing.T) {
	if domain.DatasetName("a.xlsx", nil) != "a.xlsx" || domain.DatasetName("a.xlsx", ptr("Hoja")) != "a.xlsx · Hoja" {
		t.Fatal("name")
	}
	dataset := domain.Dataset{FileName: "a.csv"}
	if dataset.DisplayName() != "a.csv" {
		t.Fatal("display")
	}
	for label, want := range map[string]string{"Año de venta": "ano_de_venta", "  Total (Bs) ": "total_bs", "Precio unitario": "precio_unitario", "***": ""} {
		if got := domain.ColumnKey(label); got != want {
			t.Errorf("%q: %q want %q", label, got, want)
		}
	}
}

func rawSheet(name string, rows ...[]string) domain.RawSheet {
	return domain.RawSheet{Name: name, Rows: rows}
}

func TestReadTable(t *testing.T) {
	raw := rawSheet("Ventas",
		[]string{"Fecha", "Región", "Total", "Precio"},
		[]string{"2026-01-15", "Norte", "1.250,50", "10,5"},
		[]string{"15/02/2026", "Sur", "2.000", "11,25"},
		[]string{"", "", "", ""},
		[]string{"2026-03-01", "Centro", "", "12"},
	)
	table, err := domain.ReadTable(raw, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(table.Rows) != 3 || len(table.Columns) != 4 {
		t.Fatalf("%v", table)
	}
	types := []domain.ColumnType{domain.ColumnDate, domain.ColumnText, domain.ColumnNumber, domain.ColumnNumber}
	for index, column := range table.Columns {
		if column.Type != types[index] {
			t.Errorf("%s: %s", column.Key, column.Type)
		}
	}
	if table.Columns[2].EmptyCount != 2 || table.Rows[0][2] != 1250.5 || table.Rows[0][3] != 10.5 {
		t.Fatalf("%v %v", table.Columns[2], table.Rows[0])
	}
	overridden, err := domain.ReadTable(raw, map[string]domain.ColumnType{"region": domain.ColumnText, "precio": domain.ColumnNumber, "total": domain.ColumnText})
	if err != nil || overridden.Columns[2].Type != domain.ColumnText {
		t.Fatalf("%v", err)
	}
	if _, err := domain.ReadTable(rawSheet("x", []string{"a", "b"}), nil); err == nil {
		t.Fatal("header only")
	}
	if _, err := domain.ReadTable(rawSheet("x", []string{"a"}, []string{""}), nil); err == nil {
		t.Fatal("blank body")
	}
	if _, err := domain.ReadTable(domain.RawSheet{}, nil); err == nil {
		t.Fatal("empty")
	}
	dot, _ := domain.ReadTable(rawSheet("x", []string{"Monto"}, []string{"1,250.50"}, []string{"3.5"}, []string{"Bs 40"}, []string{"12 %"}), nil)
	if dot.Columns[0].Type != domain.ColumnNumber {
		t.Fatalf("%v", dot.Columns)
	}
	comma, _ := domain.ReadTable(rawSheet("x", []string{"Monto"}, []string{"1.250,50"}, []string{"3,5"}), map[string]domain.ColumnType{"monto": domain.ColumnNumber})
	if comma.Rows[0][0] != 1250.5 {
		t.Fatalf("%v", comma.Rows)
	}
}

func TestInspectAndFindSheet(t *testing.T) {
	empty := rawSheet("Vacia")
	small := rawSheet("Chica", []string{"a"}, []string{"1"})
	big := rawSheet("Grande", []string{"a", "b"}, []string{"1", "2"}, []string{"3", "4"})
	if info := domain.InspectSheet(empty); info.Rows != 0 || info.Columns != 0 || info.Name != "Vacia" {
		t.Fatal("empty info")
	}
	if info := domain.InspectSheet(big); info.Rows != 2 || info.Columns != 2 {
		t.Fatalf("%v", info)
	}
	infos := []domain.SheetInfo{domain.InspectSheet(small), domain.InspectSheet(big)}
	if name := domain.SuggestedSheet(infos); name == nil || *name != "Grande" {
		t.Fatal("suggested")
	}
	if name := domain.SuggestedSheet(infos[:1]); name == nil || *name != "Chica" {
		t.Fatal("fallback")
	}
	if domain.SuggestedSheet(nil) != nil {
		t.Fatal("none")
	}
	sheets := []domain.RawSheet{small, big}
	if found, err := domain.FindSheet(sheets, nil); err != nil || found.Name != "Grande" {
		t.Fatal("default sheet")
	}
	if found, err := domain.FindSheet(sheets, ptr("Chica")); err != nil || found.Name != "Chica" {
		t.Fatal("named sheet")
	}
	if _, err := domain.FindSheet(sheets, ptr("Nada")); err == nil {
		t.Fatal("unknown sheet")
	}
	if _, err := domain.FindSheet(nil, nil); err == nil {
		t.Fatal("no sheets")
	}
}

func TestColumnOverrides(t *testing.T) {
	columns := []domain.Column{
		{Key: "a", Type: domain.ColumnText, DetectedType: domain.ColumnText},
		{Key: "b", Type: domain.ColumnText, DetectedType: domain.ColumnNumber},
	}
	if missing := domain.ColumnsMissingFrom([]string{"a", "z"}, columns); len(missing) != 1 || missing[0] != "z" {
		t.Fatal("missing")
	}
	if overrides := domain.CurrentOverrides(columns); len(overrides) != 1 || overrides["b"] != domain.ColumnText {
		t.Fatal("current")
	}
	if overrides, err := domain.ApplyColumnTypes(columns, []domain.ColumnTypePatch{{Key: "a", Type: domain.ColumnNumber}}); err != nil || overrides["a"] != domain.ColumnNumber {
		t.Fatal("apply")
	}
	if _, err := domain.ApplyColumnTypes(columns, []domain.ColumnTypePatch{{Key: "z", Type: domain.ColumnNumber}}); err == nil {
		t.Fatal("unknown key")
	}
	if _, err := domain.ApplyColumnTypes(columns, []domain.ColumnTypePatch{{Key: "a", Type: "x"}}); err == nil {
		t.Fatal("unknown type")
	}
}

func TestBuildChart(t *testing.T) {
	columns := queryColumns
	row := func(values ...any) []any { return values }
	query := domain.DataQuery{GroupBy: []domain.GroupBy{{Column: "region"}}, Measures: sumTotal()}
	chart := domain.Element{Type: domain.ElementChart, ChartType: domain.ChartBar, Query: &query, Category: "region"}
	result := domain.QueryResult{Rows: [][]any{row("Norte", 10.0), row(nil, 5.0), row("", nil), row(3.0, 1.0)}}
	data, err := domain.BuildChartData(chart, result, columns, "ventas")
	if err != nil || len(data.Categories) != 4 || data.Categories[1] != "(sin dato)" || data.Series[0].Values[2] != nil || data.Categories[3] != "3" {
		t.Fatalf("%v %v", data, err)
	}
	if _, err := domain.BuildChartData(chart, domain.QueryResult{}, columns, "ventas"); err == nil {
		t.Fatal("no rows")
	}
	noGroup := chart
	noGroup.Query = &domain.DataQuery{Measures: sumTotal()}
	if _, err := domain.BuildChartData(noGroup, result, columns, "v"); err == nil {
		t.Fatal("no group")
	}
	wrong := chart
	wrong.Category = "otra"
	if _, err := domain.BuildChartData(wrong, result, columns, "v"); err == nil {
		t.Fatal("category")
	}
	two := domain.DataQuery{GroupBy: []domain.GroupBy{{Column: "region"}, {Column: "fecha", Bucket: domain.BucketYear}}, Measures: sumTotal()}
	pivot := domain.Element{Type: domain.ElementChart, ChartType: domain.ChartBar, Query: &two, Category: "region", Series: ptr("fecha")}
	twoRows := domain.QueryResult{Rows: [][]any{row("Norte", "2025", 1.0), row("Norte", "2026", 2.0), row("Sur", "2026", 3.0)}}
	data, err = domain.BuildChartData(pivot, twoRows, columns, "v")
	if err != nil || len(data.Series) != 2 || len(data.Categories) != 2 || data.Series[0].Values[1] != nil {
		t.Fatalf("%v %v", data, err)
	}
	noSeries := pivot
	noSeries.Series = nil
	if _, err := domain.BuildChartData(noSeries, twoRows, columns, "v"); err == nil {
		t.Fatal("series needed")
	}
	badSeries := pivot
	badSeries.Series = ptr("region")
	if _, err := domain.BuildChartData(badSeries, twoRows, columns, "v"); err == nil {
		t.Fatal("series same as category")
	}
	pie := pivot
	pie.ChartType = domain.ChartPie
	if _, err := domain.BuildChartData(pie, twoRows, columns, "v"); err == nil {
		t.Fatal("pie with series")
	}
	scatter := chart
	scatter.ChartType = domain.ChartScatter
	if _, err := domain.BuildChartData(scatter, result, columns, "v"); err == nil {
		t.Fatal("scatter needs two measures")
	}
	twoMeasures := domain.DataQuery{GroupBy: []domain.GroupBy{{Column: "region"}, {Column: "fecha", Bucket: domain.BucketYear}}, Measures: append(sumTotal(), domain.Measure{Aggregate: domain.AggCount})}
	multi := pivot
	multi.Query = &twoMeasures
	if _, err := domain.BuildChartData(multi, twoRows, columns, "v"); err == nil {
		t.Fatal("series with two measures")
	}
	pieTwo := chart
	pieTwo.ChartType = domain.ChartPie
	pieTwo.Query = &domain.DataQuery{GroupBy: []domain.GroupBy{{Column: "region"}}, Measures: append(sumTotal(), domain.Measure{Aggregate: domain.AggCount})}
	if _, err := domain.BuildChartData(pieTwo, result, columns, "v"); err == nil {
		t.Fatal("pie with two measures")
	}
	var many domain.QueryResult
	for index := 0; index < 60; index++ {
		many.Rows = append(many.Rows, row(string(rune('a'+index%26))+string(rune('a'+index/26)), 1.0))
	}
	if _, err := domain.BuildChartData(chart, many, columns, "v"); err == nil {
		t.Fatal("too many categories")
	}
	pieMany := chart
	pieMany.ChartType = domain.ChartPie
	if _, err := domain.BuildChartData(pieMany, domain.QueryResult{Rows: many.Rows[:20]}, columns, "v"); err == nil {
		t.Fatal("too many slices")
	}
}

func TestBuildTable(t *testing.T) {
	query := domain.DataQuery{GroupBy: []domain.GroupBy{{Column: "region"}}, Measures: sumTotal()}
	header, rows, err := domain.BuildTable(query, domain.QueryResult{Rows: [][]any{{"Norte", 1234.5}, {nil, 10.0}}}, queryColumns)
	if err != nil || len(header) != 2 || rows[0][1] != "1 234,50" || rows[1][0] != "(sin dato)" || rows[1][1] != "10" {
		t.Fatalf("%v %v %v", header, rows, err)
	}
	if _, _, err := domain.BuildTable(query, domain.QueryResult{}, queryColumns); err == nil {
		t.Fatal("empty")
	}
	var many domain.QueryResult
	for index := 0; index < 100; index++ {
		many.Rows = append(many.Rows, []any{"x", 1.0})
	}
	if _, _, err := domain.BuildTable(query, many, queryColumns); err == nil {
		t.Fatal("too many rows")
	}
	wide := domain.DataQuery{GroupBy: make([]domain.GroupBy, 5), Measures: append(sumTotal(), sumTotal()...)}
	if _, _, err := domain.BuildTable(wide, domain.QueryResult{Rows: [][]any{{1.0}}}, queryColumns); err == nil {
		t.Fatal("too wide")
	}
}
