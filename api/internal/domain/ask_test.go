package domain

import (
	"strings"
	"testing"
	"time"
)

func TestValidateConversation(t *testing.T) {
	user := func(text string) ChatMessage { return ChatMessage{Role: ChatRoleUser, Content: text} }
	assistant := ChatMessage{Role: ChatRoleAssistant, Content: "respuesta"}
	long := func(n int) string { return strings.Repeat("a", n) }
	many := func(n int) []ChatMessage {
		messages := make([]ChatMessage, n)
		for index := range messages {
			messages[index] = user("hola")
		}
		return messages
	}
	cases := []struct {
		name     string
		messages []ChatMessage
		want     error
	}{
		{"one question", []ChatMessage{user("¿Qué se decidió?")}, nil},
		{"a conversation", []ChatMessage{user("a"), assistant, user("b")}, nil},
		{"empty", nil, ErrConversationEmpty},
		{"blank message", []ChatMessage{user("  ")}, ErrConversationEmpty},
		{"ends with the assistant", []ChatMessage{user("a"), assistant}, ErrConversationOrder},
		{"unknown role", []ChatMessage{{Role: "system", Content: "x"}}, ErrMessageRole},
		{"message at the limit", []ChatMessage{user(long(2000))}, nil},
		{"message over the limit", []ChatMessage{user(long(2001))}, ErrMessageTooLong},
		{"forty messages", many(40), nil},
		{"forty-one messages", many(41), ErrConversationTooLong},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := ValidateConversation(c.messages); got != c.want {
				t.Fatalf("expected %v, got %v", c.want, got)
			}
		})
	}
}

func TestLastQuestionsAndClock(t *testing.T) {
	messages := []ChatMessage{{ChatRoleUser, "uno"}, {ChatRoleAssistant, "r"}, {ChatRoleUser, "dos"}, {ChatRoleAssistant, "r"}, {ChatRoleUser, "tres"}}
	if got := LastQuestions(messages, PassageQuestions); got != "tres dos" {
		t.Fatalf("%q", got)
	}
	if LastQuestions(messages[:1], 2) != "uno" {
		t.Fatal("one question")
	}
	for ms, want := range map[int64]string{0: "00:00", 999: "00:00", 15000: "00:15", 754000: "12:34", 3599000: "59:59", 3600000: "60:00", -5: "00:00"} {
		if got := Clock(ms); got != want {
			t.Errorf("%d: expected %s, got %s", ms, want, got)
		}
	}
}

func TestAskLabels(t *testing.T) {
	at := func(day int) time.Time { return time.Date(2026, 12, day, 2, 0, 0, 0, time.UTC) }
	meetings := []Meeting{
		{ID: 1, Title: "Revisión semanal", RecordedAt: at(7)},
		{ID: 2, Title: "Revisión semanal", RecordedAt: at(14)},
		{ID: 3, Title: "Revisión semanal", RecordedAt: at(14)},
		{ID: 4, Title: "Plan [Q4]", RecordedAt: at(1)},
	}
	labels := AskLabels(meetings)
	if labels[1] != "Revisión semanal (06/12)" || labels[2] != "Revisión semanal (13/12)" || labels[3] != "Revisión semanal (13/12) #3" || labels[4] != "Plan (Q4)" {
		t.Fatalf("%v", labels)
	}
	targets := CitationTargets(meetings[3:], labels)
	if targets["Plan (Q4)"].MeetingID != 4 || targets["Plan (Q4)"].Title != "Plan [Q4]" {
		t.Fatalf("%v", targets)
	}
}

func citationTargets() map[string]CitationTarget {
	return map[string]CitationTarget{"Revisión trimestral": {MeetingID: 7, Title: "Revisión trimestral", DurationMs: 612000}}
}

func collect(filter *CitationFilter, chunks ...string) []StreamPart {
	var parts []StreamPart
	add := func(more []StreamPart) {
		for _, part := range more {
			if last := len(parts) - 1; last >= 0 && part.Citation == nil && parts[last].Citation == nil {
				parts[last].Text += part.Text
				continue
			}
			parts = append(parts, part)
		}
	}
	for _, chunk := range chunks {
		add(filter.Push(chunk))
	}
	add(filter.Finish())
	return parts
}

func TestCitationFilterEmitsTheCitationBeforeItsText(t *testing.T) {
	filter := NewCitationFilter(citationTargets())
	parts := collect(filter, "Se mostró un 12 % ", "[Revisión", " trimestral · 00:", "15].", " Fin.")
	if len(parts) != 3 {
		t.Fatalf("%+v", parts)
	}
	if parts[0].Text != "Se mostró un 12 % " || parts[0].Citation != nil {
		t.Fatalf("%+v", parts[0])
	}
	citation := parts[1].Citation
	if citation == nil || citation.Marker != "[Revisión trimestral · 00:15]" || citation.MeetingID != 7 || citation.AtMs != 15000 || citation.MeetingTitle != "Revisión trimestral" {
		t.Fatalf("%+v", parts[1])
	}
	if parts[2].Text != "[Revisión trimestral · 00:15]. Fin." || parts[2].Citation != nil {
		t.Fatalf("%+v", parts[2])
	}
}

func TestCitationFilterDropsInventedCitations(t *testing.T) {
	cases := map[string]string{
		"unknown meeting":      "Dijo [Otra reunión · 00:15] algo.",
		"beyond the duration":  "Dijo [Revisión trimestral · 10:13] algo.",
		"seconds out of range": "Dijo [Revisión trimestral · 00:75] algo.",
	}
	for name, text := range cases {
		filter := NewCitationFilter(citationTargets())
		parts := collect(filter, text)
		if len(parts) != 1 || strings.Contains(parts[0].Text, "[") || len(filter.Dropped) != 1 {
			t.Errorf("%s: %+v dropped %v", name, parts, filter.Dropped)
		}
	}
	filter := NewCitationFilter(citationTargets())
	parts := collect(filter, "[Revisión trimestral · 10:12]")
	if len(parts) != 2 || parts[0].Citation == nil || parts[0].Citation.AtMs != 612000 {
		t.Fatalf("a moment exactly at the duration is valid: %+v", parts)
	}
}

func TestCitationFilterKeepsOtherBrackets(t *testing.T) {
	filter := NewCitationFilter(citationTargets())
	parts := collect(filter, "Mira [1] y [esto](http://x) más.")
	if len(parts) != 1 || parts[0].Text != "Mira [1] y [esto](http://x) más." {
		t.Fatalf("%+v", parts)
	}
	filter = NewCitationFilter(citationTargets())
	if parts := collect(filter, "Texto con [corchete sin cerrar"); len(parts) != 1 || parts[0].Text != "Texto con [corchete sin cerrar" {
		t.Fatalf("an unclosed bracket is flushed at the end: %+v", parts)
	}
	filter = NewCitationFilter(citationTargets())
	long := "[" + strings.Repeat("a", 250) + "] fin"
	parts = collect(filter, long)
	if len(parts) != 1 || parts[0].Text != long {
		t.Fatalf("a bracket longer than 200 characters is plain text: %d parts", len(parts))
	}
	filter = NewCitationFilter(citationTargets())
	if parts := collect(filter, strings.Repeat("a", 10)+"[", strings.Repeat("b", 250)); len(parts) != 1 || !strings.HasPrefix(parts[0].Text, "aaaaaaaaaa[bbb") {
		t.Fatalf("%+v", parts)
	}
}
