package domain

import (
	"slices"
	"strings"
	"time"
	"unicode"
)

const (
	VoiceMarginMs         int64 = 300
	SegmentPauseMs        int64 = 2000
	SegmentSentenceFromMs int64 = 20000
	SegmentMaxMs          int64 = 40000
	SegmentTextMaxLength        = 2000
)

var (
	ErrSegmentNotFound      = notFound("No encontramos este fragmento.").WithCode("segment_not_found")
	ErrSegmentTextRequired  = invalid("El texto no puede estar vacío.").WithField("text")
	ErrSegmentTextTooLong   = invalid("El texto puede tener hasta 2000 caracteres.").WithField("text")
	ErrSegmentTextMalformed = invalid("El texto tiene caracteres que no se pueden usar.").WithField("text")
	ErrSegmentEditEmpty     = invalid("Envía el texto o el hablante del fragmento.")
)

type Word struct {
	Text    string
	StartMs int64
	EndMs   int64
}

type SpeechTurn struct {
	StartMs int64
	EndMs   int64
	Group   int
}

type Segment struct {
	ID        int64
	MeetingID int64
	SpeakerID int64
	StartMs   int64
	EndMs     int64
	Text      string
	Words     []Word
	EditedAt  *time.Time
}

type SegmentDraft struct {
	Number int
	Words  []Word
}

type SegmentEdit struct {
	Text      *string
	SpeakerID *int64
}

func (e SegmentEdit) Empty() bool {
	return e.Text == nil && e.SpeakerID == nil
}

func JoinWords(words []Word) string {
	parts := make([]string, len(words))
	for index, word := range words {
		parts[index] = word.Text
	}
	return strings.Join(parts, " ")
}

func (d SegmentDraft) StartMs() int64 {
	return d.Words[0].StartMs
}

func (d SegmentDraft) EndMs() int64 {
	return d.Words[len(d.Words)-1].EndMs
}

func (d SegmentDraft) Text() string {
	return JoinWords(d.Words)
}

func clampWord(word Word, durationMs int64) (Word, bool) {
	text := singleSpaced(word.Text)
	if text == "" || word.StartMs >= durationMs {
		return Word{}, false
	}
	start := max(word.StartMs, 0)
	end := max(word.EndMs, start+1)
	end = min(end, durationMs)
	if end <= start {
		return Word{}, false
	}
	return Word{Text: text, StartMs: start, EndMs: end}, true
}

func overlap(startA, endA, startB, endB int64) int64 {
	return max(0, min(endA, endB)-max(startA, startB))
}

func turnDistance(turn SpeechTurn, center int64) int64 {
	switch {
	case center < turn.StartMs:
		return turn.StartMs - center
	case center > turn.EndMs:
		return center - turn.EndMs
	}
	return 0
}

func groupOf(word Word, turns []SpeechTurn) (int, bool) {
	center := (word.StartMs + word.EndMs) / 2
	best, bestOverlap, found := 0, int64(-1), false
	nearest, nearestDistance := 0, VoiceMarginMs+1
	for _, turn := range turns {
		distance := turnDistance(turn, center)
		if distance <= VoiceMarginMs {
			found = true
		}
		if distance < nearestDistance {
			nearest, nearestDistance = turn.Group, distance
		}
		if shared := overlap(word.StartMs, word.EndMs, turn.StartMs, turn.EndMs); shared > bestOverlap && shared > 0 {
			best, bestOverlap = turn.Group, shared
		}
	}
	if !found {
		return 0, false
	}
	if bestOverlap > 0 {
		return best, true
	}
	return nearest, true
}

func endsSentence(text string) bool {
	trimmed := strings.TrimRightFunc(text, func(r rune) bool {
		return unicode.IsSpace(r) || strings.ContainsRune("\"')]»”’", r)
	})
	return strings.HasSuffix(trimmed, ".") || strings.HasSuffix(trimmed, "?") || strings.HasSuffix(trimmed, "!") || strings.HasSuffix(trimmed, "…")
}

func startsNewSegment(current []Word, previousGroup, group int, word Word) bool {
	if len(current) == 0 {
		return false
	}
	last := current[len(current)-1]
	first := current[0]
	switch {
	case previousGroup != group:
		return true
	case word.StartMs-last.EndMs >= SegmentPauseMs:
		return true
	case last.EndMs-first.StartMs >= SegmentSentenceFromMs && endsSentence(last.Text):
		return true
	case word.EndMs-first.StartMs > SegmentMaxMs:
		return true
	}
	return false
}

