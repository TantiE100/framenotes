package domain_test

import (
	"strings"
	"testing"

	"framenotes/api/internal/domain"
)

var queryColumns = []domain.Column{
	{Key: "fecha", Label: "Fecha", Type: domain.ColumnDate},
	{Key: "region", Label: "Región", Type: domain.ColumnText},
	{Key: "total", Label: "Total", Type: domain.ColumnNumber},
}

func sumTotal() []domain.Measure {
	return []domain.Measure{{Column: "total", Aggregate: domain.AggSum}}
}

func TestQueryValidate(t *testing.T) {
	limit := 5
	zero := 0
	cases := []struct {
		name  string
		query domain.DataQuery
		ok    bool
	}{
		{"valid", domain.DataQuery{Measures: sumTotal(), GroupBy: []domain.GroupBy{{Column: "fecha", Bucket: domain.BucketMonth}}, OrderBy: []domain.Order{{Output: 1, Direction: "desc"}}, Limit: &limit}, true},
		{"no measures", domain.DataQuery{}, false},
		{"too many groups", domain.DataQuery{Measures: sumTotal(), GroupBy: make([]domain.GroupBy, 20)}, false},
		{"bad limit", domain.DataQuery{Measures: sumTotal(), Limit: &zero}, false},
		{"unknown group", domain.DataQuery{Measures: sumTotal(), GroupBy: []domain.GroupBy{{Column: "nada"}}}, false},
		{"bucket on text", domain.DataQuery{Measures: sumTotal(), GroupBy: []domain.GroupBy{{Column: "region", Bucket: domain.BucketYear}}}, false},
		{"unknown bucket", domain.DataQuery{Measures: sumTotal(), GroupBy: []domain.GroupBy{{Column: "fecha", Bucket: "week"}}}, false},
		{"unknown aggregate", domain.DataQuery{Measures: []domain.Measure{{Column: "total", Aggregate: "median"}}}, false},
		{"count", domain.DataQuery{Measures: []domain.Measure{{Aggregate: domain.AggCount}}}, true},
		{"unknown measure column", domain.DataQuery{Measures: []domain.Measure{{Column: "nada", Aggregate: domain.AggSum}}}, false},
		{"sum text", domain.DataQuery{Measures: []domain.Measure{{Column: "region", Aggregate: domain.AggSum}}}, false},
		{"distinct text", domain.DataQuery{Measures: []domain.Measure{{Column: "region", Aggregate: domain.AggCountDistinct}}}, true},
		{"order output", domain.DataQuery{Measures: sumTotal(), OrderBy: []domain.Order{{Output: 3, Direction: "asc"}}}, false},
		{"order direction", domain.DataQuery{Measures: sumTotal(), OrderBy: []domain.Order{{Output: 0, Direction: "up"}}}, false},
	}
	for _, item := range cases {
		if err := item.query.Validate(queryColumns); (err == nil) != item.ok {
			t.Errorf("%s: %v", item.name, err)
		}
	}
}

func TestFilterValidate(t *testing.T) {
	cases := []struct {
		name   string
		filter domain.Filter
		ok     bool
	}{
		{"eq text", domain.Filter{Column: "region", Op: domain.OpEq, Values: []string{"Norte"}}, true},
		{"unknown column", domain.Filter{Column: "x", Op: domain.OpEq, Values: []string{"a"}}, false},
		{"unknown op", domain.Filter{Column: "region", Op: "like", Values: []string{"a"}}, false},
		{"no values", domain.Filter{Column: "region", Op: domain.OpEq}, false},
		{"between one", domain.Filter{Column: "total", Op: domain.OpBetween, Values: []string{"1"}}, false},
		{"eq two", domain.Filter{Column: "region", Op: domain.OpEq, Values: []string{"a", "b"}}, false},
		{"contains number", domain.Filter{Column: "total", Op: domain.OpContains, Values: []string{"1"}}, false},
		{"bad number", domain.Filter{Column: "total", Op: domain.OpGt, Values: []string{"abc"}}, false},
		{"bad date", domain.Filter{Column: "fecha", Op: domain.OpGt, Values: []string{"15/01/2026"}}, false},
		{"good date", domain.Filter{Column: "fecha", Op: domain.OpBetween, Values: []string{"2026-01-01", "2026-12-31"}}, true},
	}
	for _, item := range cases {
		query := domain.DataQuery{Measures: sumTotal(), Filters: []domain.Filter{item.filter}}
		if err := query.Validate(queryColumns); (err == nil) != item.ok {
			t.Errorf("%s: %v", item.name, err)
		}
	}
}

