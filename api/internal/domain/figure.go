package domain

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

type FormulaOp string

const (
	FormulaValue      FormulaOp = "value"
	FormulaPctChange  FormulaOp = "pct_change"
	FormulaDifference FormulaOp = "difference"
	FormulaRatio      FormulaOp = "ratio"
	FormulaShare      FormulaOp = "share"
	FormulaSum        FormulaOp = "sum"
)

var ErrFormulaZero = errors.New("division by zero in a formula")

type Formula struct {
	Op       FormulaOp
	Operands []DataQuery
}

func OperandCount(op FormulaOp) (int, int) {
	switch op {
	case FormulaValue:
		return 1, 1
	case FormulaPctChange, FormulaDifference, FormulaRatio, FormulaShare:
		return 2, 2
	case FormulaSum:
		return 2, MaxFormulaOperands
	}
	return 0, 0
}

func (f Formula) Validate(columnsOf func(datasetID int64) ([]Column, bool)) error {
	low, high := OperandCount(f.Op)
	if high == 0 {
		return invalid("La operación «" + string(f.Op) + "» no existe.")
	}
	if len(f.Operands) < low || len(f.Operands) > high {
		return invalid(fmt.Sprintf("La operación %s necesita %d valores.", f.Op, low))
	}
	for _, operand := range f.Operands {
		columns, found := columnsOf(operand.DatasetID)
		if !found {
			return ErrDatasetNotFound
		}
		if len(operand.GroupBy) != 0 || len(operand.Measures) != 1 {
			return invalid("Una cifra usa una consulta sin agrupación y con una medida.")
		}
		if err := operand.Validate(columns); err != nil {
			return err
		}
	}
	return nil
}

func (f Formula) Compute(values []float64) (float64, error) {
	switch f.Op {
	case FormulaValue:
		return values[0], nil
	case FormulaPctChange:
		if values[0] == 0 {
			return 0, ErrFormulaZero
		}
		return (values[1] - values[0]) / math.Abs(values[0]) * 100, nil
	case FormulaDifference:
		return values[1] - values[0], nil
	case FormulaRatio:
		if values[1] == 0 {
			return 0, ErrFormulaZero
		}
		return values[0] / values[1], nil
	case FormulaShare:
		if values[1] == 0 {
			return 0, ErrFormulaZero
		}
		return values[0] / values[1] * 100, nil
	case FormulaSum:
		total := 0.0
		for _, value := range values {
			total += value
		}
		return total, nil
	}
	return 0, invalid("La operación «" + string(f.Op) + "» no existe.")
}

type FigureStyle string

const (
	StyleNumber   FigureStyle = "number"
	StyleCurrency FigureStyle = "currency"
	StylePercent  FigureStyle = "percent"
)

type FigureScale string

const (
	ScaleOne      FigureScale = "one"
	ScaleThousand FigureScale = "thousand"
	ScaleMillion  FigureScale = "million"
)

type FigureFormat struct {
	Style    FigureStyle
	Decimals int
	Scale    FigureScale
	Unit     *string
}

func (f FigureFormat) Validate() error {
	if f.Style != StyleNumber && f.Style != StyleCurrency && f.Style != StylePercent {
		return invalid("El estilo de la cifra es number, currency o percent.")
	}
	if f.Decimals < 0 || f.Decimals > 3 {
		return invalid("Las cifras llevan de 0 a 3 decimales.")
	}
	if f.Scale != ScaleOne && f.Scale != ScaleThousand && f.Scale != ScaleMillion {
		return invalid("La escala de la cifra es one, thousand o million.")
	}
	if f.Unit != nil && textLength(*f.Unit) > UnitMaxLength {
		return invalid("La unidad puede tener hasta 12 caracteres.")
	}
	return nil
}

func groupDigits(digits string) string {
	var builder strings.Builder
	for index, digit := range digits {
		if index > 0 && (len(digits)-index)%3 == 0 {
			builder.WriteRune(' ')
		}
		builder.WriteRune(digit)
	}
	return builder.String()
}

func formatSpanish(value float64, decimals int) string {
	text := strconv.FormatFloat(math.Abs(value), 'f', decimals, 64)
	whole, fraction, _ := strings.Cut(text, ".")
	result := groupDigits(whole)
	if fraction != "" {
		result += "," + fraction
	}
	if value < 0 && strings.Trim(result, "0, ") != "" {
		result = "-" + result
	}
	return result
}

