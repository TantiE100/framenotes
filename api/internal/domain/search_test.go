package domain

import (
	"reflect"
	"strings"
	"testing"
)

func TestFold(t *testing.T) {
	cases := map[string]string{"CAMPAÑA": "campana", "Diseñ": "disen", "región": "region", "Ünïcode": "unicode", "plain": "plain", "": "", "ß": "ß"}
	for in, want := range cases {
		if got := Fold(in); got != want {
			t.Errorf("%q: expected %q, got %q", in, want, got)
		}
	}
	if Fold("café") != "cafe" {
		t.Fatal("a decomposed accent folds too")
	}
}

func TestNormalizeQuery(t *testing.T) {
	if got, err := NormalizeQuery("  ventas   norte "); err != nil || got != "ventas norte" {
		t.Fatalf("%q %v", got, err)
	}
	if _, err := NormalizeQuery("a"); err != ErrSearchQueryTooShort {
		t.Fatal("one letter")
	}
	if _, err := NormalizeQuery(" a "); err != ErrSearchQueryTooShort {
		t.Fatal("one letter with spaces")
	}
	if _, err := NormalizeQuery("ab"); err != nil {
		t.Fatal("two letters fit")
	}
	if _, err := NormalizeQuery(strings.Repeat("a", 100)); err != nil {
		t.Fatal("100 fit")
	}
	if _, err := NormalizeQuery(strings.Repeat("a", 101)); err != ErrSearchQueryTooLong {
		t.Fatal("101 do not fit")
	}
}

func TestFindHighlights(t *testing.T) {
	cases := []struct {
		text, query string
		want        []Highlight
	}{
		{"Como ven en pantalla, las ventas crecieron.", "PANTALLA", []Highlight{{12, 20}}},
		{"La campaña de la campana", "campana", []Highlight{{3, 10}, {17, 24}}},
		{"Región norte, region sur", "region", []Highlight{{0, 6}, {14, 20}}},
		{"aaaa", "aa", []Highlight{{0, 2}, {2, 4}}},
		{"nada por aquí", "xyz", nil},
		{"algo", "", nil},
		{"😀 ventas", "ventas", []Highlight{{3, 9}}},
		{"café con leche", "café", []Highlight{{0, 5}}},
	}
	for _, c := range cases {
		if got := FindHighlights(c.text, c.query); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q in %q: expected %v, got %v", c.query, c.text, c.want, got)
		}
	}
}

func TestExcerpt(t *testing.T) {
	short, highlights := Excerpt("Ventas +12 por ciento", "ventas", 240)
	if short != "Ventas +12 por ciento" || len(highlights) != 1 {
		t.Fatalf("%q %v", short, highlights)
	}
	long := strings.Repeat("relleno ", 60) + "cifra clave " + strings.Repeat("final ", 60)
	excerpt, highlights := Excerpt(long, "CIFRA", 240)
	if len([]rune(excerpt)) != 240 || len(highlights) != 1 || excerpt[highlights[0].Start:highlights[0].End] != "cifra" {
		t.Fatalf("%d %v %q", len([]rune(excerpt)), highlights, excerpt)
	}
	start, _ := Excerpt(strings.Repeat("x", 500)+"y", "xx", 240)
	if len([]rune(start)) != 240 {
		t.Fatal("a match at the start")
	}
	end, _ := Excerpt(strings.Repeat("x", 500)+"fin", "fin", 240)
	if !strings.HasSuffix(end, "fin") || len([]rune(end)) != 240 {
		t.Fatal("a match at the end keeps the full length")
	}
	none, highlights := Excerpt(strings.Repeat("x", 500), "zzz", 240)
	if len([]rune(none)) != 240 || highlights != nil {
		t.Fatal("no match takes the start")
	}
}

func TestBuildHit(t *testing.T) {
	speech := BuildHit(SearchRow{Kind: SearchKindSpeech, Meeting: MeetingRef{ID: 7}, SegmentID: 303, SpeakerID: 21, AtMs: 13807, Text: "Como ven en pantalla"}, "pantalla")
	if speech.Kind != SearchKindSpeech || speech.SegmentID != 303 || speech.MeetingID != 7 || speech.Text != "Como ven en pantalla" || speech.Highlights[0] != (Highlight{12, 20}) {
		t.Fatalf("%+v", speech)
	}
	screen := BuildHit(SearchRow{Kind: SearchKindScreen, Meeting: MeetingRef{ID: 7}, SceneID: 31, AtMs: 15000, Text: "Ventas +12\n por ciento"}, "ventas")
	if screen.Text != "Ventas +12 por ciento" || screen.SceneID != 31 || screen.Highlights[0] != (Highlight{0, 6}) {
		t.Fatalf("%+v", screen)
	}
	unmatched := BuildHit(SearchRow{Kind: SearchKindSpeech, Text: "otra cosa"}, "zzz")
	if len(unmatched.Highlights) != 1 || unmatched.Highlights[0] != (Highlight{0, 9}) {
		t.Fatalf("a hit the folding did not find still highlights something: %+v", unmatched)
	}
}
