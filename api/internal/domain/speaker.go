package domain

import (
	"fmt"
	"time"
)

const SpeakerNameMaxLength = 60

var (
	ErrSpeakerNotFound      = notFound("No encontramos este hablante.").WithCode("speaker_not_found")
	ErrSuggestionNotFound   = notFound("No encontramos esta sugerencia.").WithCode("suggestion_not_found")
	ErrSpeakerNameRequired  = invalid("Escribe un nombre para el hablante.").WithField("name")
	ErrSpeakerNameTooLong   = invalid("El nombre puede tener hasta 60 caracteres.").WithField("name")
	ErrSpeakerNameMalformed = invalid("El nombre tiene caracteres que no se pueden usar.").WithField("name")
)

type SuggestionStatus string

const (
	SuggestionStatusPending   SuggestionStatus = "pending"
	SuggestionStatusDismissed SuggestionStatus = "dismissed"
)

type Speaker struct {
	ID           int64
	MeetingID    int64
	Number       int
	Name         string
	SegmentCount int
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type SpeakerSuggestion struct {
	ID        int64
	SpeakerID int64
	SegmentID int64
	Name      string
	Status    SuggestionStatus
	AtMs      int64
}

func SpeakerLabel(name string, number int) string {
	if name != "" {
		return name
	}
	return fmt.Sprintf("Hablante %d", number)
}

func (s Speaker) Label() string {
	return SpeakerLabel(s.Name, s.Number)
}

func NormalizeSpeakerName(name string) (string, error) {
	cleaned := singleSpaced(name)
	switch {
	case cleaned == "":
		return "", ErrSpeakerNameRequired
	case hasControl(cleaned):
		return "", ErrSpeakerNameMalformed
	case textLength(cleaned) > SpeakerNameMaxLength:
		return "", ErrSpeakerNameTooLong
	}
	return cleaned, nil
}

func SpeakerLabels(speakers []Speaker) map[int64]string {
	labels := make(map[int64]string, len(speakers))
	for _, speaker := range speakers {
		labels[speaker.ID] = speaker.Label()
	}
	return labels
}

func NextSpeakerNumber(speakers []Speaker) int {
	next := 1
	for _, speaker := range speakers {
		next = max(next, speaker.Number+1)
	}
	return next
}
