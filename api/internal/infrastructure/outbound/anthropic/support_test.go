package anthropic

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"framenotes/api/internal/domain"
)

const testKey = "test-key"

type recorded struct {
	path    string
	headers http.Header
	body    map[string]any
}

type fake struct {
	server   *httptest.Server
	mu       sync.Mutex
	requests []recorded
}

func newFake(t *testing.T, status int, contentType, body string) *fake {
	t.Helper()
	f := &fake{}
	f.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var parsed map[string]any
		_ = json.Unmarshal(raw, &parsed)
		f.mu.Lock()
		f.requests = append(f.requests, recorded{path: r.URL.Path, headers: r.Header.Clone(), body: parsed})
		f.mu.Unlock()
		w.Header().Set("Content-Type", contentType)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(f.server.Close)
	return f
}

func (f *fake) client() *Client {
	return NewClient(testKey, option.WithBaseURL(f.server.URL), option.WithMaxRetries(0))
}

func (f *fake) only(t *testing.T) recorded {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.requests) != 1 {
		t.Fatalf("expected one request, got %d", len(f.requests))
	}
	return f.requests[0]
}

func messageBody(stopReason string, details string, text string) string {
	content := "[]"
	if text != "" {
		encoded, _ := json.Marshal(text)
		content = fmt.Sprintf(`[{"type":"text","text":%s}]`, encoded)
	}
	return fmt.Sprintf(`{"id":"msg_1","type":"message","role":"assistant","model":"claude-opus-5-5","content":%s,"stop_reason":%q,"stop_sequence":null,"stop_details":%s,"usage":{"input_tokens":10,"output_tokens":5}}`,
		content, stopReason, details)
}

func okMessage(text string) string {
	return messageBody("end_turn", "null", text)
}

func event(name, data string) string {
	return fmt.Sprintf("event: %s\ndata: %s\n\n", name, data)
}

func streamBody(stopReason, details string, deltas ...string) string {
	var out strings.Builder
	out.WriteString(event("message_start", `{"type":"message_start","message":{"id":"msg_1","type":"message","role":"assistant","model":"claude-opus-5-5","content":[],"stop_reason":null,"stop_sequence":null,"stop_details":null,"usage":{"input_tokens":10,"output_tokens":1}}}`))
	out.WriteString(event("content_block_start", `{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`))
	for _, delta := range deltas {
		encoded, _ := json.Marshal(delta)
		out.WriteString(event("content_block_delta", fmt.Sprintf(`{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":%s}}`, encoded)))
	}
	out.WriteString(event("content_block_stop", `{"type":"content_block_stop","index":0}`))
	out.WriteString(event("message_delta", fmt.Sprintf(`{"type":"message_delta","delta":{"stop_reason":%q,"stop_sequence":null,"stop_details":%s},"usage":{"output_tokens":5}}`, stopReason, details)))
	out.WriteString(event("message_stop", `{"type":"message_stop"}`))
	return out.String()
}

func sampleProject() domain.Project {
	return domain.Project{ID: 1, Name: "Spot de verano", Client: "Acme"}
}

func sampleComment(id int64, frame int, author, body string) domain.Comment {
	return domain.Comment{ID: id, VersionID: 1, Frame: frame, Author: author, Body: body}
}

func sampleVersion(id int64, number int) domain.Version {
	return domain.Version{
		ID: id, ProjectID: 1, Number: number, Status: domain.VersionStatusReady,
		Media: domain.VersionMedia{DurationMs: 125000, FrameRate: domain.FrameRate{Num: 25, Den: 1}},
	}
}

func decidedAt() *time.Time {
	value := time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC)
	return &value
}

func contentOf(t *testing.T, body map[string]any) []map[string]any {
	t.Helper()
	messages, ok := body["messages"].([]any)
	if !ok || len(messages) == 0 {
		t.Fatalf("no messages in %v", body)
	}
	first := messages[0].(map[string]any)
	var blocks []map[string]any
	for _, block := range first["content"].([]any) {
		blocks = append(blocks, block.(map[string]any))
	}
	return blocks
}

func textOf(block map[string]any) string {
	text, _ := block["text"].(string)
	return text
}

func nested(t *testing.T, value any, keys ...string) any {
	t.Helper()
	for _, key := range keys {
		object, ok := value.(map[string]any)
		if !ok {
			t.Fatalf("cannot read %q in %v", key, value)
		}
		value = object[key]
	}
	return value
}
