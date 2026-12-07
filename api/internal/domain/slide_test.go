package domain_test

import (
	"strings"
	"testing"

	"framenotes/api/internal/domain"
)

func ptr[T any](value T) *T { return &value }

func el(id string, kind domain.ElementType, slot domain.Slot) domain.Element {
	return domain.Element{ID: id, Type: kind, Slot: slot}
}

func titleEl(text string) domain.Element {
	element := el("e1", domain.ElementTitle, domain.SlotTitle)
	element.Text = text
	return element
}

func TestElementValidate(t *testing.T) {
	long := strings.Repeat("x", 500)
	query := &domain.DataQuery{}
	cases := []struct {
		name    string
		element domain.Element
		ok      bool
	}{
		{"title", domain.Element{Type: domain.ElementTitle, Text: "Hola"}, true},
		{"title empty", domain.Element{Type: domain.ElementTitle, Text: " "}, false},
		{"title long", domain.Element{Type: domain.ElementTitle, Text: long}, false},
		{"text", domain.Element{Type: domain.ElementText, Text: "a"}, true},
		{"caption long", domain.Element{Type: domain.ElementText, Slot: domain.SlotCaption, Text: strings.Repeat("x", 200)}, false},
		{"bullets", domain.Element{Type: domain.ElementBullets, Items: []string{"a"}}, true},
		{"bullets none", domain.Element{Type: domain.ElementBullets}, false},
		{"bullets heading", domain.Element{Type: domain.ElementBullets, Items: []string{"a"}, Heading: ptr(strings.Repeat("h", 70))}, false},
		{"bullets long item", domain.Element{Type: domain.ElementBullets, Items: []string{long}}, false},
		{"chart", domain.Element{Type: domain.ElementChart, ChartType: domain.ChartBar, Query: query}, true},
		{"chart type", domain.Element{Type: domain.ElementChart, ChartType: "x", Query: query}, false},
		{"chart unit", domain.Element{Type: domain.ElementChart, ChartType: domain.ChartBar, Query: query, Unit: ptr(strings.Repeat("u", 20))}, false},
		{"chart query", domain.Element{Type: domain.ElementChart, ChartType: domain.ChartBar}, false},
		{"stat", domain.Element{Type: domain.ElementStat, Figure: "f1", Label: "Total"}, true},
		{"stat figure", domain.Element{Type: domain.ElementStat, Label: "Total"}, false},
		{"stat label", domain.Element{Type: domain.ElementStat, Figure: "f1"}, false},
		{"stat comparison", domain.Element{Type: domain.ElementStat, Figure: "f1", Label: "x", Comparison: ptr(long)}, false},
		{"table query", domain.Element{Type: domain.ElementTable, Query: query}, true},
		{"table cells", domain.Element{Type: domain.ElementTable, Header: []string{"a"}, Rows: [][]string{{"1"}}}, true},
		{"table empty", domain.Element{Type: domain.ElementTable}, false},
		{"quote", domain.Element{Type: domain.ElementQuote, Text: "x", Author: ptr("y")}, true},
		{"quote author", domain.Element{Type: domain.ElementQuote, Text: "x", Author: ptr(long)}, false},
		{"quote empty", domain.Element{Type: domain.ElementQuote}, false},
		{"image", domain.Element{Type: domain.ElementImage, AssetID: 1, Alt: "logo"}, true},
		{"image asset", domain.Element{Type: domain.ElementImage, Alt: "logo"}, false},
		{"icon", domain.Element{Type: domain.ElementIcon, Name: "rocket"}, true},
		{"icon unknown", domain.Element{Type: domain.ElementIcon, Name: "nada"}, false},
		{"unknown type", domain.Element{Type: "nada"}, false},
	}
	for _, item := range cases {
		if err := item.element.Validate(); (err == nil) != item.ok {
			t.Errorf("%s: %v", item.name, err)
		}
	}
	if !domain.ValidIcon("rocket") || domain.ValidIcon("zzz") {
		t.Fatal("icons")
	}
}

func TestTableCells(t *testing.T) {
	long := strings.Repeat("x", 100)
	cases := []struct {
		header []string
		rows   [][]string
		ok     bool
	}{
		{[]string{"a"}, [][]string{{"1"}}, true},
		{make([]string, 9), [][]string{{"1"}}, false},
		{[]string{"a"}, nil, false},
		{[]string{long}, [][]string{{"1"}}, false},
		{[]string{"a"}, [][]string{{}}, false},
		{[]string{"a"}, [][]string{{long}}, false},
	}
	for index, item := range cases {
		if err := domain.ValidateTableCells(item.header, item.rows); (err == nil) != item.ok {
			t.Errorf("%d: %v", index, err)
		}
	}
}