func FormatFigure(value float64, format FigureFormat) string {
	scaled, suffix := value, ""
	switch format.Scale {
	case ScaleThousand:
		scaled, suffix = value/1e3, " mil"
	case ScaleMillion:
		scaled, suffix = value/1e6, " millones"
	}
	text := formatSpanish(scaled, format.Decimals) + suffix
	switch format.Style {
	case StyleCurrency:
		unit := "Bs"
		if format.Unit != nil {
			unit = *format.Unit
		}
		return unit + " " + text
	case StylePercent:
		return text + " %"
	}
	if format.Unit != nil && *format.Unit != "" {
		return text + " " + *format.Unit
	}
	return text
}

var markPattern = regexp.MustCompile(`\{\{f[0-9]{1,3}\}\}`)

var maskPattern = regexp.MustCompile(`\{\{f[0-9]{1,3}\}\}|\[Pendiente:[^\]]*\]`)

var numberPattern = regexp.MustCompile(`(Bs\.?\s?|US\$\s?|\$\s?|USD\s?)?(\d{1,3}(?:[ .\x{00A0}]\d{3})+(?:,\d+)?|\d+(?:,\d+)?)(\s?(?:millones|millón|mil|M)\b)?(\s?%)?`)

type Number struct {
	Raw      string
	Start    int
	End      int
	Value    float64
	Decimals int
	Scale    float64
	Currency string
	Percent  bool
}

func (n Number) Target() float64 {
	return n.Value * n.Scale
}

func (n Number) Tolerance() float64 {
	return 0.5*math.Pow(10, -float64(n.Decimals))*n.Scale + 1e-9
}

func (n Number) Ignorable() bool {
	return n.Scale == 1 && n.Decimals == 0 && !n.Percent && n.Currency == "" && (n.Value <= 12 || (n.Value >= 1900 && n.Value <= 2100))
}

func (n Number) Format() FigureFormat {
	format := FigureFormat{Style: StyleNumber, Decimals: n.Decimals, Scale: ScaleOne}
	switch n.Scale {
	case 1e3:
		format.Scale = ScaleThousand
	case 1e6:
		format.Scale = ScaleMillion
	}
	switch {
	case n.Percent:
		format.Style = StylePercent
	case n.Currency != "":
		format.Style = StyleCurrency
		unit := n.Currency
		format.Unit = &unit
	}
	return format
}

func ExtractNumbers(text string) []Number {
	var numbers []Number
	masked := maskPattern.ReplaceAllStringFunc(text, func(span string) string { return strings.Repeat("\x00", len(span)) })
	for _, match := range numberPattern.FindAllStringSubmatchIndex(masked, -1) {
		start, end := match[0], match[1]
		if start > 0 && (masked[start-1] == '/' || masked[start-1] == ':' || masked[start-1] == '-' && start > 1 && masked[start-2] >= '0' && masked[start-2] <= '9') {
			continue
		}
		if end < len(masked) && (masked[end] == '/' || masked[end] == ':') {
			continue
		}
		digits := masked[match[4]:match[5]]
		clean := strings.NewReplacer(" ", "", ".", "", " ", "").Replace(digits)
		decimals := 0
		if cut := strings.Index(clean, ","); cut >= 0 {
			decimals = len(clean) - cut - 1
			clean = strings.Replace(clean, ",", ".", 1)
		}
		value, err := strconv.ParseFloat(clean, 64)
		if err != nil {
			continue
		}
		number := Number{Raw: text[start:end], Start: start, End: end, Value: value, Decimals: decimals, Scale: 1}
		if match[6] >= 0 {
			switch strings.TrimSpace(masked[match[6]:match[7]]) {
			case "mil":
				number.Scale = 1e3
			default:
				number.Scale = 1e6
			}
		}
		if match[2] >= 0 {
			currency := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(masked[match[2]:match[3]]), "."))
			if currency == "US$" || currency == "$" || currency == "USD" {
				currency = "$"
			}
			number.Currency = currency
		}
		number.Percent = match[8] >= 0
		numbers = append(numbers, number)
	}
	return numbers
}

type LedgerValue struct {
	ID      string
	Value   float64
	Label   string
	Formula Formula
}

type KnownFigure struct {
	Figure Figure
}

type SourceNumber struct {
	SourceID   int64
	SourceName string
	Page       *int
	Section    *string
	Snippet    string
	Value      float64
}

type Origins struct {
	Ledger  []LedgerValue
	Known   []Figure
	Sources []SourceNumber
	Free    []float64
	Explain func(Formula) string
}

func FreeNumbers(texts ...string) []float64 {
	var values []float64
	for _, text := range texts {
		for _, number := range ExtractNumbers(text) {
			values = append(values, number.Target())
		}
	}
	return values
}

