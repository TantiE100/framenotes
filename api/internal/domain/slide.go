package domain

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"
)

type Layout string

const (
	LayoutCover      Layout = "cover"
	LayoutSection    Layout = "section"
	LayoutTitleText  Layout = "title_text"
	LayoutTwoColumns Layout = "two_columns"
	LayoutChart      Layout = "chart"
	LayoutStat       Layout = "stat"
	LayoutTable      Layout = "table"
	LayoutQuote      Layout = "quote"
	LayoutImage      Layout = "image"
	LayoutClosing    Layout = "closing"
)

var Layouts = []Layout{LayoutCover, LayoutSection, LayoutTitleText, LayoutTwoColumns, LayoutChart, LayoutStat, LayoutTable, LayoutQuote, LayoutImage, LayoutClosing}

func (l Layout) Valid() bool {
	return slices.Contains(Layouts, l)
}

type slotSpec struct {
	slot     Slot
	required bool
}

var layoutSlots = map[Layout][]slotSpec{
	LayoutCover:      {{SlotTitle, true}, {SlotSubtitle, false}, {SlotImage, false}},
	LayoutSection:    {{SlotTitle, true}, {SlotSubtitle, false}, {SlotIcon, false}},
	LayoutTitleText:  {{SlotTitle, true}, {SlotBody, true}, {SlotIcon, false}},
	LayoutTwoColumns: {{SlotTitle, true}, {SlotLeft, true}, {SlotRight, true}},
	LayoutChart:      {{SlotTitle, true}, {SlotChart, true}, {SlotCaption, false}},
	LayoutStat:       {{SlotTitle, true}, {SlotStat, true}, {SlotBody, false}},
	LayoutTable:      {{SlotTitle, true}, {SlotTable, true}, {SlotCaption, false}},
	LayoutQuote:      {{SlotQuote, true}, {SlotIcon, false}},
	LayoutImage:      {{SlotTitle, true}, {SlotImage, true}, {SlotCaption, false}},
	LayoutClosing:    {{SlotTitle, true}, {SlotSubtitle, false}, {SlotBody, false}},
}

var slotTypes = map[Slot][]ElementType{
	SlotTitle:    {ElementTitle},
	SlotSubtitle: {ElementText},
	SlotBody:     {ElementBullets, ElementText},
	SlotLeft:     {ElementBullets, ElementText, ElementChart, ElementStat, ElementImage},
	SlotRight:    {ElementBullets, ElementText, ElementChart, ElementStat, ElementImage},
	SlotChart:    {ElementChart},
	SlotStat:     {ElementStat},
	SlotTable:    {ElementTable},
	SlotQuote:    {ElementQuote},
	SlotImage:    {ElementImage},
	SlotIcon:     {ElementIcon},
	SlotCaption:  {ElementText},
}

func LayoutSlots(layout Layout) []Slot {
	var slots []Slot
	for _, spec := range layoutSlots[layout] {
		slots = append(slots, spec.slot)
	}
	return slots
}

func SlotAccepts(slot Slot, elementType ElementType) bool {
	return slices.Contains(slotTypes[slot], elementType)
}

type Figure struct {
	Text        string
	Value       *float64
	Explanation string
	Formula     *Formula
	Format      FigureFormat
	Status      FigureStatus
}

type Citation struct {
	ID         string
	SourceID   *int64
	SourceName string
	Page       *int
	Section    *string
	Quote      string
	Claim      string
}

type ReviewCode string

const (
	ReviewSourceRemoved  ReviewCode = "source_removed"
	ReviewDatasetRemoved ReviewCode = "dataset_removed"
	ReviewColumnMissing  ReviewCode = "column_missing"
	ReviewTextOverflow   ReviewCode = "text_overflow"
	ReviewPendingInfo    ReviewCode = "pending_info"
)

type Review struct {
	Code      ReviewCode
	Message   string
	ElementID string
}

type Content struct {
	Elements  []Element
	Figures   map[string]Figure
	Notes     string
	Citations []Citation
	Review    []Review
}

