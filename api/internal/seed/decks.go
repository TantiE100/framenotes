package seed

import (
	"fmt"

	"framenotes/api/internal/domain"
)

type el = map[string]any

func titleEl(text string) el {
	return el{"type": "title", "slot": "title", "text": text}
}

func textEl(slot, text string) el {
	return el{"type": "text", "slot": slot, "text": text}
}

func bulletsEl(slot, heading string, items ...string) el {
	return el{"type": "bullets", "slot": slot, "heading": heading, "items": items}
}

func chartEl(kind string, q Q, category, series, unit string) el {
	return el{"type": "chart", "slot": "chart", "chart_type": kind, "query": q, "category": category, "series": series, "unit": unit}
}

func statEl(value, label, comparison string) el {
	return el{"type": "stat", "slot": "stat", "value": value, "label": label, "comparison": comparison}
}

func tableEl(q Q) el {
	return el{"type": "table", "slot": "table", "query": q}
}

func manualTable(header []string, rows [][]string) el {
	return el{"type": "table", "slot": "table", "header": header, "rows": rows}
}

func quoteEl(text, author string) el {
	return el{"type": "quote", "slot": "quote", "text": text, "author": author}
}

type cite struct {
	SourceID int64  `json:"source_id"`
	Page     int    `json:"page"`
	Section  string `json:"section"`
	Quote    string `json:"quote"`
	Claim    string `json:"claim"`
}

func slide(layout string, notes string, citations []cite, elements ...el) el {
	return el{"position": 0, "layout": layout, "elements": elements, "notes": notes, "citations": citations}
}

func outline(title string, items ...[3]string) el {
	slides := make([]el, len(items))
	for index, item := range items {
		slides[index] = el{"title": item[0], "layout": item[1], "brief": item[2]}
	}
	return el{"title": title, "slides": slides}
}

func money(value float64) string {
	unit := "Bs"
	return domain.FormatFigure(value, domain.FigureFormat{Style: domain.StyleCurrency, Decimals: 1, Scale: domain.ScaleMillion, Unit: &unit})
}

func percent(value float64) string {
	return domain.FormatFigure(value, domain.FigureFormat{Style: domain.StylePercent, Decimals: 1, Scale: domain.ScaleOne})
}

func whole(value float64) string {
	return domain.FormatFigure(value, domain.FigureFormat{Style: domain.StyleNumber, Scale: domain.ScaleOne})
}

func year(dataset int64, y int) []Filter {
	return []Filter{{Column: "fecha", Op: "between", Values: []string{fmt.Sprintf("%d-01-01", y), fmt.Sprintf("%d-12-31", y)}}}
}

func salesTotal(dataset int64, y int) Q {
	return Q{DatasetID: dataset, Filters: year(dataset, y), Measures: []Measure{{Column: "total_bs", Aggregate: "sum"}}}
}

