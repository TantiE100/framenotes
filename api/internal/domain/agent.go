package domain

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

var (
	ErrRunNotFound     = notFound("No encontramos esta respuesta.").WithCode("run_not_found")
	ErrRunNotActive    = conflict("Esta respuesta ya no está en curso.").WithCode("run_not_active")
	ErrRunNotRetryable = conflict("Solo se puede reintentar la última respuesta si falló o se detuvo.").WithCode("run_not_retryable")
	ErrRunNotAwaiting  = conflict("Esta respuesta no está esperando confirmación.").WithCode("run_not_awaiting")
)

type RunKind string

const (
	RunGenerate RunKind = "generate"
	RunChat     RunKind = "chat"
)

type RunStatus string

const (
	RunRunning              RunStatus = "running"
	RunAwaitingConfirmation RunStatus = "awaiting_confirmation"
	RunCompleted            RunStatus = "completed"
	RunCancelled            RunStatus = "cancelled"
	RunFailed               RunStatus = "failed"
)

func (s RunStatus) Active() bool {
	return s == RunRunning || s == RunAwaitingConfirmation
}

type Tool string

const (
	ToolReadSource        Tool = "read_source"
	ToolSearchSources     Tool = "search_sources"
	ToolQueryData         Tool = "query_data"
	ToolCalculate         Tool = "calculate"
	ToolSetOutline        Tool = "set_outline"
	ToolCreateSlide       Tool = "create_slide"
	ToolUpdateSlide       Tool = "update_slide"
	ToolSetLayout         Tool = "set_layout"
	ToolMoveSlide         Tool = "move_slide"
	ToolDeleteSlides      Tool = "delete_slides"
	ToolApplyTemplate     Tool = "apply_template"
	ToolProposePreference Tool = "propose_preference"
	ToolAskConfirmation   Tool = "ask_confirmation"
	ToolSuggestNext       Tool = "suggest_next"
)

type StepStatus string

const (
	StepRunning StepStatus = "running"
	StepDone    StepStatus = "done"
	StepFailed  StepStatus = "failed"
)

type Failure struct {
	Message string
	Code    string
}

type Selection struct {
	SlideID   int64
	ElementID *string
}

type OutlineSlide struct {
	Position int
	Title    string
	Layout   Layout
	Brief    string
}

type AppliedPreference struct {
	ID   int64
	Text string
}

type Outline struct {
	Title       string
	Slides      []OutlineSlide
	Preferences []AppliedPreference
}

type Confirmation struct {
	Summary  string
	SlideIDs []int64
}

type Step struct {
	ID         int64
	RunID      int64
	Position   int
	Tool       Tool
	Summary    string
	Status     StepStatus
	SlideIDs   []int64
	Error      *string
	CreatedAt  time.Time
	FinishedAt *time.Time
}

type Usage struct {
	Input      int64
	Output     int64
	CacheWrite int64
	CacheRead  int64
}

func (u Usage) Add(other Usage) Usage {
	return Usage{Input: u.Input + other.Input, Output: u.Output + other.Output, CacheWrite: u.CacheWrite + other.CacheWrite, CacheRead: u.CacheRead + other.CacheRead}
}

func (u Usage) Cost() float64 {
	return (float64(u.Input)*4 + float64(u.CacheWrite)*5 + float64(u.CacheRead)*0.2 + float64(u.Output)*20) / 1e6
}

type Run struct {
	ID             int64
	PresentationID int64
	Kind           RunKind
	Status         RunStatus
	Request        string
	Selection      *Selection
	Confirmed      bool
	Text           string
	Outline        *Outline
	SlideIDs       []int64
	Preferences    []int64
	Suggestions    []string
	Confirmation   *Confirmation
	Failure        *Failure
	RevisionID     *int64
	Model          string
	Turns          int
	Usage          Usage
	StartedAt      time.Time
	FinishedAt     *time.Time
	Steps          []Step
	Offer          *Offer
	CanUndo        bool
}

type Message struct {
	ID        int64
	Role      string
	Text      string
	Selection *Selection
	Run       *Run
	CreatedAt time.Time
}

func UserMessageID(runID int64) int64 {
	return runID*2 - 1
}

func AssistantMessageID(runID int64) int64 {
	return runID * 2
}

func (s Selection) Describe(slide *Slide) string {
	if s.ElementID == nil {
		return fmt.Sprintf("la diapositiva %d", positionOf(slide))
	}
	kind := "elemento"
	if slide != nil {
		if index, found := slide.Content.Element(*s.ElementID); found {
			kind = elementKindName(slide.Content.Elements[index].Type)
		}
	}
	return fmt.Sprintf("%s %s de la diapositiva %d", kind, *s.ElementID, positionOf(slide))
}

func positionOf(slide *Slide) int {
	if slide == nil {
		return 0
	}
	return slide.Position
}

func elementKindName(kind ElementType) string {
	switch kind {
	case ElementChart:
		return "el gráfico"
	case ElementTitle:
		return "el título"
	case ElementBullets:
		return "las viñetas"
	case ElementStat:
		return "la cifra destacada"
	case ElementTable:
		return "la tabla"
	case ElementQuote:
		return "la cita"
	case ElementImage:
		return "la imagen"
	case ElementIcon:
		return "el ícono"
	}
	return "el texto"
}

