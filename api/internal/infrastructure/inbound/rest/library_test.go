package rest_test

import (
	"net/http"
	"strings"
	"testing"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
	"framenotes/api/internal/testsupport"
)

func TestTasksListFiltersAndToggle(t *testing.T) {
	s := newScenario(t)
	open := s.c.ok(http.MethodGet, "/tasks?status=open", nil)["items"].([]any)
	if len(open) != 1 {
		t.Fatalf("open = %v", open)
	}
	task := open[0].(map[string]any)
	id := int64(task["id"].(float64))
	owner := task["owner"].(map[string]any)["key"].(string)
	if got := s.c.ok(http.MethodGet, "/tasks?status=open&owner="+owner, nil)["items"].([]any); len(got) != 1 {
		t.Fatalf("by owner = %v", got)
	}
	if got := s.c.ok(http.MethodGet, "/tasks?status=open&owner=none", nil)["items"].([]any); len(got) != 0 {
		t.Fatalf("without owner = %v", got)
	}
	if got := s.c.ok(http.MethodGet, "/tasks?status=open&meeting_id="+path(s.ready.Meeting.ID)[1:], nil)["items"].([]any); len(got) != 1 {
		t.Fatalf("by meeting = %v", got)
	}
	filters := s.c.ok(http.MethodGet, "/tasks/filters", nil)
	if len(filters["owners"].([]any)) != 1 || filters["meetings"].([]any)[0].(map[string]any)["open_count"] != float64(1) {
		t.Fatalf("filters = %v", filters)
	}
	done := s.c.ok(http.MethodPatch, path("tasks", id), map[string]bool{"done": true})
	if done["done"] != true || done["done_at"] == nil {
		t.Fatalf("task = %v", done)
	}
	if got := s.c.ok(http.MethodGet, "/tasks?status=done", nil)["items"].([]any); len(got) != 1 {
		t.Fatalf("done = %v", got)
	}
	if filters := s.c.ok(http.MethodGet, "/tasks/filters", nil); len(filters["meetings"].([]any)) != 0 {
		t.Fatalf("filters count open tasks only: %v", filters)
	}
	reopened := s.c.ok(http.MethodPatch, path("tasks", id), map[string]bool{"done": false})
	if reopened["done"] != false || reopened["done_at"] != nil {
		t.Fatalf("task = %v", reopened)
	}
}

func TestTaskRejections(t *testing.T) {
	s := newScenario(t)
	s.c.expect(http.MethodGet, "/tasks?status=weird", nil, http.StatusBadRequest, "invalid_data")
	s.c.expect(http.MethodGet, "/tasks", nil, http.StatusBadRequest, "invalid_data")
	s.c.expect(http.MethodGet, "/tasks?status=open&meeting_id=abc", nil, http.StatusBadRequest, "invalid_data")
	s.c.expect(http.MethodGet, "/tasks?status=open&owner="+strings.Repeat("a", 81), nil, http.StatusBadRequest, "invalid_data")
	s.c.expect(http.MethodPatch, "/tasks/999999", map[string]bool{"done": true}, http.StatusNotFound, "task_not_found")
	s.c.expect(http.MethodPatch, "/tasks/abc", map[string]bool{"done": true}, http.StatusNotFound, "task_not_found")
	s.c.expect(http.MethodPatch, "/tasks/1", `{}`, http.StatusBadRequest, "invalid_data")
}

