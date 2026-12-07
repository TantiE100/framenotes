package domain

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

const dateLayout = "2006-01-02"

var (
	ErrDatasetNotFound   = notFound("No encontramos esta tabla.").WithCode("dataset_not_found")
	ErrDatasetLimit      = conflict("Una presentación admite hasta 5 tablas.").WithCode("dataset_limit")
	ErrTableTooManyRows  = invalid("La tabla pasa de 50 000 filas.").WithCode("too_many_rows").WithField("file")
	ErrTableNoHeader     = invalid("La tabla no tiene un encabezado legible ni filas de datos.").WithCode("unreadable_file").WithField("file")
	ErrColumnType        = conflict("Esa columna la usa un gráfico, una tabla o una cifra como fecha o número; no puede pasar a texto.").WithCode("column_type")
	ErrColumnUnknown     = invalid("Esa columna no existe en la tabla.").WithField("column_types")
	ErrFindingNotFound   = notFound("No encontramos este hallazgo.").WithCode("finding_not_found")
	ErrSheetNotFound     = invalid("La hoja que elegiste no existe en el archivo.").WithField("sheet")
	ErrSheetEmpty        = invalid("La hoja que elegiste no tiene filas de datos.").WithCode("unreadable_file").WithField("sheet")
	ErrDatasetTypeChange = invalid("El tipo de columna no es válido.").WithField("column_types")
)

type ColumnType string

const (
	ColumnText   ColumnType = "text"
	ColumnNumber ColumnType = "number"
	ColumnDate   ColumnType = "date"
)

func (t ColumnType) Valid() bool {
	return t == ColumnText || t == ColumnNumber || t == ColumnDate
}

type Column struct {
	Key          string
	Label        string
	Type         ColumnType
	DetectedType ColumnType
	EmptyCount   int
}

func ColumnsByKey(columns []Column) map[string]Column {
	byKey := make(map[string]Column, len(columns))
	for _, column := range columns {
		byKey[column.Key] = column
	}
	return byKey
}

type RawSheet struct {
	Name string
	Rows [][]string
}

type SheetInfo struct {
	Name    string
	Rows    int
	Columns int
}

type Table struct {
	Columns []Column
	Rows    [][]any
}

type FindingLayout string

const (
	FindingStat  FindingLayout = "stat"
	FindingChart FindingLayout = "chart"
)

type Finding struct {
	ID     string
	Text   string
	Figure Figure
	Query  *DataQuery
	Layout FindingLayout
}

type FindingsStatus string

const (
	FindingsPending FindingsStatus = "pending"
	FindingsReady   FindingsStatus = "ready"
	FindingsFailed  FindingsStatus = "failed"
)

type Dataset struct {
	ID             int64
	PresentationID int64
	Name           string
	FileName       string
	MediaType      string
	Path           string
	Sheet          *string
	Sheets         []SheetInfo
	Columns        []Column
	RowCount       int
	Version        int
	Findings       []Finding
	FindingsStatus FindingsStatus
	Preview        [][]any
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (d Dataset) DisplayName() string {
	return DatasetName(d.FileName, d.Sheet)
}

func DatasetName(fileName string, sheet *string) string {
	if sheet == nil {
		return fileName
	}
	return fileName + " · " + *sheet
}

var (
	numberDot   = regexp.MustCompile(`^-?\d{1,3}(,\d{3})*(\.\d+)?$|^-?\d+(\.\d+)?$`)
	numberComma = regexp.MustCompile(`^-?\d{1,3}(\.\d{3})*(,\d+)?$|^-?\d+(,\d+)?$`)
	dateLayouts = []string{"2006-01-02", "02/01/2006", "2/1/2006", "02-01-2006", "2006/01/02", "01-02-06"}
	keyStrip    = transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
)

func ColumnKey(label string) string {
	plain, _, err := transform.String(keyStrip, strings.ToLower(label))
	if err != nil {
		plain = strings.ToLower(label)
	}
	var builder strings.Builder
	last := '_'
	for _, r := range plain {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			builder.WriteRune(r)
			last = r
		} else if last != '_' {
			builder.WriteRune('_')
			last = '_'
		}
	}
	return strings.Trim(builder.String(), "_")
}

