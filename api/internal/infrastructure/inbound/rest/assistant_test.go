package rest_test

import (
	"net/http"
	"strings"
	"testing"
)

func ask(content string) map[string]any {
	return map[string]any{"messages": []map[string]string{{"role": "user", "content": content}}}
}

func TestTheAssistantStreamsDeltasAndDone(t *testing.T) {
	s := newServer(t)
	project, editorBase, reviewBase := s.project("spot")
	s.readyVersion(project.ID, 1)
	for _, path := range []string{reviewBase, editorBase} {
		c := s.client()
		if path == editorBase {
			c = s.editor()
		}
		got := c.mustDo(http.MethodPost, path+"/assistant", ask("¿Qué falta?"), http.StatusOK)
		if !strings.HasPrefix(got.header.Get("Content-Type"), "text/event-stream") || got.header.Get("Cache-Control") != "no-cache" {
			t.Fatalf("headers: %v", got.header)
		}
		want := "event: delta\ndata: {\"text\":\"El proyecto \"}\n\n" +
			"event: delta\ndata: {\"text\":\"está en revisión. \"}\n\n" +
			"event: delta\ndata: {\"text\":\"[v1 · 00:01]\"}\n\n" +
			"event: done\ndata: {}\n\n"
		if string(got.raw) != want {
			t.Fatalf("stream:\n%q\nwant\n%q", got.raw, want)
		}
	}
}

func TestAFailureDuringTheAnswerArrivesAsAnErrorEvent(t *testing.T) {
	s := newServer(t)
	project, _, reviewBase := s.project("spot")
	s.readyVersion(project.ID, 1)
	s.world.Assistant.FailAfter = 1
	got := s.client().mustDo(http.MethodPost, reviewBase+"/assistant", ask("¿Qué falta?"), http.StatusOK)
	text := string(got.raw)
	if !strings.Contains(text, "event: delta") || !strings.Contains(text, "event: error\ndata: {\"error\":\"El asistente no pudo responder. Intenta de nuevo.\",\"code\":\"assistant_failed\"}") || strings.Contains(text, "event: done") {
		t.Fatalf("stream: %q", text)
	}
}

func TestAnUnexpectedFailureInTheStreamIsGeneric(t *testing.T) {
	s := newServer(t)
	project, _, reviewBase := s.project("spot")
	s.readyVersion(project.ID, 1)
	s.world.Comments.Fail("ListByVersion", errUnavailable)
	got := s.client().mustDo(http.MethodPost, reviewBase+"/assistant", ask("¿Qué falta?"), http.StatusOK)
	if !strings.Contains(string(got.raw), "\"code\":\"internal_error\"") || strings.Contains(string(got.raw), "unavailable") {
		t.Fatalf("stream: %q", got.raw)
	}
}

func TestTheConversationIsValidatedBeforeTheStreamOpens(t *testing.T) {
	s := newServer(t)
	_, _, reviewBase := s.project("spot")
	c := s.client()
	long := ask(strings.Repeat("a", 2001))
	tooMany := map[string]any{"messages": func() []map[string]string {
		messages := make([]map[string]string, 41)
		for i := range messages {
			messages[i] = map[string]string{"role": "user", "content": "hola"}
		}
		return messages
	}()}
	cases := map[string]any{
		"no messages":   map[string]any{"messages": []any{}},
		"too long":      long,
		"too many":      tooMany,
		"blank":         ask(" "),
		"unknown role":  map[string]any{"messages": []map[string]string{{"role": "system", "content": "x"}}},
		"ends in model": map[string]any{"messages": []map[string]string{{"role": "assistant", "content": "x"}}},
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			got := c.sendExpecting(specAny, http.MethodPost, reviewBase+"/assistant", body, nil)
			expectError(t, got, http.StatusBadRequest, "invalid_data")
			if got.header.Get("Content-Type") != "application/json" {
				t.Fatalf("a plain error, not a stream: %v", got.header)
			}
		})
	}
	if len(s.world.Assistant.Digests()) != 0 {
		t.Fatal("the model is never called with a bad conversation")
	}
}

func TestTheAssistantAllowsTenQuestionsPerMinutePerProject(t *testing.T) {
	s := newServer(t)
	project, _, reviewBase := s.project("spot")
	s.readyVersion(project.ID, 1)
	_, otherBase, otherReview := s.project("other")
	_ = otherBase
	for i := range 10 {
		c := s.client()
		if got := c.do(http.MethodPost, reviewBase+"/assistant", ask("hola")); got.status != http.StatusOK {
			t.Fatalf("question %d: %d %s", i+1, got.status, got.raw)
		}
	}
	limited := s.client().do(http.MethodPost, reviewBase+"/assistant", ask("hola"))
	expectError(t, limited, http.StatusTooManyRequests, "rate_limited")
	if limited.header.Get("Retry-After") == "" {
		t.Fatal("Retry-After is required")
	}
	if got := s.client().do(http.MethodPost, otherReview+"/assistant", ask("hola")); got.status != http.StatusOK {
		t.Fatalf("each project has its own allowance: %d", got.status)
	}
}
