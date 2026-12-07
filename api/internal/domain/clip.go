package domain

import (
	"strings"
	"time"
)

const (
	ClipMinDurationMs    int64 = 5000
	ClipMaxDurationMs    int64 = 180000
	ClipTitleMaxLength         = 120
	ClipCueMaxCharacters       = 32
	ClipCueLingerMs      int64 = 1000
)

var (
	ErrClipNotFound      = notFound("No encontramos este clip.").WithCode("clip_not_found")
	ErrClipNotReady      = conflict("El clip todavía no está listo.").WithCode("clip_not_ready")
	ErrClipTitleRequired = invalid("Escribe un título para el clip.").WithField("title")
	ErrClipTitleTooLong  = invalid("El título puede tener hasta 120 caracteres.").WithField("title")
	ErrClipStartInvalid  = invalid("El inicio del clip no apunta a una palabra de la transcripción.").WithField("start")
	ErrClipEndInvalid    = invalid("El fin del clip no apunta a una palabra de la transcripción.").WithField("end")
	ErrClipOrder         = invalid("El fin del clip tiene que estar después del inicio.").WithField("end")
	ErrClipTooShort      = invalid("El clip debe durar al menos 5 segundos.").WithField("end")
	ErrClipTooLong       = invalid("El clip no puede durar más de 3 minutos.").WithField("end")
	ErrClipFailed        = conflict("El clip falló al generarse y solo se puede borrar.").WithCode("clip_not_ready")
)

type ClipStatus string

const (
	ClipStatusProcessing ClipStatus = "processing"
	ClipStatusReady      ClipStatus = "ready"
	ClipStatusFailed     ClipStatus = "failed"
)

type Clip struct {
	ID         int64
	MeetingID  int64
	Title      string
	StartMs    int64
	EndMs      int64
	Status     ClipStatus
	Failure    string
	ShareToken string
	CreatedAt  time.Time
	ReadyAt    *time.Time
}

type ClipDraft struct {
	MeetingID int64
	Title     string
	StartMs   int64
	EndMs     int64
}

type ClipBound struct {
	SegmentID int64
	Word      int
}

type Cue struct {
	StartMs int64
	EndMs   int64
	Text    string
}

type ClipRender struct {
	Source   string
	Target   string
	StartMs  int64
	EndMs    int64
	Cues     []Cue
	Width    int
	Height   int
	HasVideo bool
}

var (
	ErrClipRenderFailed = unavailable("No se pudo generar el clip.")
)

func NormalizeClipTitle(title string) (string, error) {
	cleaned := singleSpaced(title)
	switch {
	case cleaned == "" || hasControl(cleaned):
		return "", ErrClipTitleRequired
	case textLength(cleaned) > ClipTitleMaxLength:
		return "", ErrClipTitleTooLong
	}
	return cleaned, nil
}

func (c Clip) Shared() bool {
	return c.ShareToken != ""
}

func (c Clip) EnsureReady() error {
	if c.Status != ClipStatusReady {
		return ErrClipNotReady
	}
	return nil
}

func locateBound(segments []Segment, bound ClipBound) (int, Word, bool) {
	for index, segment := range segments {
		if segment.ID == bound.SegmentID {
			word, found := segment.WordAt(bound.Word)
			return index, word, found
		}
	}
	return 0, Word{}, false
}

func ResolveClipRange(segments []Segment, start, end ClipBound) (ClipDraft, error) {
	startSegment, startWord, found := locateBound(segments, start)
	if !found {
		return ClipDraft{}, ErrClipStartInvalid
	}
	endSegment, endWord, found := locateBound(segments, end)
	if !found {
		return ClipDraft{}, ErrClipEndInvalid
	}
	if endSegment < startSegment || (endSegment == startSegment && end.Word < start.Word) {
		return ClipDraft{}, ErrClipOrder
	}
	draft := ClipDraft{StartMs: startWord.StartMs, EndMs: endWord.EndMs}
	switch duration := draft.EndMs - draft.StartMs; {
	case duration < ClipMinDurationMs:
		return ClipDraft{}, ErrClipTooShort
	case duration > ClipMaxDurationMs:
		return ClipDraft{}, ErrClipTooLong
	}
	return draft, nil
}

func WordsInRange(segments []Segment, startMs, endMs int64) []Word {
	var words []Word
	for _, segment := range segments {
		for _, word := range segment.Words {
			if word.StartMs >= startMs && word.EndMs <= endMs {
				words = append(words, word)
			}
		}
	}
	return words
}

func SubtitleCues(words []Word, startMs, endMs int64) []Cue {
	var lines [][]Word
	var current []Word
	for _, word := range words {
		if len(current) > 0 && (textLength(JoinWords(append(append([]Word{}, current...), word))) > ClipCueMaxCharacters || endsSentence(current[len(current)-1].Text)) {
			lines = append(lines, current)
			current = nil
		}
		current = append(current, word)
	}
	if len(current) > 0 {
		lines = append(lines, current)
	}
	cues := make([]Cue, 0, len(lines))
	for index, line := range lines {
		cueStart := max(line[0].StartMs-startMs, 0)
		cueEnd := endMs - startMs
		if index+1 < len(lines) {
			cueEnd = lines[index+1][0].StartMs - startMs
		}
		cueEnd = min(cueEnd, line[len(line)-1].EndMs-startMs+ClipCueLingerMs)
		cues = append(cues, Cue{StartMs: cueStart, EndMs: max(cueEnd, cueStart+1), Text: strings.TrimSpace(JoinWords(line))})
	}
	return cues
}
