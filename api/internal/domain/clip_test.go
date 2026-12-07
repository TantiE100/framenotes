package domain

import (
	"strings"
	"testing"
)

func clipSegments() []Segment {
	return []Segment{
		{ID: 10, Words: []Word{w("Hola", 0, 1000), w("a", 1000, 1500), w("todos.", 1500, 6000)}},
		{ID: 11, Words: []Word{w("Seguimos", 7000, 8000), w("con", 8000, 9000), w("la", 9000, 9500), w("agenda", 9500, 20000)}},
		{ID: 12, Words: []Word{w("Final", 200000, 205000)}},
	}
}

func TestResolveClipRange(t *testing.T) {
	segments := clipSegments()
	cases := []struct {
		name       string
		start, end ClipBound
		want       error
		wantStart  int64
		wantEnd    int64
	}{
		{"inside a segment", ClipBound{10, 0}, ClipBound{10, 2}, nil, 0, 6000},
		{"across segments", ClipBound{10, 1}, ClipBound{11, 3}, nil, 1000, 20000},
		{"exactly five seconds", ClipBound{11, 0}, ClipBound{11, 0}, ErrClipTooShort, 0, 0},
		{"a single word of five seconds", ClipBound{12, 0}, ClipBound{12, 0}, nil, 200000, 205000},
		{"four seconds and 999 ms", ClipBound{10, 0}, ClipBound{10, 1}, ErrClipTooShort, 0, 0},
		{"unknown start segment", ClipBound{99, 0}, ClipBound{10, 2}, ErrClipStartInvalid, 0, 0},
		{"start word out of range", ClipBound{10, 3}, ClipBound{10, 2}, ErrClipStartInvalid, 0, 0},
		{"negative start word", ClipBound{10, -1}, ClipBound{10, 2}, ErrClipStartInvalid, 0, 0},
		{"unknown end segment", ClipBound{10, 0}, ClipBound{99, 0}, ErrClipEndInvalid, 0, 0},
		{"end word out of range", ClipBound{10, 0}, ClipBound{10, 9}, ErrClipEndInvalid, 0, 0},
		{"end before start in a segment", ClipBound{10, 2}, ClipBound{10, 0}, ErrClipOrder, 0, 0},
		{"end in an earlier segment", ClipBound{11, 0}, ClipBound{10, 0}, ErrClipOrder, 0, 0},
		{"three minutes plus one millisecond", ClipBound{10, 0}, ClipBound{12, 0}, ErrClipTooLong, 0, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := ResolveClipRange(segments, c.start, c.end)
			if err != c.want {
				t.Fatalf("expected %v, got %v", c.want, err)
			}
			if err == nil && (got.StartMs != c.wantStart || got.EndMs != c.wantEnd) {
				t.Fatalf("expected %d-%d, got %d-%d", c.wantStart, c.wantEnd, got.StartMs, got.EndMs)
			}
		})
	}
}

func TestResolveClipRangeMaximumFitsExactly(t *testing.T) {
	segments := []Segment{{ID: 1, Words: []Word{w("a", 1000, 2000), w("b", 180000, 181000)}}}
	if _, err := ResolveClipRange(segments, ClipBound{1, 0}, ClipBound{1, 1}); err != nil {
		t.Fatalf("exactly three minutes fits: %v", err)
	}
	segments[0].Words[1].EndMs = 181001
	if _, err := ResolveClipRange(segments, ClipBound{1, 0}, ClipBound{1, 1}); err != ErrClipTooLong {
		t.Fatal("one millisecond more does not")
	}
}

func TestWordsInRange(t *testing.T) {
	got := WordsInRange(clipSegments(), 1000, 20000)
	if len(got) != 6 || got[0].Text != "a" || got[len(got)-1].Text != "agenda" {
		t.Fatalf("%+v", got)
	}
}

func TestSubtitleCues(t *testing.T) {
	words := []Word{
		w("De", 1000, 1300), w("acuerdo.", 1300, 2000),
		w("Entonces", 2200, 2800), w("yo", 2800, 3000), w("me", 3000, 3100), w("encargo", 3100, 3800), w("de", 3800, 3900), w("preparar.", 3900, 4600),
		w("calendario", 9000, 9800),
	}
	cues := SubtitleCues(words, 1000, 12000)
	want := []Cue{
		{StartMs: 0, EndMs: 1200, Text: "De acuerdo."},
		{StartMs: 1200, EndMs: 2900, Text: "Entonces yo me encargo de"},
		{StartMs: 2900, EndMs: 4600, Text: "preparar."},
		{StartMs: 8000, EndMs: 9800, Text: "calendario"},
	}
	if len(cues) != len(want) {
		t.Fatalf("%+v", cues)
	}
	for index := range want {
		if want[index] != cues[index] {
			t.Errorf("cue %d: expected %+v, got %+v", index, want[index], cues[index])
		}
	}
	for _, cue := range cues {
		if textLength(cue.Text) > ClipCueMaxCharacters || cue.EndMs <= cue.StartMs {
			t.Errorf("bad cue %+v", cue)
		}
	}
	if len(SubtitleCues(nil, 0, 1000)) != 0 {
		t.Fatal("no words, no cues")
	}
}

func TestSubtitleCueLineBreaksAtThirtyTwoCharacters(t *testing.T) {
	exact := []Word{w(strings.Repeat("a", 16), 0, 100), w(strings.Repeat("b", 15), 100, 200)}
	if got := SubtitleCues(exact, 0, 1000); len(got) != 1 {
		t.Fatalf("32 characters fit on a line: %+v", got)
	}
	over := []Word{w(strings.Repeat("a", 16), 0, 100), w(strings.Repeat("b", 16), 100, 200)}
	if got := SubtitleCues(over, 0, 1000); len(got) != 2 {
		t.Fatalf("33 characters break: %+v", got)
	}
}

func TestClipHelpers(t *testing.T) {
	if got, err := NormalizeClipTitle("  Calendario  de la campaña "); err != nil || got != "Calendario de la campaña" {
		t.Fatalf("%q %v", got, err)
	}
	if _, err := NormalizeClipTitle(" "); err != ErrClipTitleRequired {
		t.Fatal("empty")
	}
	if _, err := NormalizeClipTitle(strings.Repeat("a", 120)); err != nil {
		t.Fatal("120 fit")
	}
	if _, err := NormalizeClipTitle(strings.Repeat("a", 121)); err != ErrClipTitleTooLong {
		t.Fatal("121 do not fit")
	}
	if (Clip{Status: ClipStatusReady}).EnsureReady() != nil || (Clip{Status: ClipStatusProcessing}).EnsureReady() != ErrClipNotReady || (Clip{Status: ClipStatusFailed}).EnsureReady() != ErrClipNotReady {
		t.Fatal("ensure ready")
	}
	if (Clip{}).Shared() || !(Clip{ShareToken: "x"}).Shared() {
		t.Fatal("shared")
	}
}