func BuildSegments(words []Word, turns []SpeechTurn, durationMs int64) []SegmentDraft {
	ordered := slices.Clone(turns)
	slices.SortFunc(ordered, func(a, b SpeechTurn) int { return int(a.StartMs - b.StartMs) })
	numbers := map[int]int{}
	var drafts []SegmentDraft
	var current []Word
	currentGroup := 0
	flush := func() {
		if len(current) > 0 {
			drafts = append(drafts, SegmentDraft{Number: numbers[currentGroup], Words: current})
			current = nil
		}
	}
	for _, raw := range words {
		word, ok := clampWord(raw, durationMs)
		if !ok {
			continue
		}
		group, spoken := groupOf(word, ordered)
		if !spoken {
			continue
		}
		if _, known := numbers[group]; !known {
			numbers[group] = len(numbers) + 1
		}
		if startsNewSegment(current, currentGroup, group, word) {
			flush()
		}
		currentGroup = group
		current = append(current, word)
	}
	flush()
	return drafts
}

func NormalizeSegmentText(text string) (string, error) {
	cleaned := singleSpaced(text)
	switch {
	case hasControl(cleaned):
		return "", ErrSegmentTextMalformed
	case cleaned == "":
		return "", ErrSegmentTextRequired
	case textLength(cleaned) > SegmentTextMaxLength:
		return "", ErrSegmentTextTooLong
	}
	return cleaned, nil
}

func wordKey(text string) string {
	stripped := strings.TrimFunc(text, func(r rune) bool { return unicode.IsPunct(r) || unicode.IsSymbol(r) })
	if stripped == "" {
		return text
	}
	return Fold(stripped)
}

func matchedPairs(old []Word, tokens []string) [][2]int {
	rows, columns := len(old), len(tokens)
	table := make([][]int, rows+1)
	for row := range table {
		table[row] = make([]int, columns+1)
	}
	for row := rows - 1; row >= 0; row-- {
		for column := columns - 1; column >= 0; column-- {
			if wordKey(old[row].Text) == wordKey(tokens[column]) {
				table[row][column] = table[row+1][column+1] + 1
			} else {
				table[row][column] = max(table[row+1][column], table[row][column+1])
			}
		}
	}
	var pairs [][2]int
	row, column := 0, 0
	for row < rows && column < columns {
		switch {
		case wordKey(old[row].Text) == wordKey(tokens[column]):
			pairs = append(pairs, [2]int{row, column})
			row++
			column++
		case table[row+1][column] >= table[row][column+1]:
			row++
		default:
			column++
		}
	}
	return pairs
}

func spread(tokens []string, startMs, endMs int64) []Word {
	total := 0
	for _, token := range tokens {
		total += textLength(token)
	}
	words := make([]Word, 0, len(tokens))
	span := max(endMs-startMs, 0)
	consumed := 0
	cursor := startMs
	for _, token := range tokens {
		consumed += textLength(token)
		next := startMs + span*int64(consumed)/int64(total)
		words = append(words, Word{Text: token, StartMs: cursor, EndMs: next})
		cursor = next
	}
	return words
}

func ReplaceWords(old []Word, text string) []Word {
	tokens := strings.Fields(text)
	pairs := matchedPairs(old, tokens)
	segmentStart, segmentEnd := old[0].StartMs, old[len(old)-1].EndMs
	result := make([]Word, 0, len(tokens))
	cursorToken := 0
	gapStart := segmentStart
	for _, pair := range pairs {
		if pair[1] > cursorToken {
			result = append(result, spread(tokens[cursorToken:pair[1]], gapStart, old[pair[0]].StartMs)...)
		}
		kept := old[pair[0]]
		kept.Text = tokens[pair[1]]
		result = append(result, kept)
		cursorToken = pair[1] + 1
		gapStart = kept.EndMs
	}
	if cursorToken < len(tokens) {
		result = append(result, spread(tokens[cursorToken:], gapStart, segmentEnd)...)
	}
	return result
}

func (s Segment) Correct(text string) (Segment, error) {
	normalized, err := NormalizeSegmentText(text)
	if err != nil {
		return Segment{}, err
	}
	corrected := s
	corrected.Words = ReplaceWords(s.Words, normalized)
	corrected.Text = JoinWords(corrected.Words)
	corrected.StartMs = corrected.Words[0].StartMs
	corrected.EndMs = corrected.Words[len(corrected.Words)-1].EndMs
	return corrected, nil
}

func (s Segment) WordAt(index int) (Word, bool) {
	if index < 0 || index >= len(s.Words) {
		return Word{}, false
	}
	return s.Words[index], true
}