type Slide struct {
	ID        int64
	Position  int
	Layout    Layout
	Content   Content
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (c Content) Clone() Content {
	copied := c
	copied.Elements = slices.Clone(c.Elements)
	copied.Figures = make(map[string]Figure, len(c.Figures))
	for key, figure := range c.Figures {
		copied.Figures[key] = figure
	}
	copied.Citations = slices.Clone(c.Citations)
	copied.Review = slices.Clone(c.Review)
	return copied
}

func (s Slide) Clone() Slide {
	s.Content = s.Content.Clone()
	return s
}

func (c Content) Element(id string) (int, bool) {
	for index, element := range c.Elements {
		if element.ID == id {
			return index, true
		}
	}
	return -1, false
}

func (c Content) NextElementID() string {
	highest := 0
	for _, element := range c.Elements {
		var number int
		if _, err := fmt.Sscanf(element.ID, "e%d", &number); err == nil {
			highest = max(highest, number)
		}
	}
	return fmt.Sprintf("e%d", highest+1)
}

func (c Content) NextFigureKey() string {
	highest := 0
	for key := range c.Figures {
		var number int
		if _, err := fmt.Sscanf(key, "f%d", &number); err == nil {
			highest = max(highest, number)
		}
	}
	return fmt.Sprintf("f%d", highest+1)
}

func (c Content) NextCitationID() string {
	highest := 0
	for _, citation := range c.Citations {
		var number int
		if _, err := fmt.Sscanf(citation.ID, "c%d", &number); err == nil {
			highest = max(highest, number)
		}
	}
	return fmt.Sprintf("c%d", highest+1)
}

func (c Content) Title() string {
	for _, element := range c.Elements {
		if element.Type == ElementTitle {
			return element.Text
		}
	}
	for _, element := range c.Elements {
		if element.Type == ElementQuote {
			return element.Text
		}
	}
	return ""
}

func (c Content) PlainText() string {
	var parts []string
	for _, element := range c.Elements {
		for _, text := range element.Texts() {
			parts = append(parts, c.ResolveMarks(text))
		}
		if element.Type == ElementTable {
			parts = append(parts, element.Header...)
			for _, row := range element.Rows {
				parts = append(parts, row...)
			}
		}
	}
	return strings.Join(parts, " ")
}

func (c Content) ResolveMarks(text string) string {
	return markPattern.ReplaceAllStringFunc(text, func(mark string) string {
		key := mark[2 : len(mark)-2]
		if figure, found := c.Figures[key]; found {
			return figure.Text
		}
		return mark
	})
}

func NewSlide(layout Layout, content Content) Slide {
	if content.Figures == nil {
		content.Figures = map[string]Figure{}
	}
	return Slide{Layout: layout, Content: content}
}

func EmptyCover(title string) Slide {
	return NewSlide(LayoutCover, Content{Elements: []Element{{ID: "e1", Type: ElementTitle, Slot: SlotTitle, Text: title}}})
}

func (s Slide) ValidateStructure(strict bool) error {
	if !s.Layout.Valid() {
		return invalid("El diseño «" + string(s.Layout) + "» no existe. Los diseños son: " + layoutNames() + ".")
	}
	if len(s.Content.Elements) > MaxSlideElements {
		return invalid(fmt.Sprintf("La diapositiva tiene %d elementos; el máximo es %d.", len(s.Content.Elements), MaxSlideElements))
	}
	if textLength(s.Content.Notes) > MaxNotesLength {
		return invalid("Las notas del presentador pueden tener hasta 2000 caracteres.")
	}
	seenIDs := map[string]bool{}
	filled := map[Slot]bool{}
	allowed := map[Slot]bool{}
	for _, spec := range layoutSlots[s.Layout] {
		allowed[spec.slot] = true
	}
	for _, element := range s.Content.Elements {
		if element.ID == "" || seenIDs[element.ID] {
			return invalid("Los elementos necesitan ids distintos.")
		}
		seenIDs[element.ID] = true
		if !SlotAccepts(element.Slot, element.Type) {
			return invalid(fmt.Sprintf("El elemento %s no cabe en la ranura «%s».", element.Type, element.Slot))
		}
		if err := element.Validate(); err != nil {
			return err
		}
		if strict {
			if !allowed[element.Slot] {
				return invalid(fmt.Sprintf("El diseño %s no tiene la ranura «%s»; sus ranuras son: %s.", s.Layout, element.Slot, slotNames(s.Layout)))
			}
			if filled[element.Slot] {
				return invalid(fmt.Sprintf("La ranura «%s» tiene dos elementos.", element.Slot))
			}
		}
		filled[element.Slot] = true
	}
	if strict {
		for _, spec := range layoutSlots[s.Layout] {
			if spec.required && !filled[spec.slot] {
				return invalid(fmt.Sprintf("El diseño %s necesita un elemento en la ranura «%s».", s.Layout, spec.slot))
			}
		}
	}
	return nil
}

func layoutNames() string {
	names := make([]string, len(Layouts))
	for index, layout := range Layouts {
		names[index] = string(layout)
	}
	return strings.Join(names, ", ")
}

func slotNames(layout Layout) string {
	var names []string
	for _, spec := range layoutSlots[layout] {
		names = append(names, string(spec.slot))
	}
	return strings.Join(names, ", ")
}

func (s Slide) WithLayout(layout Layout) Slide {
	next := s.Clone()
	next.Layout = layout
	taken := map[Slot]bool{}
	moved := make([]Element, 0, len(next.Content.Elements))
	var pending []Element
	available := map[Slot]bool{}
	for _, spec := range layoutSlots[layout] {
		available[spec.slot] = true
	}
	for _, element := range next.Content.Elements {
		if available[element.Slot] && !taken[element.Slot] && SlotAccepts(element.Slot, element.Type) {
			taken[element.Slot] = true
			moved = append(moved, element)
			continue
		}
		pending = append(pending, element)
	}
	var orphans []Element
	for _, element := range pending {
		placed := false
		for _, spec := range layoutSlots[layout] {
			if !taken[spec.slot] && SlotAccepts(spec.slot, element.Type) {
				element.Slot = spec.slot
				taken[spec.slot] = true
				moved = append(moved, element)
				placed = true
				break
			}
		}
		if !placed {
			orphans = append(orphans, element)
		}
	}
	next.Content.Elements = append(moved, orphans...)
	return next
}

func (s Slide) HasElementIn(slot Slot) bool {
	for _, element := range s.Content.Elements {
		if element.Slot == slot {
			return true
		}
	}
	return false
}

func (s Slide) Summary() string {
	return s.Content.Title()
}

var overflowCapacity = map[Slot]int{
	SlotTitle: 70, SlotSubtitle: 140, SlotBody: 640, SlotLeft: 380, SlotRight: 380, SlotCaption: 150, SlotQuote: 280,
}

func (s Slide) DerivedReviews() []Review {
	var reviews []Review
	for _, element := range s.Content.Elements {
		length := 0
		for _, text := range element.Texts() {
			length += textLength(s.Content.ResolveMarks(text))
			if start := strings.Index(text, pendingMarker); start >= 0 {
				reviews = append(reviews, Review{Code: ReviewPendingInfo, Message: "Falta un dato: " + pendingText(text[start:]), ElementID: element.ID})
			}
		}
		if element.Type == ElementBullets {
			length += 12 * len(element.Items)
		}
		capacity := overflowCapacity[element.Slot]
		if s.Layout == LayoutCover || s.Layout == LayoutClosing || s.Layout == LayoutSection {
			capacity = overflowCapacity[element.Slot] * 4 / 5
		}
		if capacity > 0 && length > capacity && element.Type != ElementStat {
			reviews = append(reviews, Review{Code: ReviewTextOverflow, Message: "El texto no cabe en su caja aunque se reduzca; acórtalo.", ElementID: element.ID})
		}
	}
	return reviews
}

const pendingMarker = "[Pendiente:"

func pendingText(text string) string {
	end := strings.Index(text, "]")
	if end < 0 {
		return strings.TrimSpace(strings.TrimPrefix(text, pendingMarker))
	}
	return strings.TrimSpace(text[len(pendingMarker):end])
}

func (s Slide) Refresh() Slide {
	next := s.Clone()
	var kept []Review
	for _, review := range next.Content.Review {
		if review.Code != ReviewTextOverflow && review.Code != ReviewPendingInfo {
			kept = append(kept, review)
		}
	}
	next.Content.Review = append(kept, next.DerivedReviews()...)
	if next.Content.Review == nil {
		next.Content.Review = []Review{}
	}
	return next
}

func SameContent(a, b Content) bool {
	return reflect.DeepEqual(a, b)
}