func TestSearchFindsSpeechAndScreenWithHighlights(t *testing.T) {
	s := newScenario(t)
	page := s.c.ok(http.MethodGet, "/search?q=VENTAS", nil)
	items := page["items"].([]any)
	if len(items) == 0 || page["next_cursor"] != nil {
		t.Fatalf("page = %v", page)
	}
	kinds := map[string]bool{}
	for _, item := range items {
		hit := item.(map[string]any)
		kinds[hit["kind"].(string)] = true
		if len(hit["highlights"].([]any)) == 0 || hit["meeting"].(map[string]any)["title"] != "Revisión de ventas" {
			t.Fatalf("hit = %v", hit)
		}
		if hit["kind"] == "speech" && (hit["speaker"] == nil || hit["segment_id"] == nil || hit["scene_id"] != nil) {
			t.Fatalf("hit = %v", hit)
		}
		if hit["kind"] == "screen" && (hit["speaker"] != nil || hit["scene_id"] == nil || hit["segment_id"] != nil) {
			t.Fatalf("hit = %v", hit)
		}
	}
	if !kinds["speech"] || !kinds["screen"] {
		t.Fatalf("kinds = %v", kinds)
	}
	s.c.expect(http.MethodGet, "/search?q=a", nil, http.StatusBadRequest, "invalid_data")
	s.c.expect(http.MethodGet, "/search", nil, http.StatusBadRequest, "invalid_data")
	s.c.expect(http.MethodGet, "/search?q=ventas&before=%25", nil, http.StatusBadRequest, "invalid_data")
}

func TestSearchPaginates(t *testing.T) {
	s := newScenario(t)
	for range domain.SearchPageSize {
		s.h.env.Transcribed(t, s.account, "Más ventas")
	}
	first := s.c.ok(http.MethodGet, "/search?q=ventas", nil)
	cursor, _ := first["next_cursor"].(string)
	if len(first["items"].([]any)) != domain.SearchPageSize || cursor == "" {
		t.Fatalf("first = %d cursor = %v", len(first["items"].([]any)), first["next_cursor"])
	}
	second := s.c.ok(http.MethodGet, "/search?q=ventas&before="+cursor, nil)
	if len(second["items"].([]any)) == 0 {
		t.Fatal("the second page has results")
	}
}

type events struct {
	names []string
	data  []map[string]any
	text  string
}

func parseStream(t *testing.T, body []byte) events {
	t.Helper()
	var parsed events
	for _, block := range strings.Split(strings.TrimSpace(string(body)), "\n\n") {
		lines := strings.Split(block, "\n")
		if len(lines) != 2 || !strings.HasPrefix(lines[0], "event: ") || !strings.HasPrefix(lines[1], "data: ") {
			t.Fatalf("malformed event %q", block)
		}
		var data map[string]any
		if err := jsonDecode(strings.TrimPrefix(lines[1], "data: "), &data); err != nil {
			t.Fatalf("event data %q: %v", lines[1], err)
		}
		name := strings.TrimPrefix(lines[0], "event: ")
		parsed.names = append(parsed.names, name)
		parsed.data = append(parsed.data, data)
		if name == "delta" {
			parsed.text += data["text"].(string)
		}
	}
	return parsed
}

func question(text string) map[string]any {
	return map[string]any{"messages": []map[string]string{{"role": "user", "content": text}}}
}

func TestAskMeetingStreamsDeltasAndValidatedCitations(t *testing.T) {
	s := newScenario(t)
	s.h.env.Answerer.Chunks = []string{"Se vendieron 1.240 unidades [Revisión de ventas · 00:", "20], y también [Otra · 00:05]."}
	got := s.c.stream(s.meeting()+"/ask", question("¿Cuántas unidades?"))
	if got.status != http.StatusOK || !strings.HasPrefix(got.header.Get("Content-Type"), "text/event-stream") {
		t.Fatalf("got %d %v", got.status, got.header)
	}
	parsed := parseStream(t, got.body)
	last := parsed.names[len(parsed.names)-1]
	if last != "done" || parsed.names[0] != "delta" && parsed.names[0] != "citation" {
		t.Fatalf("events = %v", parsed.names)
	}
	var citations int
	for index, name := range parsed.names {
		if name == "citation" {
			citations++
			data := parsed.data[index]
			if data["marker"] != "[Revisión de ventas · 00:20]" || data["at_ms"] != float64(20000) || data["scene_id"] == nil {
				t.Fatalf("citation = %v", data)
			}
		}
	}
	if citations != 1 || strings.Contains(parsed.text, "Otra") {
		t.Fatalf("text = %q citations = %d", parsed.text, citations)
	}
	if !strings.Contains(parsed.text, "[Revisión de ventas · 00:20]") {
		t.Fatalf("the marker stays in the text: %q", parsed.text)
	}
}