func stripNumber(value string) string {
	value = strings.TrimSpace(value)
	value = strings.TrimSuffix(strings.TrimPrefix(value, "Bs"), "%")
	return strings.TrimSpace(strings.NewReplacer(" ", "", " ", "").Replace(value))
}

func parseNumber(value, decimal string) (float64, bool) {
	text := stripNumber(value)
	if text == "" {
		return 0, false
	}
	if decimal == "," {
		if !numberComma.MatchString(text) {
			return 0, false
		}
		text = strings.ReplaceAll(strings.ReplaceAll(text, ".", ""), ",", ".")
	} else {
		if !numberDot.MatchString(text) {
			return 0, false
		}
		text = strings.ReplaceAll(text, ",", "")
	}
	number, err := strconv.ParseFloat(text, 64)
	return number, err == nil
}

func parseSimpleNumber(value string) (float64, bool) {
	number, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	return number, err == nil
}

func parseDate(value string) (time.Time, bool) {
	for _, layout := range dateLayouts {
		if parsed, err := time.Parse(layout, strings.TrimSpace(value)); err == nil {
			return parsed, true
		}
	}
	return time.Time{}, false
}

func blank(row []string, index int) bool {
	return index >= len(row) || strings.TrimSpace(row[index]) == ""
}

func headerRowIndex(rows [][]string) int {
	width := 0
	for _, row := range rows {
		width = max(width, len(row))
	}
	for index, row := range rows[:min(len(rows), HeaderScanRows)] {
		filled := 0
		textual := true
		for _, cell := range row {
			if strings.TrimSpace(cell) == "" {
				continue
			}
			filled++
			if _, ok := parseNumber(cell, "."); ok {
				textual = false
			}
			if _, ok := parseDate(cell); ok {
				textual = false
			}
		}
		if filled > 0 && filled >= int(math.Ceil(float64(width)*HeaderFilledRatio)) && textual {
			return index
		}
	}
	return -1
}

type columnReading struct {
	column  Column
	decimal string
}

func detectColumns(header []string, body [][]string) []columnReading {
	readings := make([]columnReading, len(header))
	seen := map[string]int{}
	for index, label := range header {
		label = strings.TrimSpace(label)
		key := ColumnKey(label)
		if key == "" {
			key = "columna_" + strconv.Itoa(index+1)
		}
		seen[key]++
		if seen[key] > 1 {
			key += "_" + strconv.Itoa(seen[key])
		}
		if label == "" {
			label = "Columna " + strconv.Itoa(index+1)
		}
		readings[index] = columnReading{column: Column{Key: key, Label: label, Type: ColumnText, DetectedType: ColumnText}}
		var filled, dates, dot, comma int
		for _, row := range body {
			if blank(row, index) {
				continue
			}
			filled++
			if _, ok := parseDate(row[index]); ok {
				dates++
			}
			if _, ok := parseNumber(row[index], "."); ok {
				dot++
			}
			if _, ok := parseNumber(row[index], ","); ok {
				comma++
			}
		}
		if filled == 0 {
			continue
		}
		threshold := int(math.Ceil(float64(filled) * TypeDetectionRatio))
		switch {
		case dates >= threshold:
			readings[index].column.DetectedType = ColumnDate
		case comma >= threshold && comma > dot:
			readings[index].column.DetectedType, readings[index].decimal = ColumnNumber, ","
		case dot >= threshold:
			readings[index].column.DetectedType, readings[index].decimal = ColumnNumber, "."
		case comma >= threshold:
			readings[index].column.DetectedType, readings[index].decimal = ColumnNumber, ","
		}
		readings[index].column.Type = readings[index].column.DetectedType
	}
	return readings
}

func decimalFor(body [][]string, index int) string {
	var dot, comma int
	for _, row := range body {
		if blank(row, index) {
			continue
		}
		if _, ok := parseNumber(row[index], "."); ok {
			dot++
		}
		if _, ok := parseNumber(row[index], ","); ok {
			comma++
		}
	}
	if comma > dot {
		return ","
	}
	return "."
}

