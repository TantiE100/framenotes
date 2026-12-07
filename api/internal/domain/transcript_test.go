package domain

import (
	"reflect"
	"strings"
	"testing"
)

func w(text string, start, end int64) Word { return Word{Text: text, StartMs: start, EndMs: end} }

func TestBuildSegmentsFiltersVoiceAndAssignsSpeakers(t *testing.T) {
	turns := []SpeechTurn{{StartMs: 5000, EndMs: 8000, Group: 7}, {StartMs: 0, EndMs: 3000, Group: 3}}
	words := []Word{
		w("ruido", 3800, 4000),
		w("Hola", 100, 400),
		w("todos", 500, 900),
		w("Gracias", 5100, 5500),
		w("fuera", 20000, 20300),
	}
	got := BuildSegments(words, turns, 10000)
	if len(got) != 2 {
		t.Fatalf("expected two segments, got %+v", got)
	}
	if got[0].Number != 1 || got[0].Text() != "ruido Hola todos" && got[0].Text() != "Hola todos" {
		t.Fatalf("first segment %+v", got[0])
	}
	if got[1].Number != 2 || got[1].Text() != "Gracias" {
		t.Fatalf("second segment %+v", got[1])
	}
}

func TestBuildSegmentsVoiceMarginBoundaries(t *testing.T) {
	turns := []SpeechTurn{{StartMs: 1000, EndMs: 2000, Group: 0}}
	cases := []struct {
		name   string
		word   Word
		spoken bool
	}{
		{"center exactly margin before", w("a", 600, 800), true},
		{"center one ms beyond the margin before", w("a", 598, 800), false},
		{"center exactly margin after", w("a", 2200, 2400), true},
		{"center beyond the margin after", w("a", 2300, 2500), false},
		{"inside", w("a", 1200, 1500), true},
	}
	for _, c := range cases {
		got := BuildSegments([]Word{c.word}, turns, 10000)
		if (len(got) == 1) != c.spoken {
			t.Errorf("%s: spoken=%v, got %+v", c.name, c.spoken, got)
		}
	}
}

func TestBuildSegmentsPicksTheTurnWithMostOverlap(t *testing.T) {
	turns := []SpeechTurn{{StartMs: 0, EndMs: 1100, Group: 1}, {StartMs: 1000, EndMs: 3000, Group: 2}}
	got := BuildSegments([]Word{w("antes", 100, 500), w("hola", 900, 1900)}, turns, 5000)
	if len(got) != 2 || got[1].Number != 2 {
		t.Fatalf("expected the second group: %+v", got)
	}
	nearest := BuildSegments([]Word{w("hola", 3100, 3300)}, turns, 5000)
	if len(nearest) != 1 || nearest[0].Number != 1 {
		t.Fatalf("a word with no overlap goes to the nearest turn: %+v", nearest)
	}
}

func TestBuildSegmentsCutRules(t *testing.T) {
	turns := []SpeechTurn{{StartMs: 0, EndMs: 200000, Group: 0}}
	t.Run("pause of two seconds", func(t *testing.T) {
		words := []Word{w("uno", 0, 500), w("dos", 2500, 3000)}
		if got := BuildSegments(words, turns, 200000); len(got) != 2 {
			t.Fatalf("a gap of exactly 2 s cuts: %+v", got)
		}
		words = []Word{w("uno", 0, 500), w("dos", 2499, 3000)}
		if got := BuildSegments(words, turns, 200000); len(got) != 1 {
			t.Fatalf("a gap of 1999 ms does not cut: %+v", got)
		}
	})
	t.Run("sentence after twenty seconds", func(t *testing.T) {
		series := func(closing string, lastEnd int64) []Word {
			var words []Word
			for index := int64(0); index < 20; index++ {
				words = append(words, w("palabra", index*1000, index*1000+900))
			}
			words = append(words, w(closing, 19000, lastEnd), w("Dos", lastEnd+100, lastEnd+500))
			return words
		}
		if got := BuildSegments(series("fin.", 20000), turns, 200000); len(got) != 2 || got[1].Text() != "Dos" {
			t.Fatalf("cuts after the sentence that closes at 20 s: %+v", got)
		}
		if got := BuildSegments(series("fin.", 19999), turns, 200000); len(got) != 1 {
			t.Fatalf("19.999 s does not cut: %+v", got)
		}
		if got := BuildSegments(series("fin", 20000), turns, 200000); len(got) != 1 {
			t.Fatalf("no sentence end, no cut: %+v", got)
		}
	})
	t.Run("forced at forty seconds", func(t *testing.T) {
		var words []Word
		for index := int64(0); index < 50; index++ {
			words = append(words, w("palabra", index*1000, index*1000+900))
		}
		got := BuildSegments(words, turns, 200000)
		if len(got) != 2 || got[0].EndMs()-got[0].StartMs() > SegmentMaxMs {
			t.Fatalf("a segment never exceeds 40 s: %d segments", len(got))
		}
	})
	t.Run("speaker change", func(t *testing.T) {
		two := []SpeechTurn{{StartMs: 0, EndMs: 1000, Group: 1}, {StartMs: 1000, EndMs: 2000, Group: 2}}
		got := BuildSegments([]Word{w("a", 100, 500), w("b", 1100, 1500)}, two, 5000)
		if len(got) != 2 || got[0].Number != 1 || got[1].Number != 2 {
			t.Fatalf("%+v", got)
		}
	})
}

