package domain

import (
	"fmt"
	"slices"
	"strings"
)

type ElementType string

const (
	ElementTitle   ElementType = "title"
	ElementText    ElementType = "text"
	ElementBullets ElementType = "bullets"
	ElementChart   ElementType = "chart"
	ElementStat    ElementType = "stat"
	ElementTable   ElementType = "table"
	ElementQuote   ElementType = "quote"
	ElementImage   ElementType = "image"
	ElementIcon    ElementType = "icon"
)

type Slot string

const (
	SlotTitle    Slot = "title"
	SlotSubtitle Slot = "subtitle"
	SlotBody     Slot = "body"
	SlotLeft     Slot = "left"
	SlotRight    Slot = "right"
	SlotChart    Slot = "chart"
	SlotStat     Slot = "stat"
	SlotTable    Slot = "table"
	SlotQuote    Slot = "quote"
	SlotImage    Slot = "image"
	SlotIcon     Slot = "icon"
	SlotCaption  Slot = "caption"
)

type ChartType string

const (
	ChartBar           ChartType = "bar"
	ChartBarHorizontal ChartType = "bar_horizontal"
	ChartLine          ChartType = "line"
	ChartArea          ChartType = "area"
	ChartPie           ChartType = "pie"
	ChartScatter       ChartType = "scatter"
)

func (c ChartType) Valid() bool {
	return slices.Contains([]ChartType{ChartBar, ChartBarHorizontal, ChartLine, ChartArea, ChartPie, ChartScatter}, c)
}

type FigureStatus string

const (
	StatusOK          FigureStatus = "ok"
	StatusNeedsReview FigureStatus = "needs_review"
)

const (
	TitleMaxLength      = 80
	TextMaxLength       = 400
	CaptionMaxLength    = 160
	BulletsMax          = 6
	BulletMaxLength     = 120
	HeadingMaxLength    = 60
	QuoteMaxLength      = 300
	AuthorMaxLength     = 80
	AltMaxLength        = 160
	StatLabelMaxLength  = 80
	ComparisonMaxLength = 120
	UnitMaxLength       = 12
	ColumnKeyMaxLength  = 64
)

type ChartData struct {
	Categories   []string
	Series       []ChartSeries
	MeasureLabel string
	SourceLabel  string
}

type ChartSeries struct {
	Name   string
	Values []*float64
}

type Element struct {
	ID         string
	Type       ElementType
	Slot       Slot
	Text       string
	Heading    *string
	Items      []string
	ChartType  ChartType
	Query      *DataQuery
	Category   string
	Series     *string
	Unit       *string
	Data       ChartData
	Status     FigureStatus
	Figure     string
	Label      string
	Comparison *string
	Header     []string
	Rows       [][]string
	Author     *string
	AssetID    int64
	Alt        string
	Name       string
}

func ValidIcon(name string) bool {
	return slices.Contains(IconCatalog, name)
}

func (e Element) Validate() error {
	switch e.Type {
	case ElementTitle:
		return checkText("El título", e.Text, 1, TitleMaxLength)
	case ElementText:
		limit := TextMaxLength
		if e.Slot == SlotCaption {
			limit = CaptionMaxLength
		}
		return checkText("El texto", e.Text, 1, limit)
	case ElementBullets:
		if e.Heading != nil && textLength(*e.Heading) > HeadingMaxLength {
			return invalid("El encabezado de las viñetas puede tener hasta 60 caracteres.")
		}
		if len(e.Items) < 1 || len(e.Items) > BulletsMax {
			return invalid(fmt.Sprintf("Hay %d viñetas; deben ser de 1 a %d.", len(e.Items), BulletsMax))
		}
		for _, item := range e.Items {
			if err := checkText("Cada viñeta", item, 1, BulletMaxLength); err != nil {
				return err
			}
		}
		return nil
	case ElementChart:
		return e.validateChart()
	case ElementStat:
		if e.Figure == "" {
			return invalid("La cifra destacada necesita una cifra.")
		}
		if err := checkText("La etiqueta de la cifra", e.Label, 1, StatLabelMaxLength); err != nil {
			return err
		}
		if e.Comparison != nil && textLength(*e.Comparison) > ComparisonMaxLength {
			return invalid("La comparación puede tener hasta 120 caracteres.")
		}
		return nil
	case ElementTable:
		return e.validateTable()
	case ElementQuote:
		if err := checkText("La cita", e.Text, 1, QuoteMaxLength); err != nil {
			return err
		}
		if e.Author != nil && textLength(*e.Author) > AuthorMaxLength {
			return invalid("El autor de la cita puede tener hasta 80 caracteres.")
		}
		return nil
	case ElementImage:
		if e.AssetID <= 0 {
			return invalid("La imagen necesita un archivo.")
		}
		return checkText("La descripción de la imagen", e.Alt, 1, AltMaxLength)
	case ElementIcon:
		if !ValidIcon(e.Name) {
			return invalid("El ícono «" + e.Name + "» no está en el catálogo.")
		}
		return nil
	}
	return invalid("El tipo de elemento «" + string(e.Type) + "» no existe.")
}