var (
	ErrToolOutlineNotAllowed = invalid("set_outline solo se usa al generar una presentación nueva.")
	ErrToolOutlineRepeated   = invalid("El esquema ya está fijado; sigue creando las diapositivas.")
	ErrToolPreferenceTwice   = invalid("Ya propusiste una preferencia en esta respuesta.")
	ErrToolConfirmTwice      = invalid("Ya pediste confirmación en esta respuesta.")
	ErrToolNeedsConfirmation = invalid("Este cambio toca más de 3 diapositivas existentes. Llama a ask_confirmation con el resumen de lo que cambiarías y termina tu respuesta.")
	ErrToolSlideLimit        = invalid("La presentación ya tiene 40 diapositivas.")
)

type RunRules struct {
	Generation   bool
	Confirmed    bool
	OutlineSet   bool
	Proposed     bool
	AskedConfirm bool
	Existing     map[int64]bool
	Touched      map[int64]bool
}

func NewRunRules(kind RunKind, confirmed bool, existing []int64) *RunRules {
	rules := &RunRules{Generation: kind == RunGenerate, Confirmed: confirmed, Existing: map[int64]bool{}, Touched: map[int64]bool{}}
	for _, id := range existing {
		rules.Existing[id] = true
	}
	return rules
}

func (r *RunRules) CheckTool(tool Tool) error {
	switch tool {
	case ToolSetOutline:
		if !r.Generation {
			return ErrToolOutlineNotAllowed
		}
		if r.OutlineSet {
			return ErrToolOutlineRepeated
		}
	case ToolProposePreference:
		if r.Proposed {
			return ErrToolPreferenceTwice
		}
	case ToolAskConfirmation:
		if r.AskedConfirm {
			return ErrToolConfirmTwice
		}
	}
	return nil
}

func (r *RunRules) CheckChange(slideIDs []int64) error {
	if r.Generation || r.Confirmed {
		return nil
	}
	count := 0
	seen := map[int64]bool{}
	for id := range r.Touched {
		seen[id] = true
		count++
	}
	for _, id := range slideIDs {
		if r.Existing[id] && !seen[id] {
			seen[id] = true
			count++
		}
	}
	if count > MaxUnconfirmedSlideChanges {
		return ErrToolNeedsConfirmation
	}
	return nil
}

func (r *RunRules) NoteChange(slideIDs []int64) {
	for _, id := range slideIDs {
		if r.Existing[id] {
			r.Touched[id] = true
		}
	}
}

func SlideRange(positions []int) string {
	sorted := slices.Clone(positions)
	slices.Sort(sorted)
	var parts []string
	for index := 0; index < len(sorted); {
		end := index
		for end+1 < len(sorted) && sorted[end+1] == sorted[end]+1 {
			end++
		}
		if end > index+1 {
			parts = append(parts, fmt.Sprintf("%d a %d", sorted[index], sorted[end]))
		} else {
			parts = append(parts, fmt.Sprint(sorted[index]))
			if end == index+1 {
				parts = append(parts, fmt.Sprint(sorted[end]))
			}
		}
		index = end + 1
	}
	switch len(parts) {
	case 0:
		return ""
	case 1:
		return parts[0]
	}
	return strings.Join(parts[:len(parts)-1], ", ") + " y " + parts[len(parts)-1]
}

func PluralSlides(positions []int) string {
	if len(positions) == 1 {
		return "la diapositiva " + SlideRange(positions)
	}
	return "las diapositivas " + SlideRange(positions)
}

func ValidateSuggestions(items []string) ([]string, error) {
	if len(items) > SuggestionMaxCount {
		items = items[:SuggestionMaxCount]
	}
	cleaned := make([]string, 0, len(items))
	for _, item := range items {
		item = truncateRunes(singleSpaced(item), SuggestionMaxLength)
		if item != "" {
			cleaned = append(cleaned, item)
		}
	}
	return cleaned, nil
}

func ValidateOutline(outline Outline) error {
	count := len(outline.Slides)
	if count < MinSlides || count > MaxSlides {
		return invalid(fmt.Sprintf("El esquema tiene %d diapositivas; debe tener de 1 a 40.", count))
	}
	if outline.Title == "" || textLength(outline.Title) > PresentationTitleMaxLength {
		return invalid("El título del esquema debe tener de 1 a 120 caracteres.")
	}
	for index, slide := range outline.Slides {
		if !slide.Layout.Valid() {
			return invalid(fmt.Sprintf("El diseño «%s» de la diapositiva %d del esquema no existe.", slide.Layout, index+1))
		}
		if slide.Title == "" || textLength(slide.Title) > TitleMaxLength {
			return invalid(fmt.Sprintf("El título de la diapositiva %d del esquema debe tener de 1 a 80 caracteres.", index+1))
		}
	}
	return nil
}

func CheckSelection(slides []Slide, selection Selection) error {
	for _, slide := range slides {
		if slide.ID != selection.SlideID {
			continue
		}
		if selection.ElementID == nil {
			return nil
		}
		for _, element := range slide.Content.Elements {
			if element.ID == *selection.ElementID {
				return nil
			}
		}
		return ErrElementNotFound
	}
	return ErrSlideNotFound
}
