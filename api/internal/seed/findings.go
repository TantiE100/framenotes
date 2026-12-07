package seed

import (
	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

func formatOf(style domain.FigureStyle, decimals int, scale domain.FigureScale) domain.FigureFormat {
	return domain.FigureFormat{Style: style, Decimals: decimals, Scale: scale}
}

func scalar(q Q) domain.DataQuery {
	return q.Domain()
}

func salesFindings() []ports.ProposedFinding {
	y26, y25 := salesTotal(0, 2026), salesTotal(0, 2025)
	north := Q{Filters: append(year(0, 2026), Filter{Column: "region", Op: "eq", Values: []string{"Norte"}}), Measures: []Measure{{Column: "total_bs", Aggregate: "sum"}}}
	byRegion := Q{Filters: year(0, 2026), GroupBy: []Group{{Column: "region"}}, Measures: []Measure{{Column: "total_bs", Aggregate: "sum"}}, OrderBy: []Order{{Output: 1, Direction: "desc"}}}
	average := Q{Filters: year(0, 2026), Measures: []Measure{{Column: "descuento", Aggregate: "avg"}}}
	return []ports.ProposedFinding{
		{Text: "Las ventas de 2026 variaron {{f1}} frente a 2025.", Formula: domain.Formula{Op: domain.FormulaPctChange, Operands: []domain.DataQuery{scalar(y25), scalar(y26)}}, Format: formatOf(domain.StylePercent, 1, domain.ScaleOne), Layout: domain.FindingStat},
		{Text: "El Norte aportó {{f1}} de las ventas de 2026.", Formula: domain.Formula{Op: domain.FormulaShare, Operands: []domain.DataQuery{scalar(north), scalar(y26)}}, Format: formatOf(domain.StylePercent, 1, domain.ScaleOne), Layout: domain.FindingStat},
		{Text: "Las ventas de 2026 se reparten así entre regiones; el total fue {{f1}}.", Formula: domain.Formula{Op: domain.FormulaValue, Operands: []domain.DataQuery{scalar(y26)}}, Format: formatOf(domain.StyleCurrency, 1, domain.ScaleMillion), Layout: domain.FindingChart, Query: dq(byRegion)},
		{Text: "El descuento promedio de 2026 fue {{f1}}.", Formula: domain.Formula{Op: domain.FormulaValue, Operands: []domain.DataQuery{scalar(average)}}, Format: formatOf(domain.StylePercent, 1, domain.ScaleOne), Layout: domain.FindingStat},
	}
}

func goalsFindings() []ports.ProposedFinding {
	total := Q{Filters: []Filter{{Column: "ano", Op: "eq", Values: []string{"2026"}}}, Measures: []Measure{{Column: "meta_bs", Aggregate: "sum"}}}
	last := Q{Filters: []Filter{{Column: "ano", Op: "eq", Values: []string{"2025"}}}, Measures: []Measure{{Column: "meta_bs", Aggregate: "sum"}}}
	return []ports.ProposedFinding{
		{Text: "La meta total de 2026 es {{f1}}.", Formula: domain.Formula{Op: domain.FormulaValue, Operands: []domain.DataQuery{scalar(total)}}, Format: formatOf(domain.StyleCurrency, 1, domain.ScaleMillion), Layout: domain.FindingStat},
		{Text: "La meta de 2026 crece {{f1}} frente a la de 2025.", Formula: domain.Formula{Op: domain.FormulaPctChange, Operands: []domain.DataQuery{scalar(last), scalar(total)}}, Format: formatOf(domain.StylePercent, 1, domain.ScaleOne), Layout: domain.FindingStat},
		{Text: "Las metas de 2026 suman {{f1}}.", Formula: domain.Formula{Op: domain.FormulaValue, Operands: []domain.DataQuery{scalar(total)}}, Format: formatOf(domain.StyleCurrency, 1, domain.ScaleMillion), Layout: domain.FindingStat},
	}
}

func surveyFindings() []ports.ProposedFinding {
	all := Q{Measures: []Measure{{Aggregate: "count"}}}
	users := Q{Filters: []Filter{{Column: "usa_la_app", Op: "eq", Values: []string{"Sí"}}}, Measures: []Measure{{Aggregate: "count"}}}
	satisfaction := Q{Measures: []Measure{{Column: "satisfaccion", Aggregate: "avg"}}}
	byCareer := Q{GroupBy: []Group{{Column: "carrera"}}, Measures: []Measure{{Column: "satisfaccion", Aggregate: "avg"}}, OrderBy: []Order{{Output: 1, Direction: "desc"}}}
	return []ports.ProposedFinding{
		{Text: "{{f1}} de quienes respondieron ya usan la app.", Formula: domain.Formula{Op: domain.FormulaShare, Operands: []domain.DataQuery{scalar(users), scalar(all)}}, Format: formatOf(domain.StylePercent, 1, domain.ScaleOne), Layout: domain.FindingStat},
		{Text: "La satisfacción promedio es {{f1}} de 5.", Formula: domain.Formula{Op: domain.FormulaValue, Operands: []domain.DataQuery{scalar(satisfaction)}}, Format: formatOf(domain.StyleNumber, 2, domain.ScaleOne), Layout: domain.FindingStat},
		{Text: "La satisfacción promedio por carrera, con una media general de {{f1}}.", Formula: domain.Formula{Op: domain.FormulaValue, Operands: []domain.DataQuery{scalar(satisfaction)}}, Format: formatOf(domain.StyleNumber, 2, domain.ScaleOne), Layout: domain.FindingChart, Query: dq(byCareer)},
	}
}

func dq(q Q) *domain.DataQuery {
	query := q.Domain()
	return &query
}