func (e Element) validateChart() error {
	if !e.ChartType.Valid() {
		return invalid("El tipo de gráfico «" + string(e.ChartType) + "» no existe.")
	}
	if e.Unit != nil && textLength(*e.Unit) > UnitMaxLength {
		return invalid("La unidad puede tener hasta 12 caracteres.")
	}
	if e.Query == nil {
		return invalid("El gráfico necesita una consulta.")
	}
	return nil
}

func (e Element) validateTable() error {
	if e.Query != nil {
		return nil
	}
	return ValidateTableCells(e.Header, e.Rows)
}

func ValidateTableCells(header []string, rows [][]string) error {
	if len(header) < 1 || len(header) > MaxTableColumns {
		return invalid(fmt.Sprintf("La tabla tiene %d columnas; debe tener de 1 a %d.", len(header), MaxTableColumns))
	}
	if len(rows) < 1 || len(rows) > MaxTableRows {
		return invalid(fmt.Sprintf("La tabla tiene %d filas; debe tener de 1 a %d.", len(rows), MaxTableRows))
	}
	for _, cell := range header {
		if textLength(cell) > MaxTableCellLength {
			return invalid("Una celda de la tabla pasa de 60 caracteres.")
		}
	}
	for _, row := range rows {
		if len(row) < 1 || len(row) > MaxTableColumns {
			return invalid("Una fila de la tabla debe tener de 1 a 6 celdas.")
		}
		for _, cell := range row {
			if textLength(cell) > MaxTableCellLength {
				return invalid("Una celda de la tabla pasa de 60 caracteres.")
			}
		}
	}
	return nil
}

func checkText(name, text string, minimum, maximum int) error {
	length := textLength(strings.TrimSpace(text))
	switch {
	case length < minimum:
		return invalid(name + " no puede estar vacío.")
	case textLength(text) > maximum:
		return invalid(fmt.Sprintf("%s puede tener hasta %d caracteres; tiene %d.", name, maximum, textLength(text)))
	}
	return nil
}

func (e Element) Texts() []string {
	switch e.Type {
	case ElementTitle, ElementText, ElementQuote:
		return []string{e.Text}
	case ElementBullets:
		texts := append([]string{}, e.Items...)
		if e.Heading != nil {
			texts = append(texts, *e.Heading)
		}
		return texts
	case ElementStat:
		texts := []string{e.Label}
		if e.Comparison != nil {
			texts = append(texts, *e.Comparison)
		}
		return texts
	}
	return nil
}

func (e *Element) MapTexts(change func(string) string) {
	switch e.Type {
	case ElementTitle, ElementText, ElementQuote:
		e.Text = change(e.Text)
	case ElementBullets:
		items := make([]string, len(e.Items))
		for index, item := range e.Items {
			items[index] = change(item)
		}
		e.Items = items
		if e.Heading != nil {
			heading := change(*e.Heading)
			e.Heading = &heading
		}
	case ElementStat:
		e.Label = change(e.Label)
		if e.Comparison != nil {
			comparison := change(*e.Comparison)
			e.Comparison = &comparison
		}
	}
}

var IconCatalog = []string{
	"chart-line", "chart-bar", "chart-pie", "target", "users", "user", "lightbulb", "rocket", "trending-up", "trending-down",
	"shield-check", "award", "book-open", "graduation-cap", "flask-conical", "microscope", "calculator", "database", "server", "cloud",
	"cpu", "code", "terminal", "globe", "map-pin", "building", "store", "truck", "package", "shopping-cart",
	"wallet", "banknote", "credit-card", "receipt", "percent", "calendar", "clock", "timer", "flag", "star",
	"heart", "thumbs-up", "check", "circle-check", "triangle-alert", "info", "circle-help", "search", "filter", "settings",
	"wrench", "hammer", "key", "lock", "mail", "phone", "message-square", "megaphone", "presentation", "file-text",
	"folder", "image", "camera", "video", "music", "pencil", "palette", "layers", "layout-grid", "list-checks",
	"git-branch", "zap", "leaf", "sun", "droplets", "flame", "mountain", "compass", "handshake", "scale",
}