func InspectSheet(raw RawSheet) SheetInfo {
	header := headerRowIndex(raw.Rows)
	if header < 0 || len(raw.Rows) < header+1 {
		return SheetInfo{Name: raw.Name}
	}
	return SheetInfo{Name: raw.Name, Rows: len(raw.Rows) - header - 1, Columns: len(raw.Rows[header])}
}

func SuggestedSheet(sheets []SheetInfo) *string {
	for _, sheet := range sheets {
		if sheet.Rows >= 2 {
			name := sheet.Name
			return &name
		}
	}
	if len(sheets) > 0 {
		name := sheets[0].Name
		return &name
	}
	return nil
}

func ReadTable(raw RawSheet, overrides map[string]ColumnType) (Table, error) {
	header := headerRowIndex(raw.Rows)
	if header < 0 || len(raw.Rows) < header+2 {
		return Table{}, ErrTableNoHeader
	}
	body := raw.Rows[header+1:]
	if len(body) > MaxDatasetRows {
		return Table{}, ErrTableTooManyRows
	}
	readings := detectColumns(raw.Rows[header], body)
	for index := range readings {
		chosen, found := overrides[readings[index].column.Key]
		if !found {
			continue
		}
		readings[index].column.Type = chosen
		if chosen == ColumnNumber {
			readings[index].decimal = decimalFor(body, index)
		}
	}
	rows := make([][]any, 0, len(body))
	empty := make([]int, len(readings))
	for _, row := range body {
		values := make([]any, len(readings))
		allBlank := true
		for index, reading := range readings {
			if blank(row, index) {
				empty[index]++
				continue
			}
			allBlank = false
			text := strings.TrimSpace(row[index])
			switch reading.column.Type {
			case ColumnNumber:
				if number, ok := parseNumber(text, reading.decimal); ok {
					values[index] = number
				} else {
					empty[index]++
				}
			case ColumnDate:
				if parsed, ok := parseDate(text); ok {
					values[index] = parsed.Format(dateLayout)
				} else {
					empty[index]++
				}
			default:
				values[index] = text
			}
		}
		if !allBlank {
			rows = append(rows, values)
		}
	}
	if len(rows) == 0 {
		return Table{}, ErrTableNoHeader
	}
	columns := make([]Column, len(readings))
	for index, reading := range readings {
		columns[index] = reading.column
		columns[index].EmptyCount = empty[index]
	}
	return Table{Columns: columns, Rows: rows}, nil
}

func FindSheet(sheets []RawSheet, name *string) (RawSheet, error) {
	if len(sheets) == 0 {
		return RawSheet{}, ErrTableNoHeader
	}
	if name == nil {
		infos := make([]SheetInfo, len(sheets))
		for index, sheet := range sheets {
			infos[index] = InspectSheet(sheet)
		}
		suggested := SuggestedSheet(infos)
		name = suggested
	}
	for _, sheet := range sheets {
		if sheet.Name == *name {
			return sheet, nil
		}
	}
	return RawSheet{}, ErrSheetNotFound
}

func ColumnsMissingFrom(used []string, columns []Column) []string {
	byKey := ColumnsByKey(columns)
	var missing []string
	for _, key := range used {
		if _, found := byKey[key]; !found {
			missing = append(missing, key)
		}
	}
	return missing
}

func ApplyColumnTypes(columns []Column, patch []ColumnTypePatch) (map[string]ColumnType, error) {
	byKey := ColumnsByKey(columns)
	overrides := map[string]ColumnType{}
	for _, item := range patch {
		if _, found := byKey[item.Key]; !found {
			return nil, ErrColumnUnknown
		}
		if !item.Type.Valid() {
			return nil, ErrDatasetTypeChange
		}
		overrides[item.Key] = item.Type
	}
	return overrides, nil
}

type ColumnTypePatch struct {
	Key  string
	Type ColumnType
}

func CurrentOverrides(columns []Column) map[string]ColumnType {
	overrides := map[string]ColumnType{}
	for _, column := range columns {
		if column.Type != column.DetectedType {
			overrides[column.Key] = column.Type
		}
	}
	return overrides
}
