package domain_test

import (
	"testing"

	"framenotes/api/internal/domain"
)

func TestFormulaOperandsAndCompute(t *testing.T) {
	cases := []struct {
		op     domain.FormulaOp
		values []float64
		want   float64
		fails  bool
	}{
		{domain.FormulaValue, []float64{5}, 5, false},
		{domain.FormulaPctChange, []float64{100, 150}, 50, false},
		{domain.FormulaPctChange, []float64{0, 150}, 0, true},
		{domain.FormulaDifference, []float64{100, 150}, 50, false},
		{domain.FormulaRatio, []float64{10, 4}, 2.5, false},
		{domain.FormulaRatio, []float64{10, 0}, 0, true},
		{domain.FormulaShare, []float64{1, 4}, 25, false},
		{domain.FormulaShare, []float64{1, 0}, 0, true},
		{domain.FormulaSum, []float64{1, 2, 3}, 6, false},
		{"nada", []float64{1, 2}, 0, true},
	}
	for _, item := range cases {
		got, err := domain.Formula{Op: item.op}.Compute(item.values)
		if (err != nil) != item.fails || got != item.want {
			t.Errorf("%s: %v %v", item.op, got, err)
		}
	}
	for _, op := range []domain.FormulaOp{domain.FormulaValue, domain.FormulaRatio, domain.FormulaSum, "nada"} {
		low, high := domain.OperandCount(op)
		if (high == 0) != (op == "nada") || low > high {
			t.Errorf("%s %d %d", op, low, high)
		}
	}
}

func TestFormulaValidate(t *testing.T) {
	columns := []domain.Column{{Key: "total", Label: "Total", Type: domain.ColumnNumber}}
	lookup := func(id int64) ([]domain.Column, bool) { return columns, id == 1 }
	operand := domain.DataQuery{DatasetID: 1, Measures: []domain.Measure{{Column: "total", Aggregate: domain.AggSum}}}
	grouped := operand
	grouped.GroupBy = []domain.GroupBy{{Column: "total"}}
	missing := operand
	missing.DatasetID = 2
	cases := []struct {
		formula domain.Formula
		ok      bool
	}{
		{domain.Formula{Op: domain.FormulaValue, Operands: []domain.DataQuery{operand}}, true},
		{domain.Formula{Op: "nada"}, false},
		{domain.Formula{Op: domain.FormulaRatio, Operands: []domain.DataQuery{operand}}, false},
		{domain.Formula{Op: domain.FormulaValue, Operands: []domain.DataQuery{missing}}, false},
		{domain.Formula{Op: domain.FormulaValue, Operands: []domain.DataQuery{grouped}}, false},
	}
	for index, item := range cases {
		if err := item.formula.Validate(lookup); (err == nil) != item.ok {
			t.Errorf("%d: %v", index, err)
		}
	}
}

func TestFormatFigure(t *testing.T) {
	unit := "kg"
	cases := []struct {
		value  float64
		format domain.FigureFormat
		want   string
	}{
		{1234567.891, domain.FigureFormat{Style: domain.StyleNumber, Decimals: 1, Scale: domain.ScaleOne}, "1 234 567,9"},
		{1234567, domain.FigureFormat{Style: domain.StyleCurrency, Decimals: 1, Scale: domain.ScaleMillion}, "Bs 1,2 millones"},
		{5400, domain.FigureFormat{Style: domain.StyleNumber, Scale: domain.ScaleThousand, Unit: &unit}, "5 mil kg"},
		{12.5, domain.FigureFormat{Style: domain.StylePercent, Decimals: 1, Scale: domain.ScaleOne}, "12,5 %"},
		{-3, domain.FigureFormat{Style: domain.StyleCurrency, Scale: domain.ScaleOne, Unit: &unit}, "kg -3"},
		{-0.001, domain.FigureFormat{Style: domain.StyleNumber, Scale: domain.ScaleOne}, "0"},
	}
	for _, item := range cases {
		if got := domain.FormatFigure(item.value, item.format); got != item.want {
			t.Errorf("%v: %q want %q", item.value, got, item.want)
		}
	}
}

func TestFigureFormatValidate(t *testing.T) {
	long := "unidad demasiado larga para ser valida"
	cases := []struct {
		format domain.FigureFormat
		ok     bool
	}{
		{domain.FigureFormat{Style: domain.StyleNumber, Scale: domain.ScaleOne}, true},
		{domain.FigureFormat{Style: "x", Scale: domain.ScaleOne}, false},
		{domain.FigureFormat{Style: domain.StyleNumber, Decimals: 4, Scale: domain.ScaleOne}, false},
		{domain.FigureFormat{Style: domain.StyleNumber, Scale: "x"}, false},
		{domain.FigureFormat{Style: domain.StyleNumber, Scale: domain.ScaleOne, Unit: &long}, false},
	}
	for index, item := range cases {
		if err := item.format.Validate(); (err == nil) != item.ok {
			t.Errorf("%d: %v", index, err)
		}
	}
}