func SourceNumbers(sourceID int64, name string, page *int, section *string, text string) []SourceNumber {
	var found []SourceNumber
	for _, number := range ExtractNumbers(text) {
		start := max(0, number.Start-80)
		end := min(len(text), number.End+80)
		snippet := strings.Join(strings.Fields(strings.ToValidUTF8(text[start:end], "")), " ")
		found = append(found, SourceNumber{SourceID: sourceID, SourceName: name, Page: page, Section: section, Snippet: truncateRunes(snippet, 300), Value: number.Target()})
	}
	return found
}

func within(a, b, tolerance float64) bool {
	return math.Abs(a-b) <= tolerance
}

func (o Origins) Resolve(text string, content *Content) (string, []string) {
	var unbacked []string
	for _, mark := range markPattern.FindAllString(text, -1) {
		if _, found := content.Figures[mark[2:len(mark)-2]]; !found {
			unbacked = append(unbacked, mark)
		}
	}
	numbers := ExtractNumbers(text)
	replaced := text
	for index := len(numbers) - 1; index >= 0; index-- {
		number := numbers[index]
		if number.Ignorable() {
			continue
		}
		key, kept := o.resolveNumber(number, content)
		switch {
		case key != "":
			replaced = replaced[:number.Start] + "{{" + key + "}}" + replaced[number.End:]
		case !kept:
			unbacked = append(unbacked, number.Raw)
		}
	}
	return replaced, unbacked
}

func (o Origins) resolveNumber(number Number, content *Content) (string, bool) {
	target, tolerance := number.Target(), number.Tolerance()
	for _, entry := range o.Ledger {
		if !within(math.Abs(entry.Value), target, tolerance) {
			continue
		}
		if entry.Value < 0 {
			return "", true
		}
		return o.addFigure(content, entry.Value, entry.Formula, number.Format()), true
	}
	for _, known := range o.Known {
		if known.Value == nil || !within(math.Abs(*known.Value), target, tolerance) {
			continue
		}
		if *known.Value < 0 || known.Formula == nil {
			return "", true
		}
		return o.addFigure(content, *known.Value, *known.Formula, number.Format()), true
	}
	for _, source := range o.Sources {
		if within(source.Value, target, tolerance) {
			addCitation(content, source, number.Raw)
			return "", true
		}
	}
	for _, free := range o.Free {
		if within(free, target, tolerance) {
			return "", true
		}
	}
	return "", false
}

func addCitation(content *Content, source SourceNumber, raw string) {
	for _, citation := range content.Citations {
		if citation.SourceID != nil && *citation.SourceID == source.SourceID && equalPage(citation.Page, source.Page) {
			return
		}
	}
	id := source.SourceID
	content.Citations = append(content.Citations, Citation{
		ID: content.NextCitationID(), SourceID: &id, SourceName: source.SourceName, Page: source.Page, Section: source.Section,
		Quote: source.Snippet, Claim: "La cifra " + raw + " aparece en la fuente.",
	})
}

func equalPage(a, b *int) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func (o Origins) addFigure(content *Content, value float64, formula Formula, format FigureFormat) string {
	text := FormatFigure(value, format)
	for key, existing := range content.Figures {
		if existing.Formula != nil && existing.Text == text && existing.Value != nil && *existing.Value == value && existing.Format == format {
			return key
		}
	}
	key := content.NextFigureKey()
	stored := value
	explanation := ""
	if o.Explain != nil {
		explanation = o.Explain(formula)
	}
	if content.Figures == nil {
		content.Figures = map[string]Figure{}
	}
	content.Figures[key] = Figure{Text: text, Value: &stored, Explanation: explanation, Formula: &formula, Format: format, Status: StatusOK}
	return key
}

func (o Origins) NewFigure(content *Content, entry LedgerValue, format FigureFormat) string {
	return o.addFigure(content, entry.Value, entry.Formula, format)
}

func ExplainFormula(formula Formula, describe func(DataQuery) string) string {
	parts := make([]string, len(formula.Operands))
	for index, operand := range formula.Operands {
		parts[index] = describe(operand)
	}
	switch formula.Op {
	case FormulaPctChange:
		return "Variación porcentual de [" + parts[0] + "] a [" + parts[1] + "]"
	case FormulaDifference:
		return "Diferencia entre [" + parts[1] + "] y [" + parts[0] + "]"
	case FormulaRatio:
		return "Razón entre [" + parts[0] + "] y [" + parts[1] + "]"
	case FormulaShare:
		return "Participación de [" + parts[0] + "] en [" + parts[1] + "]"
	case FormulaSum:
		return "Suma de [" + strings.Join(parts, "] + [") + "]"
	}
	return parts[0]
}
