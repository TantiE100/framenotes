package review

import (
	"math"
	"net/http"
	"strings"

	"framenotes/internal/httpx"
	"framenotes/internal/messages"
)

const (
	maxTextLength   = 2000
	maxAuthorLength = 100
	maxStrokes      = 50
	maxPoints       = 2000
	maxColorLength  = 32
)

type newCommentBody struct {
	Frame   *float64 `json:"frame"`
	Text    string   `json:"text"`
	Author  string   `json:"author"`
	Role    string   `json:"role"`
	Strokes []Stroke `json:"strokes"`
}

type decisionBody struct {
	By string `json:"by"`
}

type resolvedBody struct {
	Resolved *bool `json:"resolved"`
}

func badRequest(message string) error {
	return httpx.NewError(http.StatusBadRequest, message)
}

func (b newCommentBody) validate(versionID string) (NewComment, error) {
	text := strings.TrimSpace(b.Text)
	author := strings.TrimSpace(b.Author)
	if text == "" || len([]rune(text)) > maxTextLength {
		return NewComment{}, badRequest(messages.InvalidText)
	}
	if b.Frame == nil || *b.Frame < 0 || *b.Frame != math.Trunc(*b.Frame) || *b.Frame > math.MaxInt32 {
		return NewComment{}, badRequest(messages.InvalidFrame)
	}
	if author == "" || len([]rune(author)) > maxAuthorLength {
		return NewComment{}, badRequest(messages.InvalidAuthor)
	}
	if b.Role != RoleClient && b.Role != RoleEditor {
		return NewComment{}, badRequest(messages.InvalidRole)
	}
	if !validStrokes(b.Strokes) {
		return NewComment{}, badRequest(messages.InvalidStrokes)
	}
	strokes := b.Strokes
	if strokes == nil {
		strokes = []Stroke{}
	}
	return NewComment{
		VersionID: versionID,
		Frame:     int(*b.Frame),
		Author:    author,
		Role:      b.Role,
		Text:      text,
		Strokes:   strokes,
	}, nil
}

func validStrokes(strokes []Stroke) bool {
	if len(strokes) > maxStrokes {
		return false
	}
	for _, s := range strokes {
		if s.Tool != "pen" && s.Tool != "arrow" && s.Tool != "rect" {
			return false
		}
		if s.Color == "" || len(s.Color) > maxColorLength || len(s.Points) > maxPoints {
			return false
		}
		for _, p := range s.Points {
			if math.IsNaN(p.X) || math.IsInf(p.X, 0) || math.IsNaN(p.Y) || math.IsInf(p.Y, 0) {
				return false
			}
		}
	}
	return true
}

func (b decisionBody) validate() (string, error) {
	by := strings.TrimSpace(b.By)
	if by == "" || len([]rune(by)) > maxAuthorLength {
		return "", badRequest(messages.MissingDecisionBy)
	}
	return by, nil
}