func TestExtractNumbers(t *testing.T) {
	text := "Bs 4,6 millones, 12 %, US$ 1.250, 2026, 3 mil y 15/03 con {{f1}} [Pendiente: 99]"
	numbers := domain.ExtractNumbers(text)
	var targets []float64
	for _, number := range numbers {
		targets = append(targets, number.Target())
	}
	if len(numbers) < 5 || numbers[0].Target() != 4.6e6 || numbers[0].Currency != "Bs" || !numbers[1].Percent {
		t.Fatalf("%v", numbers)
	}
	if numbers[2].Currency != "$" || numbers[2].Target() != 1250 {
		t.Fatalf("%v", numbers[2])
	}
	if !numbers[3].Ignorable() || numbers[0].Ignorable() || numbers[4].Scale != 1e3 {
		t.Fatalf("%v", numbers)
	}
	for _, number := range numbers {
		if number.Tolerance() <= 0 {
			t.Fatal("tolerance")
		}
		_ = number.Format()
	}
	if numbers[0].Format().Scale != domain.ScaleMillion || numbers[4].Format().Scale != domain.ScaleThousand || numbers[1].Format().Style != domain.StylePercent {
		t.Fatal("formats")
	}
	for _, value := range targets {
		if value == 15 || value == 99 {
			t.Fatalf("date or masked value extracted: %v", targets)
		}
	}
	if len(domain.FreeNumbers("Hay 4,5 y 900", "otro 7 000")) != 3 {
		t.Fatal("free numbers")
	}
}

func TestOriginsResolve(t *testing.T) {
	page := 2
	section := "Intro"
	formula := domain.Formula{Op: domain.FormulaValue, Operands: []domain.DataQuery{{DatasetID: 1}}}
	known := 800.0
	negative := -500.0
	origins := domain.Origins{
		Ledger:  []domain.LedgerValue{{ID: "q1", Value: 7770, Formula: formula}, {ID: "q2", Value: -321, Formula: formula}},
		Known:   []domain.Figure{{Value: &known, Formula: &formula}, {Value: &negative, Formula: &formula}},
		Sources: domain.SourceNumbers(4, "plan.pdf", &page, &section, "Las ventas llegaron a 9.100 unidades en el periodo"),
		Free:    domain.FreeNumbers("el usuario dijo 4,5"),
		Explain: func(domain.Formula) string { return "explicado" },
	}
	content := &domain.Content{Figures: map[string]domain.Figure{}}
	text, unbacked := origins.Resolve("Total 7770, otra 7770, base 800, perdida 321, deuda 500, fuente 9.100 y 9.100, libre 4,5, inventado 31415, marca {{f9}}", content)
	if len(unbacked) != 2 || unbacked[0] != "{{f9}}" {
		t.Fatalf("%v", unbacked)
	}
	if len(content.Figures) != 2 || len(content.Citations) != 1 || content.Figures["f1"].Explanation != "explicado" {
		t.Fatalf("%v %v", content.Figures, content.Citations)
	}
	if text == "" {
		t.Fatal("empty")
	}
	key := origins.NewFigure(content, domain.LedgerValue{Value: 123, Formula: formula}, domain.FigureFormat{Style: domain.StyleNumber, Scale: domain.ScaleOne})
	if key == "" || content.NextFigureKey() == key || content.NextCitationID() == "" {
		t.Fatal("keys")
	}
	nilMap := &domain.Content{}
	domain.Origins{}.NewFigure(nilMap, domain.LedgerValue{Value: 5, Formula: formula}, domain.FigureFormat{Style: domain.StyleNumber, Scale: domain.ScaleOne})
	if len(nilMap.Figures) != 1 {
		t.Fatal("nil map")
	}
}

func TestExplainFormula(t *testing.T) {
	describe := func(domain.DataQuery) string { return "q" }
	two := []domain.DataQuery{{}, {}}
	for _, op := range []domain.FormulaOp{domain.FormulaPctChange, domain.FormulaDifference, domain.FormulaRatio, domain.FormulaShare, domain.FormulaSum, domain.FormulaValue} {
		if domain.ExplainFormula(domain.Formula{Op: op, Operands: two}, describe) == "" {
			t.Errorf("%s", op)
		}
	}
}
