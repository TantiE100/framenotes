package agent

import (
	"sort"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

type schema = map[string]any

func object(properties schema, required ...string) schema {
	if required == nil {
		required = make([]string, 0, len(properties))
		for name := range properties {
			required = append(required, name)
		}
		sort.Strings(required)
	}
	return schema{"type": "object", "properties": properties, "required": required, "additionalProperties": false}
}

func text(description string) schema {
	return schema{"type": "string", "description": description}
}

func integer(description string) schema {
	return schema{"type": "integer", "description": description}
}

func list(items schema) schema {
	return schema{"type": "array", "items": items}
}

func enum(values ...string) schema {
	return schema{"type": "string", "enum": values}
}

func layoutNamesList() []string {
	names := make([]string, len(domain.Layouts))
	for index, layout := range domain.Layouts {
		names[index] = string(layout)
	}
	return names
}

func querySchema() schema {
	return object(schema{
		"dataset_id": integer("Id de la tabla"),
		"filters": list(object(schema{
			"column": text("Clave de la columna"),
			"op":     enum("eq", "ne", "in", "gt", "gte", "lt", "lte", "between", "contains"),
			"values": list(text("Valores; las fechas como AAAA-MM-DD y los números con punto; between lleva dos")),
		})),
		"group_by": list(object(schema{
			"column": text("Clave de la columna"),
			"bucket": enum("", "year", "quarter", "month", "day"),
		})),
		"measures": list(object(schema{
			"column":    text("Clave de la columna; vacío con count"),
			"aggregate": enum("sum", "avg", "min", "max", "count", "count_distinct"),
		})),
		"order_by": list(object(schema{
			"output":    integer("Índice de la columna de salida: primero las agrupaciones y luego las medidas"),
			"direction": enum("asc", "desc"),
		})),
		"limit": integer("Máximo de filas; 0 sin límite"),
	})
}

func elementVariants() []schema {
	slot := enum("title", "subtitle", "body", "left", "right", "chart", "stat", "table", "quote", "image", "icon", "caption")
	id := text("Id del elemento existente que conservas, como e2; vacío para uno nuevo")
	return []schema{
		object(schema{"id": id, "type": enum("title", "text", "quote"), "slot": slot, "text": text("El texto"), "author": text("Autor de la cita; vacío si no hay")}),
		object(schema{"id": id, "type": enum("bullets"), "slot": slot, "heading": text("Encabezado; vacío si no hay"), "items": list(text("Una viñeta"))}),
		object(schema{
			"id": id, "type": enum("chart"), "slot": slot, "chart_type": enum("bar", "bar_horizontal", "line", "area", "pie", "scatter"),
			"query": querySchema(), "category": text("Clave de la agrupación del eje x"), "series": text("Clave de la otra agrupación; vacío si no hay"), "unit": text("Unidad como Bs o %; vacío si no hay"),
		}),
		object(schema{"id": id, "type": enum("stat"), "slot": slot, "value": text("La cifra ya formateada"), "label": text("Etiqueta de la cifra"), "comparison": text("Texto bajo la cifra; vacío si no hay")}),
		object(schema{
			"id": id, "type": enum("table"), "slot": slot, "query": querySchema(),
			"header": list(text("Encabezado de columna; vacío si la tabla sale de la consulta")), "rows": list(list(text("Celda"))),
		}),
		object(schema{"id": id, "type": enum("image", "icon"), "slot": slot, "asset_id": integer("Id de la imagen; 0 con un ícono"), "alt": text("Descripción de la imagen"), "name": text("Nombre del ícono; vacío con una imagen")}),
	}
}

func citationSchema() schema {
	return object(schema{
		"source_id": integer("Id de la fuente"), "page": integer("Página; 0 si no aplica"), "section": text("Sección; vacío si no aplica"),
		"quote": text("Fragmento textual exacto de la fuente"), "claim": text("Lo que la diapositiva dice con él"),
	})
}

const strictSchemas = false

func Tools() []ports.ToolSpec {
	elements := schema{"type": "array", "items": schema{"anyOf": elementVariants()}}
	return []ports.ToolSpec{
		{
			Name: string(domain.ToolReadSource), Description: "Lee el texto de una fuente, por página o por sección. Sin página ni sección devuelve el comienzo.",
			Schema: object(schema{"source_id": integer("Id de la fuente"), "page": integer("Página; 0 para no filtrar"), "section": text("Parte del nombre de una sección; vacío para no filtrar")}),
		},
		{
			Name: string(domain.ToolSearchSources), Description: "Busca palabras en todas las fuentes y devuelve los pasajes con su página.",
			Schema: object(schema{"query": text("Palabras a buscar")}),
		},
		{
			Name: string(domain.ToolQueryData), Description: "Consulta una tabla de datos. Los valores que devuelve son los únicos que puedes escribir como cifras. Devuelve hasta 50 filas.",
			Schema: querySchema(),
		},
		{
			Name: string(domain.ToolCalculate), Description: "Calcula una cifra derivada de consultas sin agrupación y de una sola medida: value, pct_change (de, a), difference (de, a), ratio, share (parte, total) o sum.",
			Schema: object(schema{"op": enum("value", "pct_change", "difference", "ratio", "share", "sum"), "operands": list(querySchema())}),
		},
		{
			Name: string(domain.ToolSetOutline), Description: "Fija el esquema de la presentación nueva. Se llama una sola vez, antes de crear diapositivas.",
			Schema: object(schema{
				"title":  text("Título de la presentación"),
				"slides": list(object(schema{"title": text("Título de la diapositiva"), "layout": enum(layoutNamesList()...), "brief": text("De qué trata, en una frase")})),
			}),
		},
		{
			Name: string(domain.ToolCreateSlide), Description: "Crea una diapositiva.", Strict: strictSchemas,
			Schema: object(schema{
				"position": integer("Posición, desde 1; 0 al final"), "layout": enum(layoutNamesList()...), "elements": elements,
				"notes": text("Notas del presentador"), "citations": list(citationSchema()),
			}),
		},
		{
			Name: string(domain.ToolUpdateSlide), Description: "Cambia una diapositiva existente. Los elementos que envías reemplazan a los actuales: repite los que conservas con su id.", Strict: strictSchemas,
			Schema: object(schema{
				"slide_id": integer("Id de la diapositiva"), "layout": enum(append([]string{""}, layoutNamesList()...)...), "elements": elements,
				"notes": text("Notas nuevas; vacío para dejarlas"), "citations": list(citationSchema()),
			}),
		},
		{
			Name: string(domain.ToolSetLayout), Description: "Cambia el diseño de una diapositiva y reubica sus elementos.",
			Schema: object(schema{"slide_id": integer("Id de la diapositiva"), "layout": enum(layoutNamesList()...)}),
		},
		{
			Name: string(domain.ToolMoveSlide), Description: "Mueve una diapositiva a otra posición.",
			Schema: object(schema{"slide_id": integer("Id de la diapositiva"), "position": integer("Nueva posición, desde 1")}),
		},
		{
			Name: string(domain.ToolDeleteSlides), Description: "Elimina diapositivas.",
			Schema: object(schema{"slide_ids": list(integer("Id de la diapositiva"))}),
		},
		{
			Name: string(domain.ToolApplyTemplate), Description: "Cambia la plantilla de la presentación por otra de la persona.",
			Schema: object(schema{"template_id": integer("Id de la plantilla")}),
		},
		{
			Name: string(domain.ToolProposePreference), Description: "Propone guardar una preferencia que valdría para futuras presentaciones. La persona decide si la acepta.",
			Schema: object(schema{"category": enum("language_tone", "content", "design", "charts"), "text": text("La preferencia en una frase de 3 a 200 caracteres")}),
		},
		{
			Name: string(domain.ToolAskConfirmation), Description: "Pide confirmación antes de un cambio que toca más de 3 diapositivas existentes. Después termina tu respuesta.",
			Schema: object(schema{"summary": text("Qué cambiarías"), "slide_ids": list(integer("Id de la diapositiva afectada"))}),
		},
		{
			Name: string(domain.ToolSuggestNext), Description: "Sugiere hasta 3 siguientes pasos como frases cortas que la persona puede enviar.",
			Schema: object(schema{"items": list(text("Una sugerencia"))}),
		},
	}
}