func TestQueryColumnsAndLabels(t *testing.T) {
	query := domain.DataQuery{
		Filters:  []domain.Filter{{Column: "region", Op: domain.OpEq, Values: []string{"Norte"}}, {Column: "ghost", Op: domain.OpEq, Values: []string{"x"}}},
		GroupBy:  []domain.GroupBy{{Column: "fecha", Bucket: domain.BucketYear}, {Column: "region"}},
		Measures: append(sumTotal(), domain.Measure{Aggregate: domain.AggCount}),
	}
	if missing := query.MissingColumns(queryColumns); len(missing) != 1 || missing[0] != "ghost" {
		t.Fatalf("%v", missing)
	}
	if used := query.UsedColumns(); len(used) != 4 {
		t.Fatalf("%v", used)
	}
	if query.Outputs() != 4 {
		t.Fatal("outputs")
	}
	labels := domain.OutputLabels(query, queryColumns)
	if labels[0] != "Fecha (año)" || labels[3] != "Conteo de filas" {
		t.Fatalf("%v", labels)
	}
	if domain.GroupLabel(query.GroupBy[0], queryColumns[0]) != "año" || domain.GroupLabel(query.GroupBy[1], queryColumns[1]) != "Región" {
		t.Fatal("group labels")
	}
	label := domain.SourceLabel(query, queryColumns, "ventas.csv")
	if !strings.Contains(label, "ventas.csv") || !strings.Contains(label, " por ") || !strings.Contains(label, "Norte") {
		t.Fatal(label)
	}
}

func TestDescribeFilters(t *testing.T) {
	filters := []domain.Filter{
		{Column: "region", Op: domain.OpEq, Values: []string{"a"}},
		{Column: "region", Op: domain.OpNe, Values: []string{"a"}},
		{Column: "region", Op: domain.OpIn, Values: []string{"a", "b"}},
		{Column: "total", Op: domain.OpGt, Values: []string{"1"}},
		{Column: "total", Op: domain.OpGte, Values: []string{"1"}},
		{Column: "total", Op: domain.OpLt, Values: []string{"1"}},
		{Column: "total", Op: domain.OpLte, Values: []string{"1"}},
		{Column: "region", Op: domain.OpContains, Values: []string{"a"}},
		{Column: "fecha", Op: domain.OpBetween, Values: []string{"2026-01-01", "2026-12-31"}},
		{Column: "fecha", Op: domain.OpBetween, Values: []string{"2026-01-01", "2026-03-31"}},
		{Column: "otra", Op: domain.OpEq, Values: []string{"a"}},
	}
	text := domain.DescribeFilters(filters, queryColumns)
	for _, part := range []string{"es a", "no es a", "es uno de a, b", "mayor", "al menos", "menor", "a lo más", "contiene", "está en 2026", "está entre", "otra es"} {
		if !strings.Contains(text, part) {
			t.Errorf("missing %q in %s", part, text)
		}
	}
}

func TestScalarAndBucketRange(t *testing.T) {
	query := domain.DataQuery{
		DatasetID: 1,
		GroupBy:   []domain.GroupBy{{Column: "fecha", Bucket: domain.BucketQuarter}, {Column: "region"}},
		Measures:  sumTotal(),
	}
	scalar, err := query.Scalar([]string{"2026-T2", "Norte"}, 0, queryColumns)
	if err != nil || len(scalar.Filters) != 2 || scalar.Filters[0].Op != domain.OpBetween || scalar.Filters[1].Values[0] != "Norte" {
		t.Fatalf("%v %v", scalar, err)
	}
	if _, err := query.Scalar([]string{"basura"}, 0, queryColumns); err == nil {
		t.Fatal("bad group value")
	}
	day := domain.DataQuery{GroupBy: []domain.GroupBy{{Column: "fecha", Bucket: domain.BucketDay}}, Measures: sumTotal()}
	scalar, err = day.Scalar([]string{"2026-02-03"}, 0, queryColumns)
	if err != nil || scalar.Filters[0].Op != domain.OpEq {
		t.Fatalf("%v %v", scalar, err)
	}
	cases := []struct {
		bucket   domain.Bucket
		value    string
		from, to string
		ok       bool
	}{
		{domain.BucketYear, "2026", "2026-01-01", "2026-12-31", true},
		{domain.BucketYear, "x", "", "", false},
		{domain.BucketQuarter, "2026-T4", "2026-10-01", "2026-12-31", true},
		{domain.BucketQuarter, "2026-T9", "", "", false},
		{domain.BucketMonth, "2026-02", "2026-02-01", "2026-02-28", true},
		{domain.BucketMonth, "x", "", "", false},
		{domain.BucketDay, "2026-02-03", "2026-02-03", "2026-02-03", true},
		{domain.BucketDay, "x", "", "", false},
	}
	for _, item := range cases {
		from, to, err := domain.BucketRange(item.bucket, item.value)
		if (err == nil) != item.ok || from != item.from || to != item.to {
			t.Errorf("%s %s: %s %s %v", item.bucket, item.value, from, to, err)
		}
	}
}

func TestQueryErrorsMentionColumns(t *testing.T) {
	err := domain.DataQuery{Measures: []domain.Measure{{Column: "zzz", Aggregate: domain.AggSum}}}.Validate(queryColumns)
	if err == nil || !strings.Contains(err.Error(), "fecha, region, total") {
		t.Fatal(err)
	}
	if domain.KindOf(err) != domain.ErrorKindInvalid {
		t.Fatal("kind")
	}
}
