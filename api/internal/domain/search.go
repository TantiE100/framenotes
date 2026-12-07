package domain

import (
	"strings"
	"unicode"
	"unicode/utf16"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

const (
	SearchQueryMinLength = 2
	SearchQueryMaxLength = 100
	SearchPageSize       = 30
	SearchExcerptLength  = 240
)

var (
	ErrSearchQueryTooShort = invalid("Escribe al menos 2 letras para buscar.").WithField("q")
	ErrSearchQueryTooLong  = invalid("La búsqueda puede tener hasta 100 caracteres.").WithField("q")
	ErrCursorInvalid       = invalid("La página que pediste no es válida.").WithField("before")
)

type SearchKind string

const (
	SearchKindSpeech SearchKind = "speech"
	SearchKindScreen SearchKind = "screen"
)

type Highlight struct {
	Start int
	End   int
}

type SearchHit struct {
	Kind       SearchKind
	MeetingID  int64
	SegmentID  int64
	SceneID    int64
	SpeakerID  int64
	AtMs       int64
	Text       string
	Highlights []Highlight
}

var foldTransformer = transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)

func foldRune(r rune) string {
	folded, _, err := transform.String(foldTransformer, string(unicode.ToLower(r)))
	if err != nil {
		return string(unicode.ToLower(r))
	}
	return strings.ToLower(folded)
}

func Fold(text string) string {
	var builder strings.Builder
	for _, r := range text {
		builder.WriteString(foldRune(r))
	}
	return builder.String()
}

func NormalizeQuery(query string) (string, error) {
	cleaned := singleSpaced(query)
	switch {
	case textLength(cleaned) < SearchQueryMinLength:
		return "", ErrSearchQueryTooShort
	case textLength(cleaned) > SearchQueryMaxLength:
		return "", ErrSearchQueryTooLong
	}
	return cleaned, nil
}

type foldedText struct {
	runes  []rune
	origin []int
}

func foldWithOrigin(text string) foldedText {
	var folded foldedText
	for index, r := range []rune(text) {
		for _, piece := range foldRune(r) {
			folded.runes = append(folded.runes, piece)
			folded.origin = append(folded.origin, index)
		}
	}
	return folded
}

func runeMatches(haystack []rune, needle []rune) []int {
	var starts []int
	for index := 0; index+len(needle) <= len(haystack); {
		if slicesEqual(haystack[index:index+len(needle)], needle) {
			starts = append(starts, index)
			index += len(needle)
			continue
		}
		index++
	}
	return starts
}

func slicesEqual(a, b []rune) bool {
	for index := range a {
		if a[index] != b[index] {
			return false
		}
	}
	return true
}

func utf16Offsets(text string) []int {
	offsets := make([]int, 0, len(text)+1)
	position := 0
	for _, r := range text {
		offsets = append(offsets, position)
		position += len(utf16.Encode([]rune{r}))
	}
	return append(offsets, position)
}

func FindHighlights(text, query string) []Highlight {
	needle := []rune(Fold(singleSpaced(query)))
	if len(needle) == 0 {
		return nil
	}
	folded := foldWithOrigin(text)
	offsets := utf16Offsets(text)
	characters := []rune(text)
	var highlights []Highlight
	for _, start := range runeMatches(folded.runes, needle) {
		first := folded.origin[start]
		last := folded.origin[start+len(needle)-1]
		for last+1 < len(characters) && unicode.Is(unicode.Mn, characters[last+1]) {
			last++
		}
		highlights = append(highlights, Highlight{Start: offsets[first], End: offsets[last+1]})
	}
	return highlights
}

func Excerpt(text, query string, limit int) (string, []Highlight) {
	characters := []rune(text)
	if len(characters) <= limit {
		return text, FindHighlights(text, query)
	}
	folded := foldWithOrigin(text)
	needle := []rune(Fold(singleSpaced(query)))
	matches := runeMatches(folded.runes, needle)
	first := 0
	if len(matches) > 0 {
		first = folded.origin[matches[0]]
	}
	from := max(0, first-limit/4)
	to := min(len(characters), from+limit)
	from = max(0, to-limit)
	excerpt := string(characters[from:to])
	return excerpt, FindHighlights(excerpt, query)
}

type SearchRow struct {
	Kind      SearchKind
	Meeting   MeetingRef
	SegmentID int64
	SceneID   int64
	SpeakerID int64
	AtMs      int64
	Text      string
}

type PassageHit struct {
	MeetingID int64
	SegmentID int64
	SceneID   int64
}

func BuildHit(row SearchRow, query string) SearchHit {
	hit := SearchHit{Kind: row.Kind, MeetingID: row.Meeting.ID, SegmentID: row.SegmentID, SceneID: row.SceneID, SpeakerID: row.SpeakerID, AtMs: row.AtMs}
	if row.Kind == SearchKindScreen {
		hit.Text, hit.Highlights = Excerpt(singleSpaced(row.Text), query, SearchExcerptLength)
	} else {
		hit.Text, hit.Highlights = row.Text, FindHighlights(row.Text, query)
	}
	hit.Highlights = highlightsOrWhole(hit.Text, hit.Highlights)
	return hit
}

func highlightsOrWhole(text string, highlights []Highlight) []Highlight {
	if len(highlights) > 0 {
		return highlights
	}
	return []Highlight{{Start: 0, End: len(utf16.Encode([]rune(text)))}}
}
