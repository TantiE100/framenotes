package domain_test

import (
	"strings"
	"testing"

	"framenotes/api/internal/domain"
)

func TestUsageCost(t *testing.T) {
	usage := domain.Usage{Input: 1_000_000, Output: 1_000_000, CacheWrite: 1_000_000, CacheRead: 1_000_000}
	if usage.Cost() != 29.2 {
		t.Fatalf("%v", usage.Cost())
	}
	if sum := usage.Add(usage); sum.Input != 2_000_000 || sum.CacheRead != 2_000_000 {
		t.Fatal("add")
	}
	if domain.UserMessageID(3) != 5 || domain.AssistantMessageID(3) != 6 {
		t.Fatal("message ids")
	}
}

func TestSelectionDescribe(t *testing.T) {
	slide := baseSlide()
	slide.Position = 4
	kinds := map[domain.ElementType]string{
		domain.ElementChart: "el gráfico", domain.ElementTitle: "el título", domain.ElementBullets: "las viñetas", domain.ElementStat: "la cifra destacada",
		domain.ElementTable: "la tabla", domain.ElementQuote: "la cita", domain.ElementImage: "la imagen", domain.ElementIcon: "el ícono", domain.ElementText: "el texto",
	}
	for kind, name := range kinds {
		current := domain.NewSlide(domain.LayoutTitleText, domain.Content{Elements: []domain.Element{{ID: "x", Type: kind}}})
		current.Position = 4
		id := "x"
		if text := (domain.Selection{SlideID: 1, ElementID: &id}).Describe(&current); !strings.HasPrefix(text, name) || !strings.Contains(text, "4") {
			t.Errorf("%s: %s", kind, text)
		}
	}
	missing := "zz"
	if !strings.HasPrefix((domain.Selection{ElementID: &missing}).Describe(&slide), "elemento") || !strings.HasPrefix((domain.Selection{ElementID: &missing}).Describe(nil), "elemento") {
		t.Fatal("unknown element")
	}
	if (domain.Selection{}).Describe(nil) != "la diapositiva 0" || (domain.Selection{}).Describe(&slide) != "la diapositiva 4" {
		t.Fatal("slide only")
	}
}

func TestRunRules(t *testing.T) {
	rules := domain.NewRunRules(domain.RunGenerate, false, []int64{1, 2, 3, 4, 5})
	if rules.CheckTool(domain.ToolSetOutline) != nil {
		t.Fatal("first outline")
	}
	rules.OutlineSet = true
	if rules.CheckTool(domain.ToolSetOutline) == nil {
		t.Fatal("repeated outline")
	}
	chat := domain.NewRunRules(domain.RunChat, false, []int64{1, 2, 3, 4, 5})
	if chat.CheckTool(domain.ToolSetOutline) == nil {
		t.Fatal("outline in chat")
	}
	chat.Proposed, chat.AskedConfirm = true, true
	if chat.CheckTool(domain.ToolProposePreference) == nil || chat.CheckTool(domain.ToolAskConfirmation) == nil || chat.CheckTool(domain.ToolCreateSlide) != nil {
		t.Fatal("twice")
	}
	if chat.CheckChange([]int64{1, 2, 3}) != nil {
		t.Fatal("three are free")
	}
	chat.NoteChange([]int64{1, 2, 3, 99})
	if chat.CheckChange([]int64{1, 2}) != nil || chat.CheckChange([]int64{4}) == nil {
		t.Fatal("limit")
	}
	if rules.CheckChange([]int64{1, 2, 3, 4, 5}) != nil || domain.NewRunRules(domain.RunChat, true, []int64{1, 2, 3, 4, 5}).CheckChange([]int64{1, 2, 3, 4, 5}) != nil {
		t.Fatal("generation and confirmed")
	}
}

func TestSlideRangeAndPlural(t *testing.T) {
	cases := map[string][]int{"": nil, "3": {3}, "1 y 2": {2, 1}, "1 a 3": {1, 2, 3}, "1, 3 y 5": {5, 1, 3}, "1 a 3 y 6": {1, 2, 3, 6}, "2, 4 y 5": {2, 4, 5}}
	for want, positions := range cases {
		if got := domain.SlideRange(positions); got != want {
			t.Errorf("%v: %q want %q", positions, got, want)
		}
	}
	if domain.PluralSlides([]int{2}) != "la diapositiva 2" || domain.PluralSlides([]int{2, 3}) != "las diapositivas 2 y 3" {
		t.Fatal("plural")
	}
}

func TestSuggestionsAndOutline(t *testing.T) {
	many := make([]string, 10)
	for index := range many {
		many[index] = "  idea   de prueba "
	}
	many[1] = "   "
	cleaned, err := domain.ValidateSuggestions(many)
	if err != nil || len(cleaned) == 0 || cleaned[0] != "idea de prueba" || len(cleaned) > domain.SuggestionMaxCount {
		t.Fatalf("%v %v", cleaned, err)
	}
	good := domain.Outline{Title: "T", Slides: []domain.OutlineSlide{{Title: "a", Layout: domain.LayoutCover}}}
	if domain.ValidateOutline(good) != nil {
		t.Fatal("good")
	}
	bad := []domain.Outline{
		{Title: "T"},
		{Slides: good.Slides},
		{Title: strings.Repeat("t", 200), Slides: good.Slides},
		{Title: "T", Slides: []domain.OutlineSlide{{Title: "a", Layout: "x"}}},
		{Title: "T", Slides: []domain.OutlineSlide{{Title: "", Layout: domain.LayoutCover}}},
	}
	for index, outline := range bad {
		if domain.ValidateOutline(outline) == nil {
			t.Errorf("%d", index)
		}
	}
}

func TestCheckSelection(t *testing.T) {
	slides := numbered(1)
	slides[0] = baseSlide()
	slides[0].ID = 1
	title, missing := "e1", "zz"
	if domain.CheckSelection(slides, domain.Selection{SlideID: 1}) != nil || domain.CheckSelection(slides, domain.Selection{SlideID: 1, ElementID: &title}) != nil {
		t.Fatal("valid")
	}
	if domain.CheckSelection(slides, domain.Selection{SlideID: 1, ElementID: &missing}) == nil || domain.CheckSelection(slides, domain.Selection{SlideID: 5}) == nil {
		t.Fatal("invalid")
	}
}