func TestElementTextsAndMap(t *testing.T) {
	elements := []domain.Element{
		{Type: domain.ElementTitle, Text: "a"},
		{Type: domain.ElementBullets, Items: []string{"b", "c"}, Heading: ptr("h")},
		{Type: domain.ElementBullets, Items: []string{"b"}},
		{Type: domain.ElementStat, Label: "l", Comparison: ptr("c")},
		{Type: domain.ElementStat, Label: "l"},
		{Type: domain.ElementQuote, Text: "q"},
		{Type: domain.ElementIcon},
	}
	for _, element := range elements {
		before := element.Texts()
		element.MapTexts(func(text string) string { return text + "!" })
		after := element.Texts()
		if len(before) != len(after) {
			t.Fatal("length")
		}
		for index := range after {
			if after[index] != before[index]+"!" {
				t.Fatalf("%v %v", before, after)
			}
		}
	}
}

func baseSlide() domain.Slide {
	return domain.NewSlide(domain.LayoutTitleText, domain.Content{Elements: []domain.Element{
		titleEl("Titulo"),
		{ID: "e2", Type: domain.ElementBullets, Slot: domain.SlotBody, Items: []string{"a", "b"}},
		{ID: "e3", Type: domain.ElementQuote, Slot: domain.SlotQuote, Text: "cita"},
	}})
}

func TestApplyEdit(t *testing.T) {
	slide := baseSlide()
	tableSlide := domain.NewSlide(domain.LayoutTable, domain.Content{Elements: []domain.Element{titleEl("t"), {ID: "e2", Type: domain.ElementTable, Slot: domain.SlotTable, Header: []string{"a"}, Rows: [][]string{{"1"}}}}})
	queryTable := domain.NewSlide(domain.LayoutTable, domain.Content{Elements: []domain.Element{titleEl("t"), {ID: "e2", Type: domain.ElementTable, Slot: domain.SlotTable, Query: &domain.DataQuery{}}}})
	chartSlide := domain.NewSlide(domain.LayoutChart, domain.Content{Elements: []domain.Element{titleEl("t"), {ID: "e2", Type: domain.ElementChart, Slot: domain.SlotChart, ChartType: domain.ChartBar, Query: &domain.DataQuery{}}}})
	cases := []struct {
		name  string
		slide domain.Slide
		edit  domain.SlideEdit
		ok    bool
	}{
		{"text", slide, domain.SlideEdit{Op: domain.EditSetText, ElementID: "e1", Text: "Nuevo"}, true},
		{"text on bullets", slide, domain.SlideEdit{Op: domain.EditSetText, ElementID: "e2", Text: "x"}, false},
		{"text missing", slide, domain.SlideEdit{Op: domain.EditSetText, ElementID: "zz", Text: "x"}, false},
		{"text invalid", slide, domain.SlideEdit{Op: domain.EditSetText, ElementID: "e1", Text: ""}, false},
		{"items", slide, domain.SlideEdit{Op: domain.EditSetItems, ElementID: "e2", Items: []string{"z"}, Heading: ptr("H")}, true},
		{"items wrong", slide, domain.SlideEdit{Op: domain.EditSetItems, ElementID: "e1"}, false},
		{"quote", slide, domain.SlideEdit{Op: domain.EditSetQuote, ElementID: "e3", Text: "nueva", Author: ptr("yo")}, true},
		{"quote wrong", slide, domain.SlideEdit{Op: domain.EditSetQuote, ElementID: "e1"}, false},
		{"notes", slide, domain.SlideEdit{Op: domain.EditSetNotes, Notes: "n"}, true},
		{"layout", slide, domain.SlideEdit{Op: domain.EditSetLayout, Layout: domain.LayoutTwoColumns}, true},
		{"layout bad", slide, domain.SlideEdit{Op: domain.EditSetLayout, Layout: "x"}, false},
		{"chart", chartSlide, domain.SlideEdit{Op: domain.EditSetChart, ElementID: "e2", ChartType: domain.ChartLine, Query: &domain.DataQuery{}}, true},
		{"chart wrong", slide, domain.SlideEdit{Op: domain.EditSetChart, ElementID: "e1"}, false},
		{"table", tableSlide, domain.SlideEdit{Op: domain.EditSetTable, ElementID: "e2", Header: []string{"b"}, Rows: [][]string{{"2"}}}, true},
		{"table wrong", slide, domain.SlideEdit{Op: domain.EditSetTable, ElementID: "e1"}, false},
		{"table query", queryTable, domain.SlideEdit{Op: domain.EditSetTable, ElementID: "e2"}, false},
		{"remove", slide, domain.SlideEdit{Op: domain.EditRemove, ElementID: "e3"}, true},
		{"remove title", slide, domain.SlideEdit{Op: domain.EditRemove, ElementID: "e1"}, false},
		{"unknown", slide, domain.SlideEdit{Op: "x", ElementID: "e1"}, false},
	}
	for _, item := range cases {
		_, err := item.slide.ApplyEdit(item.edit)
		if (err == nil) != item.ok {
			t.Errorf("%s: %v", item.name, err)
		}
		if item.edit.Op.Valid() == (item.edit.Op == "x") {
			t.Errorf("%s: op valid", item.name)
		}
		if item.ok {
			if summary := domain.EditSummary([]domain.SlideEdit{item.edit}, item.slide, 2); !strings.Contains(summary, "2") {
				t.Errorf("%s: %s", item.name, summary)
			}
		}
	}
	if domain.EditSummary(nil, slide, 3) == "" || domain.EditSummary([]domain.SlideEdit{{Op: domain.EditSetText, ElementID: "e2"}}, slide, 1) == "" {
		t.Fatal("summary")
	}
}

