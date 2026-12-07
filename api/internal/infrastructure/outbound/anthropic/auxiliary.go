package anthropic

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	sdk "github.com/anthropics/anthropic-sdk-go/v2"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

func (c *Client) forced(ctx context.Context, system, prompt, name, description string, properties map[string]any, required []string) (json.RawMessage, error) {
	tool := sdk.BetaToolParam{
		Name: name, Description: sdk.String(description),
		InputSchema: sdk.BetaToolInputSchemaParam{Properties: properties, Required: required, ExtraFields: map[string]any{"additionalProperties": false}},
	}
	message, err := c.sdk.Beta.Messages.New(ctx, sdk.BetaMessageNewParams{
		Model:      sdk.Model(auxiliaryModel),
		MaxTokens:  auxiliaryTokens,
		System:     []sdk.BetaTextBlockParam{{Text: system}},
		Messages:   []sdk.BetaMessageParam{sdk.NewBetaUserMessage(sdk.NewBetaTextBlock(prompt))},
		Tools:      []sdk.BetaToolUnionParam{{OfTool: &tool}},
		ToolChoice: sdk.BetaToolChoiceUnionParam{OfTool: &sdk.BetaToolChoiceToolParam{Name: name}},
	})
	if err != nil {
		return nil, classify(ctx, err)
	}
	for _, block := range message.Content {
		if block.Type == "tool_use" && block.Name == name {
			return json.RawMessage(block.Input), nil
		}
	}
	return nil, fmt.Errorf("%w: the answer has no %s", ports.ErrAIInvalid, name)
}

type summaryAnswer struct {
	Line    string `json:"line"`
	Outline []struct {
		Title string `json:"title"`
		Page  int    `json:"page"`
	} `json:"outline"`
}

func (c *Client) Summarize(ctx context.Context, name, text string) (ports.SourceSummary, error) {
	raw, err := c.forced(ctx,
		"Resumes documentos en español para una persona que arma una presentación. No inventas nada: solo lo que el texto dice.",
		fmt.Sprintf("Documento «%s»:\n\n%s", name, text),
		"write_summary", "Entrega el resumen de una línea y el esquema del documento.",
		map[string]any{
			"line":    map[string]any{"type": "string", "description": "Una sola línea de hasta 140 caracteres que diga de qué trata el documento"},
			"outline": map[string]any{"type": "array", "description": "Hasta 12 secciones principales", "items": map[string]any{"type": "object", "properties": map[string]any{"title": map[string]any{"type": "string"}, "page": map[string]any{"type": "integer", "description": "Página; 0 si no se sabe"}}, "required": []string{"title", "page"}, "additionalProperties": false}},
		}, []string{"line", "outline"})
	if err != nil {
		return ports.SourceSummary{}, err
	}
	var answer summaryAnswer
	if err := json.Unmarshal(raw, &answer); err != nil || strings.TrimSpace(answer.Line) == "" {
		return ports.SourceSummary{}, fmt.Errorf("%w: summary", ports.ErrAIInvalid)
	}
	summary := ports.SourceSummary{Line: answer.Line}
	for _, entry := range answer.Outline {
		item := domain.OutlineEntry{Title: entry.Title}
		if entry.Page > 0 {
			page := entry.Page
			item.Page = &page
		}
		summary.Outline = append(summary.Outline, item)
	}
	return summary, nil
}

type findingQuery struct {
	DatasetID int64 `json:"dataset_id"`
	Filters   []struct {
		Column string   `json:"column"`
		Op     string   `json:"op"`
		Values []string `json:"values"`
	} `json:"filters"`
	GroupBy []struct {
		Column string `json:"column"`
		Bucket string `json:"bucket"`
	} `json:"group_by"`
	Measures []struct {
		Column    string `json:"column"`
		Aggregate string `json:"aggregate"`
	} `json:"measures"`
	OrderBy []struct {
		Output    int    `json:"output"`
		Direction string `json:"direction"`
	} `json:"order_by"`
	Limit int `json:"limit"`
}

func (q findingQuery) toDomain() domain.DataQuery {
	query := domain.DataQuery{DatasetID: q.DatasetID}
	for _, filter := range q.Filters {
		query.Filters = append(query.Filters, domain.Filter{Column: filter.Column, Op: domain.FilterOp(filter.Op), Values: filter.Values})
	}
	for _, group := range q.GroupBy {
		query.GroupBy = append(query.GroupBy, domain.GroupBy{Column: group.Column, Bucket: domain.Bucket(group.Bucket)})
	}
	for _, measure := range q.Measures {
		query.Measures = append(query.Measures, domain.Measure{Column: measure.Column, Aggregate: domain.Aggregate(measure.Aggregate)})
	}
	for _, order := range q.OrderBy {
		query.OrderBy = append(query.OrderBy, domain.Order{Output: order.Output, Direction: order.Direction})
	}
	if q.Limit > 0 {
		limit := q.Limit
		query.Limit = &limit
	}
	return query
}