func TestAskLibrary(t *testing.T) {
	s := newScenario(t)
	s.h.env.Answerer.Chunks = []string{"Fueron 1.240 [Revisión de ventas · 00:20]."}
	parsed := parseStream(t, s.c.stream("/ask", question("¿Cuántas unidades de ventas?")).body)
	if parsed.names[len(parsed.names)-1] != "done" || len(s.h.env.Answerer.Inputs[0].Passages) == 0 {
		t.Fatalf("events = %v", parsed.names)
	}
}

func TestAskReportsAnAIFailureAsAnEvent(t *testing.T) {
	s := newScenario(t)
	for _, tc := range []struct {
		err  error
		code string
	}{{ports.ErrAIUnavailable, "ai_unavailable"}, {testsupport.ErrInjected, "internal_error"}} {
		s.h.env.Answerer.Err = tc.err
		s.h.env.Answerer.Chunks = []string{"Parcial "}
		parsed := parseStream(t, s.c.stream("/ask", question("¿Algo?")).body)
		last := len(parsed.names) - 1
		if parsed.names[last] != "error" || parsed.data[last]["code"] != tc.code || parsed.data[last]["error"] == "" {
			t.Fatalf("events = %v %v", parsed.names, parsed.data)
		}
	}
}

func TestAskRejectionsAreNormalResponses(t *testing.T) {
	s := newScenario(t)
	s.c.expect(http.MethodPost, "/ask", map[string]any{"messages": []map[string]string{}}, http.StatusBadRequest, "invalid_data")
	s.c.expect(http.MethodPost, "/ask", map[string]any{"messages": []map[string]string{{"role": "assistant", "content": "x"}}}, http.StatusBadRequest, "invalid_data")
	s.c.expect(http.MethodPost, "/ask", map[string]any{"messages": []map[string]string{{"role": "user", "content": strings.Repeat("a", 2001)}}}, http.StatusBadRequest, "invalid_data")
	s.c.expect(http.MethodPost, "/ask", `{"messages":[{"role":"user","content":"x","extra":1}]}`, http.StatusBadRequest, "invalid_data")
	s.c.expect(http.MethodPost, "/meetings/999999/ask", question("x"), http.StatusNotFound, "meeting_not_found")
	pending := s.h.env.Uploaded(t, s.account, "Pendiente", true, true)
	s.c.expect(http.MethodPost, path("meetings", pending.ID, "ask"), question("x"), http.StatusConflict, "transcript_not_ready")
	s.c.expect(http.MethodPost, "/meetings/abc/ask", question("x"), http.StatusNotFound, "meeting_not_found")
}

func TestAskIsLimitedToTenPerMinute(t *testing.T) {
	s := newScenario(t)
	s.h.env.Answerer.Chunks = []string{"Ok."}
	for range 10 {
		s.c.stream("/ask", question("¿Algo?"))
	}
	got := s.c.expect(http.MethodPost, "/ask", question("¿Algo?"), http.StatusTooManyRequests, "rate_limited")
	if got.header.Get("Retry-After") == "" {
		t.Fatal("429 carries Retry-After")
	}
}

func TestAskSuggestions(t *testing.T) {
	s := newScenario(t)
	items := s.c.ok(http.MethodGet, "/ask/suggestions", nil)["items"].([]any)
	if len(items) != 1 || items[0] != "¿Cuántas unidades se vendieron?" {
		t.Fatalf("items = %v", items)
	}
}