func TestSetImage(t *testing.T) {
	cover := domain.EmptyCover("Portada")
	next, err := cover.ApplyEdit(domain.SlideEdit{Op: domain.EditSetImage, Slot: domain.SlotImage, AssetID: 4, Alt: "logo"})
	if err != nil || len(next.Content.Elements) != 2 {
		t.Fatalf("%v", err)
	}
	again, err := next.ApplyEdit(domain.SlideEdit{Op: domain.EditSetImage, Slot: domain.SlotImage, AssetID: 5, Alt: "otro"})
	if err != nil || len(again.Content.Elements) != 2 || again.Content.Elements[1].AssetID != 5 {
		t.Fatalf("%v", err)
	}
	if _, err := cover.ApplyEdit(domain.SlideEdit{Op: domain.EditSetImage, Slot: domain.SlotBody, AssetID: 4, Alt: "x"}); err == nil {
		t.Fatal("slot")
	}
	if _, err := cover.ApplyEdit(domain.SlideEdit{Op: domain.EditSetImage, Slot: domain.SlotImage, AssetID: 0, Alt: "x"}); err == nil {
		t.Fatal("asset")
	}
}

func TestSlideStructure(t *testing.T) {
	if err := baseSlide().ValidateStructure(false); err != nil {
		t.Fatal(err)
	}
	if err := baseSlide().ValidateStructure(true); err == nil {
		t.Fatal("quote slot is not in title_text")
	}
	build := func(layout domain.Layout, elements ...domain.Element) domain.Slide {
		return domain.NewSlide(layout, domain.Content{Elements: elements})
	}
	body := domain.Element{ID: "e2", Type: domain.ElementText, Slot: domain.SlotBody, Text: "x"}
	cases := []struct {
		name   string
		slide  domain.Slide
		strict bool
		ok     bool
	}{
		{"layout", build("x"), false, false},
		{"notes", domain.NewSlide(domain.LayoutCover, domain.Content{Notes: strings.Repeat("n", 3000)}), false, false},
		{"duplicate ids", build(domain.LayoutTitleText, titleEl("a"), titleEl("b")), false, false},
		{"slot type", build(domain.LayoutTitleText, domain.Element{ID: "e1", Type: domain.ElementTitle, Slot: domain.SlotBody, Text: "a"}), false, false},
		{"invalid element", build(domain.LayoutTitleText, titleEl("")), false, false},
		{"two in slot", build(domain.LayoutTitleText, titleEl("a"), domain.Element{ID: "e2", Type: domain.ElementTitle, Slot: domain.SlotTitle, Text: "b"}), true, false},
		{"missing required", build(domain.LayoutTitleText, titleEl("a")), true, false},
		{"complete", build(domain.LayoutTitleText, titleEl("a"), body), true, true},
	}
	many := make([]domain.Element, 40)
	cases = append(cases, struct {
		name   string
		slide  domain.Slide
		strict bool
		ok     bool
	}{"too many", build(domain.LayoutTitleText, many...), false, false})
	for _, item := range cases {
		if err := item.slide.ValidateStructure(item.strict); (err == nil) != item.ok {
			t.Errorf("%s: %v", item.name, err)
		}
	}
}

