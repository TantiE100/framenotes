package domain

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	ConversationMaxMessages = 40
	ConversationMaxLength   = 2000
	CatalogMeetings         = 100
	PassageResults          = 30
	PassageQuestions        = 2
	AskSuggestionMeetings   = 3
	citationMaxCharacters   = 200
	laPazOffsetSeconds      = -4 * 3600
)

var (
	ErrConversationEmpty   = invalid("Escribe una pregunta.").WithField("messages")
	ErrConversationTooLong = invalid("La conversación puede tener hasta 40 mensajes.").WithField("messages")
	ErrMessageTooLong      = invalid("Cada mensaje puede tener hasta 2000 caracteres.").WithField("messages")
	ErrConversationOrder   = invalid("El último mensaje tiene que ser tuyo.").WithField("messages")
	ErrMessageRole         = invalid("El rol de un mensaje no es válido.").WithField("messages")
)

type ChatRole string

const (
	ChatRoleUser      ChatRole = "user"
	ChatRoleAssistant ChatRole = "assistant"
)

type ChatMessage struct {
	Role    ChatRole
	Content string
}

type AskLine struct {
	AtMs    int64
	Speaker string
	Text    string
	Screen  bool
}

type AskTask struct {
	Text    string
	Owner   string
	DueText string
	Done    bool
}

type AskMeeting struct {
	Label      string
	RecordedAt time.Time
	DurationMs int64
	Speakers   []string
	Summary    string
	Decisions  []string
	Tasks      []AskTask
	Lines      []AskLine
}

type AskPassage struct {
	Label string
	Lines []AskLine
}

type AskInput struct {
	Meetings     []AskMeeting
	Passages     []AskPassage
	Conversation []ChatMessage
}

type CitationTarget struct {
	MeetingID  int64
	Title      string
	DurationMs int64
}

type Citation struct {
	Marker       string
	MeetingID    int64
	MeetingTitle string
	AtMs         int64
}

type StreamPart struct {
	Text     string
	Citation *Citation
}

func ValidateConversation(messages []ChatMessage) error {
	switch {
	case len(messages) == 0:
		return ErrConversationEmpty
	case len(messages) > ConversationMaxMessages:
		return ErrConversationTooLong
	}
	for _, message := range messages {
		content := cleanText(message.Content)
		switch {
		case message.Role != ChatRoleUser && message.Role != ChatRoleAssistant:
			return ErrMessageRole
		case content == "":
			return ErrConversationEmpty
		case textLength(content) > ConversationMaxLength:
			return ErrMessageTooLong
		}
	}
	if messages[len(messages)-1].Role != ChatRoleUser {
		return ErrConversationOrder
	}
	return nil
}

func LastQuestions(messages []ChatMessage, count int) string {
	var questions []string
	for index := len(messages) - 1; index >= 0 && len(questions) < count; index-- {
		if messages[index].Role == ChatRoleUser {
			questions = append(questions, messages[index].Content)
		}
	}
	return strings.Join(questions, " ")
}

func Clock(ms int64) string {
	seconds := max(ms, 0) / 1000
	return fmt.Sprintf("%02d:%02d", seconds/60, seconds%60)
}

func AskLabels(meetings []Meeting) map[int64]string {
	laPaz := time.FixedZone("America/La_Paz", laPazOffsetSeconds)
	titles := map[string]int{}
	for _, meeting := range meetings {
		titles[labelBase(meeting.Title)]++
	}
	labels := make(map[int64]string, len(meetings))
	taken := map[string]int{}
	for _, meeting := range meetings {
		label := labelBase(meeting.Title)
		if titles[label] > 1 {
			label = fmt.Sprintf("%s (%s)", label, meeting.RecordedAt.In(laPaz).Format("02/01"))
		}
		taken[label]++
		if taken[label] > 1 {
			label = fmt.Sprintf("%s #%d", label, meeting.ID)
		}
		labels[meeting.ID] = label
	}
	return labels
}

func labelBase(title string) string {
	return strings.NewReplacer("[", "(", "]", ")").Replace(singleSpaced(title))
}

func CitationTargets(meetings []Meeting, labels map[int64]string) map[string]CitationTarget {
	targets := make(map[string]CitationTarget, len(meetings))
	for _, meeting := range meetings {
		targets[labels[meeting.ID]] = CitationTarget{MeetingID: meeting.ID, Title: meeting.Title, DurationMs: meeting.DurationMs}
	}
	return targets
}

var (
	citationShape = regexp.MustCompile(`^\[(.+) · (\d+):(\d{2})\]$`)
)

type CitationFilter struct {
	targets map[string]CitationTarget
	buffer  string
	Dropped []string
}

func NewCitationFilter(targets map[string]CitationTarget) *CitationFilter {
	return &CitationFilter{targets: targets}
}

func (f *CitationFilter) Push(chunk string) []StreamPart {
	f.buffer += chunk
	var parts []StreamPart
	for {
		open := strings.IndexByte(f.buffer, '[')
		if open < 0 {
			parts = appendText(parts, f.buffer)
			f.buffer = ""
			return parts
		}
		parts = appendText(parts, f.buffer[:open])
		f.buffer = f.buffer[open:]
		closing := strings.IndexByte(f.buffer, ']')
		switch {
		case closing >= 0 && textLength(f.buffer[:closing+1]) <= citationMaxCharacters:
			parts = append(parts, f.resolve(f.buffer[:closing+1])...)
			f.buffer = f.buffer[closing+1:]
		case textLength(f.buffer) >= citationMaxCharacters:
			parts = appendText(parts, f.buffer[:1])
			f.buffer = f.buffer[1:]
		default:
			return parts
		}
	}
}

func (f *CitationFilter) Finish() []StreamPart {
	rest := f.buffer
	f.buffer = ""
	return appendText(nil, rest)
}

func appendText(parts []StreamPart, text string) []StreamPart {
	if text == "" {
		return parts
	}
	if last := len(parts) - 1; last >= 0 && parts[last].Citation == nil {
		parts[last].Text += text
		return parts
	}
	return append(parts, StreamPart{Text: text})
}

func (f *CitationFilter) resolve(marker string) []StreamPart {
	match := citationShape.FindStringSubmatch(marker)
	if match == nil {
		return []StreamPart{{Text: marker}}
	}
	target, known := f.targets[match[1]]
	minutes, _ := strconv.ParseInt(match[2], 10, 64)
	seconds, _ := strconv.ParseInt(match[3], 10, 64)
	atMs := (minutes*60 + seconds) * 1000
	if !known || seconds >= 60 || atMs > target.DurationMs {
		f.Dropped = append(f.Dropped, marker)
		return nil
	}
	return []StreamPart{
		{Citation: &Citation{Marker: marker, MeetingID: target.MeetingID, MeetingTitle: target.Title, AtMs: atMs}},
		{Text: marker},
	}
}