func TestBuildSegmentsClampsWords(t *testing.T) {
	turns := []SpeechTurn{{StartMs: 0, EndMs: 10000, Group: 0}}
	words := []Word{w(" ", 0, 100), w("negativa", -500, 300), w("cero", 400, 400), w("larga", 900, 12000), w("después", 10000, 10500)}
	got := BuildSegments(words, turns, 10000)
	if len(got) != 1 {
		t.Fatalf("%+v", got)
	}
	last := got[0].Words[len(got[0].Words)-1]
	if got[0].Words[0].StartMs != 0 || last.Text != "larga" || last.EndMs != 10000 {
		t.Fatalf("words %+v", got[0].Words)
	}
	if got[0].Words[1].EndMs <= got[0].Words[1].StartMs {
		t.Fatal("a word that does not last gets one millisecond")
	}
	if BuildSegments(nil, turns, 10000) != nil {
		t.Fatal("no words, no segments")
	}
}

func TestNormalizeSegmentText(t *testing.T) {
	if got, err := NormalizeSegmentText("  hola \n  mundo "); err != nil || got != "hola mundo" {
		t.Fatalf("%q %v", got, err)
	}
	if _, err := NormalizeSegmentText("   "); err != ErrSegmentTextRequired {
		t.Fatal("empty")
	}
	if _, err := NormalizeSegmentText("a\x00"); err != ErrSegmentTextMalformed {
		t.Fatal("control")
	}
	if _, err := NormalizeSegmentText(strings.Repeat("a", 2000)); err != nil {
		t.Fatal("2000 fit")
	}
	if _, err := NormalizeSegmentText(strings.Repeat("a", 2001)); err != ErrSegmentTextTooLong {
		t.Fatal("2001 do not fit")
	}
}