func TestWithLayout(t *testing.T) {
	slide := domain.NewSlide(domain.LayoutTwoColumns, domain.Content{Elements: []domain.Element{
		titleEl("t"),
		{ID: "e2", Type: domain.ElementBullets, Slot: domain.SlotLeft, Items: []string{"a"}},
		{ID: "e3", Type: domain.ElementText, Slot: domain.SlotRight, Text: "b"},
		{ID: "e4", Type: domain.ElementIcon, Slot: domain.SlotIcon, Name: "rocket"},
	}})
	next := slide.WithLayout(domain.LayoutTitleText)
	if next.Layout != domain.LayoutTitleText || len(next.Content.Elements) != 4 || next.Content.Elements[2].Slot != domain.SlotBody || next.Content.Elements[3].Slot != domain.SlotRight {
		t.Fatalf("%+v", next.Content.Elements)
	}
	if !next.HasElementIn(domain.SlotBody) || next.HasElementIn(domain.SlotChart) {
		t.Fatal("has element")
	}
	if len(domain.LayoutSlots(domain.LayoutCover)) != 3 || !domain.SlotAccepts(domain.SlotBody, domain.ElementText) || domain.SlotAccepts(domain.SlotTitle, domain.ElementText) {
		t.Fatal("slots")
	}
}

func TestContentHelpers(t *testing.T) {
	value := 5.0
	content := domain.Content{
		Elements:  []domain.Element{{ID: "e1", Type: domain.ElementQuote, Text: "Cita {{f1}} {{f9}}"}, {ID: "e7", Type: domain.ElementTable, Header: []string{"H"}, Rows: [][]string{{"c"}}}},
		Figures:   map[string]domain.Figure{"f1": {Text: "Bs 5", Value: &value}, "f4": {}},
		Citations: []domain.Citation{{ID: "c3"}},
	}
	if content.NextElementID() != "e8" || content.NextFigureKey() != "f5" || content.NextCitationID() != "c4" {
		t.Fatal("next ids")
	}
	if content.Title() != "Cita {{f1}} {{f9}}" || (domain.Content{}).Title() != "" {
		t.Fatal("title")
	}
	if content.ResolveMarks("{{f1}} {{f9}}") != "Bs 5 {{f9}}" {
		t.Fatal("marks")
	}
	if !strings.Contains(content.PlainText(), "Bs 5") || !strings.Contains(content.PlainText(), "H") {
		t.Fatal("plain")
	}
	if _, found := content.Element("zz"); found {
		t.Fatal("found")
	}
	content.PruneFigures()
	if len(content.Figures) != 1 {
		t.Fatalf("%v", content.Figures)
	}
	clone := content.Clone()
	clone.Figures["x"] = domain.Figure{}
	if len(content.Figures) != 1 || !domain.SameContent(content, content.Clone()) || domain.SameContent(content, clone) {
		t.Fatal("clone")
	}
	if baseSlide().Summary() != "Titulo" {
		t.Fatal("summary")
	}
}

func TestDerivedReviews(t *testing.T) {
	slide := domain.NewSlide(domain.LayoutTitleText, domain.Content{Elements: []domain.Element{
		{ID: "e1", Type: domain.ElementTitle, Slot: domain.SlotTitle, Text: strings.Repeat("largo ", 20)},
		{ID: "e2", Type: domain.ElementText, Slot: domain.SlotBody, Text: "Falta [Pendiente: el total] y más"},
		{ID: "e3", Type: domain.ElementText, Slot: domain.SlotCaption, Text: "Sin cierre [Pendiente: dato"},
	}})
	slide.Content.Review = []domain.Review{{Code: domain.ReviewSourceRemoved}, {Code: domain.ReviewTextOverflow}}
	reviews := slide.DerivedReviews()
	if len(reviews) != 3 {
		t.Fatalf("%v", reviews)
	}
	refreshed := slide.Refresh()
	if len(refreshed.Content.Review) != 4 || refreshed.Content.Review[0].Code != domain.ReviewSourceRemoved {
		t.Fatalf("%v", refreshed.Content.Review)
	}
	if domain.EmptyCover("t").Refresh().Content.Review == nil {
		t.Fatal("review nil")
	}
}