func queryProperties() map[string]any {
	str := map[string]any{"type": "string"}
	return map[string]any{
		"dataset_id": map[string]any{"type": "integer"},
		"filters":    map[string]any{"type": "array", "items": map[string]any{"type": "object", "properties": map[string]any{"column": str, "op": map[string]any{"type": "string", "enum": []string{"eq", "ne", "in", "gt", "gte", "lt", "lte", "between", "contains"}}, "values": map[string]any{"type": "array", "items": str}}, "required": []string{"column", "op", "values"}, "additionalProperties": false}},
		"group_by":   map[string]any{"type": "array", "items": map[string]any{"type": "object", "properties": map[string]any{"column": str, "bucket": map[string]any{"type": "string", "enum": []string{"", "year", "quarter", "month", "day"}}}, "required": []string{"column", "bucket"}, "additionalProperties": false}},
		"measures":   map[string]any{"type": "array", "items": map[string]any{"type": "object", "properties": map[string]any{"column": str, "aggregate": map[string]any{"type": "string", "enum": []string{"sum", "avg", "min", "max", "count", "count_distinct"}}}, "required": []string{"column", "aggregate"}, "additionalProperties": false}},
		"order_by":   map[string]any{"type": "array", "items": map[string]any{"type": "object", "properties": map[string]any{"output": map[string]any{"type": "integer"}, "direction": map[string]any{"type": "string", "enum": []string{"asc", "desc"}}}, "required": []string{"output", "direction"}, "additionalProperties": false}},
		"limit":      map[string]any{"type": "integer", "description": "0 sin límite"},
	}
}

func queryObject() map[string]any {
	return map[string]any{"type": "object", "properties": queryProperties(), "required": []string{"dataset_id", "filters", "group_by", "measures", "order_by", "limit"}, "additionalProperties": false}
}

type findingsAnswer struct {
	Findings []struct {
		Text     string         `json:"text"`
		Op       string         `json:"op"`
		Operands []findingQuery `json:"operands"`
		Format   struct {
			Style    string `json:"style"`
			Decimals int    `json:"decimals"`
			Scale    string `json:"scale"`
			Unit     string `json:"unit"`
		} `json:"format"`
		Layout string       `json:"layout"`
		Chart  findingQuery `json:"chart_query"`
	} `json:"findings"`
}

func (c *Client) Findings(ctx context.Context, dataset domain.Dataset, profiles []ports.ColumnProfile) ([]ports.ProposedFinding, error) {
	var builder strings.Builder
	fmt.Fprintf(&builder, "Tabla id %d «%s», %d filas. Columnas:\n", dataset.ID, dataset.DisplayName(), dataset.RowCount)
	for _, profile := range profiles {
		fmt.Fprintf(&builder, "- %s (%s, %s): %s\n", profile.Column.Key, profile.Column.Label, profile.Column.Type, profile.Summary)
	}
	builder.WriteString("\nPropón de 3 a 5 hallazgos útiles para una presentación. Cada hallazgo tiene una cifra calculada con una fórmula sobre consultas sin agrupación y de una sola medida (op: value, pct_change de-a, difference de-a, ratio, share parte-total o sum), y un texto de hasta 200 caracteres que cita esa cifra como {{f1}} (nunca escribas el número). Si el hallazgo se ve mejor como gráfico, layout chart y una chart_query con una o dos agrupaciones; si no, layout stat y chart_query con dataset_id 0.")
	raw, err := c.forced(ctx,
		"Eres un analista de datos. Descubres hallazgos reales en una tabla, sin inventar columnas ni valores. Escribes en español.",
		builder.String(), "propose_findings", "Entrega los hallazgos propuestos.",
		map[string]any{"findings": map[string]any{"type": "array", "items": map[string]any{"type": "object", "properties": map[string]any{
			"text":     map[string]any{"type": "string"},
			"op":       map[string]any{"type": "string", "enum": []string{"value", "pct_change", "difference", "ratio", "share", "sum"}},
			"operands": map[string]any{"type": "array", "items": queryObject()},
			"format": map[string]any{"type": "object", "properties": map[string]any{
				"style": map[string]any{"type": "string", "enum": []string{"number", "currency", "percent"}}, "decimals": map[string]any{"type": "integer"},
				"scale": map[string]any{"type": "string", "enum": []string{"one", "thousand", "million"}}, "unit": map[string]any{"type": "string", "description": "Unidad como Bs; vacío si no hay"},
			}, "required": []string{"style", "decimals", "scale", "unit"}, "additionalProperties": false},
			"layout":      map[string]any{"type": "string", "enum": []string{"stat", "chart"}},
			"chart_query": queryObject(),
		}, "required": []string{"text", "op", "operands", "format", "layout", "chart_query"}, "additionalProperties": false}}},
		[]string{"findings"})
	if err != nil {
		return nil, err
	}
	var answer findingsAnswer
	if err := json.Unmarshal(raw, &answer); err != nil {
		return nil, fmt.Errorf("%w: findings", ports.ErrAIInvalid)
	}
	var proposals []ports.ProposedFinding
	for _, item := range answer.Findings {
		proposal := ports.ProposedFinding{Text: item.Text, Layout: domain.FindingLayout(item.Layout), Format: domain.FigureFormat{Style: domain.FigureStyle(item.Format.Style), Decimals: item.Format.Decimals, Scale: domain.FigureScale(item.Format.Scale)}}
		if strings.TrimSpace(item.Format.Unit) != "" {
			unit := item.Format.Unit
			proposal.Format.Unit = &unit
		}
		proposal.Formula.Op = domain.FormulaOp(item.Op)
		for _, operand := range item.Operands {
			proposal.Formula.Operands = append(proposal.Formula.Operands, operand.toDomain())
		}
		if proposal.Layout == domain.FindingChart && item.Chart.DatasetID != 0 {
			query := item.Chart.toDomain()
			proposal.Query = &query
		}
		proposals = append(proposals, proposal)
	}
	return proposals, nil
}

var (
	_ ports.Summarizer = (*Client)(nil)
	_ ports.Analyst    = (*Client)(nil)
)