func salesDeck(sales, goals, sourceID int64) Play {
	return func(env *Env) (string, error) {
		total26, err := env.Value(salesTotal(sales, 2026))
		if err != nil {
			return "", err
		}
		growth, err := env.Change(salesTotal(sales, 2025), salesTotal(sales, 2026))
		if err != nil {
			return "", err
		}
		byRegion := Q{DatasetID: sales, Filters: year(sales, 2026), GroupBy: []Group{{Column: "region"}}, Measures: []Measure{{Column: "total_bs", Aggregate: "sum"}}, OrderBy: []Order{{Output: 1, Direction: "desc"}}}
		monthly := Q{DatasetID: sales, Filters: year(sales, 2026), GroupBy: []Group{{Column: "fecha", Bucket: "month"}}, Measures: []Measure{{Column: "total_bs", Aggregate: "sum"}}}
		byCategory := Q{DatasetID: sales, Filters: year(sales, 2026), GroupBy: []Group{{Column: "categoria"}}, Measures: []Measure{{Column: "total_bs", Aggregate: "sum"}, {Column: "", Aggregate: "count"}}, OrderBy: []Order{{Output: 1, Direction: "desc"}}}
		targets := Q{DatasetID: goals, Filters: []Filter{{Column: "ano", Op: "eq", Values: []string{"2026"}}}, GroupBy: []Group{{Column: "region"}}, Measures: []Measure{{Column: "meta_bs", Aggregate: "sum"}}, OrderBy: []Order{{Output: 1, Direction: "desc"}}}
		for _, query := range []Q{salesTotal(sales, 2026), salesTotal(sales, 2025), byRegion, monthly, byCategory, targets} {
			if err := env.Call("query_data", query); err != nil {
				return "", err
			}
		}
		if err := env.Call("calculate", el{"op": "pct_change", "operands": []Q{salesTotal(sales, 2025), salesTotal(sales, 2026)}}); err != nil {
			return "", err
		}
		steps := []struct {
			tool  string
			input any
		}{
			{"set_outline", outline("Resultados comerciales 2026",
				[3]string{"Resultados comerciales 2026", "cover", "Portada para el directorio"},
				[3]string{"Las ventas del año", "stat", "Total 2026 y variación contra 2025"},
				[3]string{"Ventas por región", "chart", "Cómo se reparten las ventas entre regiones"},
				[3]string{"Evolución mensual", "chart", "Ventas de cada mes de 2026"},
				[3]string{"Metas por región", "table", "Meta de 2026 de cada región"},
				[3]string{"Categorías", "table", "Ventas por categoría"},
				[3]string{"Lo que decía el plan", "title_text", "Objetivos del plan comercial"},
				[3]string{"Próximos pasos", "closing", "Cierre"})},
			{"create_slide", slide("cover", "Presenta el cierre comercial de la gestión ante el directorio.", nil,
				titleEl("Resultados comerciales 2026"), textEl("subtitle", "Distribuidora Ejemplo · Gerencia Comercial"))},
			{"create_slide", slide("stat", "El total incluye descuentos. La variación compara el año completo contra 2025.", nil,
				titleEl("Las ventas del año"), statEl(money(total26), "Ventas de 2026", fmt.Sprintf("%s frente a 2025", percent(growth))))},
			{"create_slide", slide("chart", "El Norte lidera; compara cada región con su meta en la lámina siguiente.", nil,
				titleEl("Ventas por región"), chartEl("bar", byRegion, "region", "", "Bs"), textEl("caption", "Ventas de 2026 por región"))},
			{"create_slide", slide("chart", "Mira los meses de mayor y menor venta antes de hablar de estacionalidad.", nil,
				titleEl("Evolución mensual"), chartEl("line", monthly, "fecha", "", "Bs"), textEl("caption", "Ventas de cada mes de 2026"))},
			{"create_slide", slide("table", "Las metas vienen de la hoja Metas del mismo archivo.", nil,
				titleEl("Metas por región"), tableEl(targets), textEl("caption", "Meta de ventas 2026 en bolivianos"))},
			{"create_slide", slide("table", "Bebidas y Lácteos concentran la mayor parte del volumen.", nil,
				titleEl("Ventas por categoría"), tableEl(byCategory))},
			{"create_slide", slide("title_text", "Recuerda que la meta de crecimiento total fue aprobada por el directorio.", []cite{
				{SourceID: sourceID, Page: 2, Quote: "El directorio aprobó una meta de crecimiento de 8 % en ventas totales respecto de", Claim: "La meta general de 2026 fue crecer 8 %"},
			}, titleEl("Lo que decía el plan"), bulletsEl("body", "", "Crecer 8 % en ventas totales respecto de 2025", "Norte con la nueva ruta de Montero: 12 %", "Occidente con foco en El Alto: 9 %", "Sur: sostener el nivel de 2025"))},
			{"create_slide", slide("closing", "Cierra con decisiones concretas para el primer trimestre.", nil,
				titleEl("Próximos pasos"), textEl("subtitle", "Revisar la ruta de Montero y la frecuencia de visita en el Sur"), textEl("body", "[Pendiente: fecha de la próxima revisión con el directorio]"))},
			{"suggest_next", el{"items": []string{"Agrega una diapositiva con las ventas por vendedor", "Compara las ventas de cada región contra su meta", "Resume la lámina de categorías en una sola cifra"}}},
		}
		for _, step := range steps {
			if err := env.Call(step.tool, step.input); err != nil {
				return "", err
			}
		}
		return "Armé la presentación de resultados comerciales 2026 con las ventas del año, su evolución, las metas y lo que decía el plan.", nil
	}
}

func shareOf(part, whole Q) domain.Formula {
	return domain.Formula{Op: domain.FormulaShare, Operands: []domain.DataQuery{part.Domain(), whole.Domain()}}
}