func TestReplaceWordsKeepsTheTimeOfWhatDidNotChange(t *testing.T) {
	old := []Word{w("Vamos", 1000, 1400), w("a", 1400, 1500), w("lanzar", 1500, 2000), w("la", 2000, 2100), w("versión", 2100, 2800), w("en", 2800, 2900), w("marzo.", 2900, 3500)}
	cases := []struct {
		name string
		text string
		want []Word
	}{
		{"same text", "Vamos a lanzar la versión en marzo.", old},
		{"case and punctuation do not matter for the match", "vamos a lanzar la versión en marzo", []Word{w("vamos", 1000, 1400), w("a", 1400, 1500), w("lanzar", 1500, 2000), w("la", 2000, 2100), w("versión", 2100, 2800), w("en", 2800, 2900), w("marzo", 2900, 3500)}},
		{"replace one word", "Vamos a lanzar la versión en abril.", []Word{w("Vamos", 1000, 1400), w("a", 1400, 1500), w("lanzar", 1500, 2000), w("la", 2000, 2100), w("versión", 2100, 2800), w("en", 2800, 2900), w("abril.", 2900, 3500)}},
		{"delete a word", "Vamos a lanzar versión en marzo.", []Word{w("Vamos", 1000, 1400), w("a", 1400, 1500), w("lanzar", 1500, 2000), w("versión", 2100, 2800), w("en", 2800, 2900), w("marzo.", 2900, 3500)}},
		{"insert two words in proportion to their length", "Vamos a lanzar la nueva versión en marzo.", []Word{w("Vamos", 1000, 1400), w("a", 1400, 1500), w("lanzar", 1500, 2000), w("la", 2000, 2100), w("nueva", 2100, 2100), w("versión", 2100, 2800), w("en", 2800, 2900), w("marzo.", 2900, 3500)}},
		{"insert at the start", "Entonces vamos a lanzar la versión en marzo.", append([]Word{w("Entonces", 1000, 1000)}, []Word{w("vamos", 1000, 1400), w("a", 1400, 1500), w("lanzar", 1500, 2000), w("la", 2000, 2100), w("versión", 2100, 2800), w("en", 2800, 2900), w("marzo.", 2900, 3500)}...)},
		{"append at the end", "Vamos a lanzar la versión en marzo. Gracias", append(append([]Word{}, old...), w("Gracias", 3500, 3500))},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := ReplaceWords(old, c.text); !reflect.DeepEqual(got, c.want) {
				t.Fatalf("expected %+v\ngot      %+v", c.want, got)
			}
		})
	}
}

func TestReplaceWordsSpreadsNewWordsOverTheGapTheyReplace(t *testing.T) {
	old := []Word{w("hola", 0, 1000), w("viejo", 1000, 2000), w("mundo", 2000, 3000)}
	got := ReplaceWords(old, "hola querido amigo mundo")
	want := []Word{w("hola", 0, 1000), w("querido", 1000, 1583), w("amigo", 1583, 2000), w("mundo", 2000, 3000)}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %+v got %+v", want, got)
	}
	whole := ReplaceWords(old, "totalmente distinto")
	if whole[0].StartMs != 0 || whole[len(whole)-1].EndMs != 3000 {
		t.Fatalf("a full rewrite spreads over the whole segment: %+v", whole)
	}
	punctuation := ReplaceWords([]Word{w("¿", 0, 100), w("qué?", 100, 500)}, "¿ qué?")
	if len(punctuation) != 2 || punctuation[0].StartMs != 0 {
		t.Fatalf("a word made only of punctuation matches itself: %+v", punctuation)
	}
}

func TestSegmentCorrect(t *testing.T) {
	segment := Segment{ID: 4, SpeakerID: 2, StartMs: 1000, EndMs: 3000, Text: "hola viejo", Words: []Word{w("hola", 1000, 1500), w("viejo", 1500, 3000)}}
	got, err := segment.Correct(" hola  querido ")
	if err != nil {
		t.Fatal(err)
	}
	if got.Text != "hola querido" || got.StartMs != 1000 || got.EndMs != 3000 || got.ID != 4 || got.SpeakerID != 2 {
		t.Fatalf("%+v", got)
	}
	if segment.Text != "hola viejo" {
		t.Fatal("the original is not modified")
	}
	if _, err := segment.Correct(""); err != ErrSegmentTextRequired {
		t.Fatal("empty text is rejected")
	}
	if _, ok := segment.WordAt(1); !ok {
		t.Fatal("word at 1")
	}
	if _, ok := segment.WordAt(2); ok {
		t.Fatal("word at 2")
	}
	if _, ok := segment.WordAt(-1); ok {
		t.Fatal("word at -1")
	}
	if !(SegmentEdit{}).Empty() || (SegmentEdit{Text: new(string)}).Empty() {
		t.Fatal("empty edit")
	}
	if JoinWords(segment.Words) != "hola viejo" {
		t.Fatal("join")
	}
}

func TestEndsSentence(t *testing.T) {
	for text, want := range map[string]bool{"fin.": true, "¿qué?": true, "ya!": true, "bien…": true, "dijo.\"": true, "hola": false, "a,": false} {
		if endsSentence(text) != want {
			t.Errorf("%q: expected %v", text, want)
		}
	}
}
