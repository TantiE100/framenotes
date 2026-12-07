package anthropic

import (
	"context"
	"encoding/json"
	"errors"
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
	"framenotes/api/internal/domain/ports"
)

type fake struct {
	mu       sync.Mutex
	requests []map[string]any
	headers  []http.Header
	respond  func(w http.ResponseWriter, call int)
}

func (f *fake) handler(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	var parsed map[string]any
	_ = json.Unmarshal(body, &parsed)
	f.mu.Lock()
	f.requests = append(f.requests, parsed)
	f.headers = append(f.headers, r.Header.Clone())
	call := len(f.requests)
	f.mu.Unlock()
	f.respond(w, call)
}

func newFake(t *testing.T, respond func(w http.ResponseWriter, call int)) (*Client, *fake) {
	t.Helper()
	f := &fake{respond: respond}
	server := httptest.NewServer(http.HandlerFunc(f.handler))
	t.Cleanup(server.Close)
	return NewClient("test-key", option.WithBaseURL(server.URL), option.WithMaxRetries(0)), f
}

func message(w http.ResponseWriter, stop, content string) {
	w.Header().Set("Content-Type", "application/json")
	encoded, _ := json.Marshal(content)
	fmt.Fprintf(w, `{"id":"msg_1","type":"message","role":"assistant","model":"claude-opus-5-5","content":[{"type":"thinking","thinking":"","signature":"x"},{"type":"text","text":%s}],"stop_reason":%q,"stop_details":null,"usage":{"input_tokens":10,"output_tokens":5}}`, encoded, stop)
}

func event(w http.ResponseWriter, name, data string) {
	fmt.Fprintf(w, "event: %s\ndata: %s\n\n", name, data)
	w.(http.Flusher).Flush()
}

func stream(w http.ResponseWriter, stop string, chunks ...string) {
	w.Header().Set("Content-Type", "text/event-stream")
	event(w, "message_start", `{"type":"message_start","message":{"id":"msg_1","type":"message","role":"assistant","model":"claude-opus-5-5","content":[],"stop_reason":null,"usage":{"input_tokens":10,"output_tokens":1}}}`)
	event(w, "content_block_start", `{"type":"content_block_start","index":0,"content_block":{"type":"thinking","thinking":"","signature":""}}`)
	event(w, "content_block_delta", `{"type":"content_block_delta","index":0,"delta":{"type":"thinking_delta","thinking":"pienso"}}`)
	event(w, "content_block_stop", `{"type":"content_block_stop","index":0}`)
	event(w, "content_block_start", `{"type":"content_block_start","index":1,"content_block":{"type":"text","text":""}}`)
	for _, chunk := range chunks {
		encoded, _ := json.Marshal(chunk)
		event(w, "content_block_delta", fmt.Sprintf(`{"type":"content_block_delta","index":1,"delta":{"type":"text_delta","text":%s}}`, encoded))
	}
	event(w, "content_block_stop", `{"type":"content_block_stop","index":1}`)
	event(w, "message_delta", fmt.Sprintf(`{"type":"message_delta","delta":{"stop_reason":%q,"stop_sequence":null},"usage":{"output_tokens":20}}`, stop))
	event(w, "message_stop", `{"type":"message_stop"}`)
}

func TestDescribeSendsImagesAndValidatesTheAnswer(t *testing.T) {
	client, f := newFake(t, func(w http.ResponseWriter, call int) {
		message(w, "end_turn", `{"scenes":[{"scene_id":31,"description":"Diapositiva de resultados","visible_text":"Ventas +12 por ciento"},{"scene_id":32,"description":"Plan","visible_text":""}]}`)
	})
	got, err := client.Describe(context.Background(), domain.SceneBatch{MeetingTitle: "Revisión", Scenes: []domain.SceneInput{
		{ID: 31, AtMs: 15000, Speech: []domain.DigestSegment{{AtMs: 14000, Text: "Como ven en pantalla"}}, Image: []byte("jpeg-1")},
		{ID: 32, AtMs: 30000, Image: []byte("jpeg-2")},
	}})
	if err != nil || len(got) != 2 || got[0].VisibleText != "Ventas +12 por ciento" {
		t.Fatalf("%+v %v", got, err)
	}
	request := f.requests[0]
	if request["model"] != "claude-opus-5-5" || request["max_tokens"].(float64) != 8000 || request["stream"] != nil {
		t.Fatalf("%v", request)
	}
	if request["fallbacks"] != "default" || !strings.Contains(f.headers[0].Get("Anthropic-Beta"), "server-side-fallback-2026-07-01") {
		t.Fatalf("server-side fallbacks are on: %v %v", request["fallbacks"], f.headers[0])
	}
	if request["thinking"].(map[string]any)["type"] != "adaptive" {
		t.Fatal("adaptive thinking")
	}
	output := request["output_config"].(map[string]any)
	if output["format"].(map[string]any)["type"] != "json_schema" || output["effort"] != "medium" {
		t.Fatalf("%v", output)
	}
	content := request["messages"].([]any)[0].(map[string]any)["content"].([]any)
	images := 0
	for _, block := range content {
		if block.(map[string]any)["type"] == "image" {
			images++
		}
	}
	if images != 2 || !strings.Contains(fmt.Sprint(content), "Como ven en pantalla") {
		t.Fatalf("%v", content)
	}
}

func TestDescribeRejectsAnswersThatDoNotMatch(t *testing.T) {
	cases := map[string]string{
		"missing a scene": `{"scenes":[{"scene_id":31,"description":"a","visible_text":""}]}`,
		"empty":           `{"scenes":[{"scene_id":31,"description":"","visible_text":""},{"scene_id":32,"description":"b","visible_text":""}]}`,
		"not json":        `esto no es json`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			client, _ := newFake(t, func(w http.ResponseWriter, call int) { message(w, "end_turn", body) })
			_, err := client.Describe(context.Background(), domain.SceneBatch{Scenes: []domain.SceneInput{{ID: 31}, {ID: 32}}})
			if !errors.Is(err, domain.ErrAIInvalidResponse) && !errors.Is(err, ports.ErrAIInvalid) {
				t.Fatalf("expected an invalid response, got %v", err)
			}
		})
	}
}

func TestNotesStreamAndMapToADraft(t *testing.T) {
	answer := `{"summary":"{{speaker:21}} presentó.","chapters":[{"title":"Inicio","summary":"s","segment_id":301,"scene_id":null}],"decisions":[{"text":"Mover a enero","segment_id":302,"scene_id":null}],` +
		`"tasks":[{"text":"Preparar el calendario","owner_speaker_id":22,"owner_name":null,"due_on":"2026-12-11","due_text":"el viernes","segment_id":302,"scene_id":null},{"text":"Otra","owner_speaker_id":null,"owner_name":"Pedro","due_on":null,"due_text":null,"segment_id":null,"scene_id":31}],` +
		`"speaker_suggestions":[{"speaker_id":21,"name":"Lucía","segment_id":301}],"suggested_questions":["¿Qué se decidió?"]}`
	half := len(answer) / 2
	client, f := newFake(t, func(w http.ResponseWriter, call int) { stream(w, "end_turn", answer[:half], answer[half:]) })
	draft, err := client.Write(context.Background(), domain.NotesInput{
		Digest: domain.MeetingDigest{
			Title: "Revisión", RecordedAt: time.Date(2026, 12, 7, 15, 0, 0, 0, time.UTC), DurationMs: 68000,
			Speakers: []domain.DigestSpeaker{{ID: 21, Label: "Hablante 1"}, {ID: 22, Label: "Hablante 2"}},
			Scenes:   []domain.DigestScene{{ID: 31, AtMs: 15000, Description: "Diapositiva", VisibleText: "Ventas\n+12"}},
			Segments: []domain.DigestSegment{{ID: 301, AtMs: 0, SpeakerID: 21, Text: "Hola, soy Lucía."}},
		},
		DoneTasks: []string{"Enviar el informe"},
		Dismissed: map[int64][]string{22: {"jorge"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if draft.Summary != "{{speaker:21}} presentó." || len(draft.Chapters) != 1 || draft.Chapters[0].SceneID != nil || len(draft.Tasks) != 2 {
		t.Fatalf("%+v", draft)
	}
	if draft.Tasks[0].DueOn != "2026-12-11" || *draft.Tasks[0].OwnerSpeakerID != 22 || draft.Tasks[1].OwnerName != "Pedro" || draft.Tasks[1].DueOn != "" || *draft.Tasks[1].SceneID != 31 {
		t.Fatalf("%+v", draft.Tasks)
	}
	if len(draft.Suggestions) != 1 || draft.Suggestions[0].Name != "Lucía" || draft.Questions[0] != "¿Qué se decidió?" {
		t.Fatalf("%+v", draft)
	}
	request := f.requests[0]
	if request["stream"] != true || request["max_tokens"].(float64) != 32000 {
		t.Fatalf("notes stream with 32000 tokens: %v", request)
	}
	prompt := fmt.Sprint(request["messages"])
	for _, want := range []string{"lunes 7 de diciembre de 2026", "{{speaker:21}}: Hablante 1", "[e31 · 00:15] Diapositiva Texto visible: Ventas / +12", "[s301 · 00:00 · {{speaker:21}}] Hola, soy Lucía.", "Enviar el informe", "jorge"} {
		if !strings.Contains(prompt, want) {
			t.Errorf("the prompt misses %q", want)
		}
	}
}

func TestFindFollowUps(t *testing.T) {
	client, f := newFake(t, func(w http.ResponseWriter, call int) {
		message(w, "end_turn", `{"follow_ups":[{"task_id":88,"segment_id":512,"status":"progressed","quote":"ya casi está"}]}`)
	})
	drafts, err := client.Find(context.Background(), domain.FollowUpInput{
		Digest: domain.MeetingDigest{Title: "Segunda", RecordedAt: time.Now(), Segments: []domain.DigestSegment{{ID: 512, Text: "ya casi está"}}},
		Tasks:  []domain.OpenTask{{ID: 88, Text: "Preparar el calendario", Owner: "Martín", MeetingTitle: "Primera", RecordedAt: time.Now()}, {ID: 89, Text: "Sin dueño"}},
	})
	if err != nil || len(drafts) != 1 || drafts[0].TaskID != 88 || drafts[0].Status != domain.FollowUpStatusProgressed {
		t.Fatalf("%+v %v", drafts, err)
	}
	prompt := fmt.Sprint(f.requests[0]["messages"])
	if !strings.Contains(prompt, "[t88] Preparar el calendario (responsable: Martín") || !strings.Contains(prompt, "sin responsable") {
		t.Fatalf("%s", prompt)
	}
}

func TestAnswerStreamsDeltasAndCachesTheContext(t *testing.T) {
	client, f := newFake(t, func(w http.ResponseWriter, call int) {
		stream(w, "end_turn", "Se mostró un 12 % ", "[Revisión · 00:15].")
	})
	var received []string
	err := client.Answer(context.Background(), domain.AskInput{
		Meetings: []domain.AskMeeting{{
			Label: "Revisión", RecordedAt: time.Date(2026, 12, 7, 15, 0, 0, 0, time.UTC), DurationMs: 68000, Speakers: []string{"Lucía"}, Summary: "Resumen", Decisions: []string{"Mover a enero"},
			Tasks: []domain.AskTask{{Text: "Preparar", Owner: "Martín", DueText: "el viernes"}, {Text: "Hecha", Done: true}},
			Lines: []domain.AskLine{{AtMs: 0, Speaker: "Lucía", Text: "Hola"}, {AtMs: 15000, Text: "Ventas +12", Screen: true}},
		}},
		Passages:     []domain.AskPassage{{Label: "Otra", Lines: []domain.AskLine{{AtMs: 5000, Speaker: "Ana", Text: "un pasaje"}}}},
		Conversation: []domain.ChatMessage{{Role: domain.ChatRoleUser, Content: "¿Qué se mostró?"}, {Role: domain.ChatRoleAssistant, Content: "Algo."}, {Role: domain.ChatRoleUser, Content: "¿Y las ventas?"}},
	}, func(delta string) error {
		received = append(received, delta)
		return nil
	})
	if err != nil || strings.Join(received, "") != "Se mostró un 12 % [Revisión · 00:15]." {
		t.Fatalf("%v %v", received, err)
	}
	request := f.requests[0]
	if request["stream"] != true || request["max_tokens"].(float64) != 8000 || request["output_config"].(map[string]any)["effort"] != "low" {
		t.Fatalf("%v", request)
	}
	messages := request["messages"].([]any)
	if len(messages) != 3 || messages[1].(map[string]any)["role"] != "assistant" {
		t.Fatalf("%v", messages)
	}
	system := request["system"].([]any)
	cached := system[len(system)-1].(map[string]any)
	if len(system) != 2 || cached["cache_control"] == nil || !strings.Contains(cached["text"].(string), "[00:15 · En pantalla] Ventas +12") || !strings.Contains(cached["text"].(string), "Tarea (hecha): Hecha. Responsable: sin responsable.") {
		t.Fatalf("the context is in the system prompt with the cache breakpoint: %v", system)
	}
	last := messages[2].(map[string]any)["content"].([]any)
	if len(last) != 2 || !strings.Contains(last[0].(map[string]any)["text"].(string), "Pasajes relevantes de: Otra") || last[0].(map[string]any)["cache_control"] != nil {
		t.Fatalf("passages come before the last question and are not cached: %v", last)
	}
}

func TestAnswerReportsFailures(t *testing.T) {
	ctx := context.Background()
	input := domain.AskInput{Conversation: []domain.ChatMessage{{Role: domain.ChatRoleUser, Content: "hola"}}}
	nothing := func(string) error { return nil }

	refused, _ := newFake(t, func(w http.ResponseWriter, call int) { stream(w, "refusal", "no") })
	if err := refused.Answer(ctx, input, nothing); !errors.Is(err, ports.ErrAIRefused) {
		t.Fatalf("a refusal: %v", err)
	}
	truncated, _ := newFake(t, func(w http.ResponseWriter, call int) { stream(w, "max_tokens", "cortado") })
	if err := truncated.Answer(ctx, input, nothing); !errors.Is(err, ports.ErrAIInvalid) {
		t.Fatalf("a truncated answer: %v", err)
	}
	odd, _ := newFake(t, func(w http.ResponseWriter, call int) { stream(w, "pause_turn", "x") })
	if err := odd.Answer(ctx, input, nothing); !errors.Is(err, ports.ErrAIInvalid) {
		t.Fatalf("an unexpected stop: %v", err)
	}
	down, _ := newFake(t, func(w http.ResponseWriter, call int) {
		http.Error(w, `{"type":"error","error":{"type":"api_error","message":"boom"}}`, 500)
	})
	if err := down.Answer(ctx, input, nothing); !errors.Is(err, ports.ErrAIUnavailable) {
		t.Fatalf("a server error: %v", err)
	}
	healthy, _ := newFake(t, func(w http.ResponseWriter, call int) { stream(w, "end_turn", "hola") })
	stop := errors.New("client left")
	if err := healthy.Answer(ctx, input, func(string) error { return stop }); !errors.Is(err, stop) {
		t.Fatalf("a failing emit stops the stream: %v", err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if err := healthy.Answer(cancelled, input, nothing); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled: %v", err)
	}
}

func TestStructuredFailures(t *testing.T) {
	ctx := context.Background()
	batch := domain.SceneBatch{Scenes: []domain.SceneInput{{ID: 1}}}
	cases := map[string]struct {
		respond func(w http.ResponseWriter, call int)
		want    error
	}{
		"refusal":   {func(w http.ResponseWriter, call int) { message(w, "refusal", "no") }, ports.ErrAIRefused},
		"truncated": {func(w http.ResponseWriter, call int) { message(w, "max_tokens", "{") }, ports.ErrAIInvalid},
		"no text":   {func(w http.ResponseWriter, call int) { message(w, "end_turn", " ") }, ports.ErrAIInvalid},
		"down": {func(w http.ResponseWriter, call int) {
			http.Error(w, `{"type":"error","error":{"type":"api_error","message":"x"}}`, http.StatusServiceUnavailable)
		}, ports.ErrAIUnavailable},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			client, _ := newFake(t, c.respond)
			if _, err := client.Describe(ctx, batch); !errors.Is(err, c.want) {
				t.Fatalf("expected %v, got %v", c.want, err)
			}
		})
	}
	notes, _ := newFake(t, func(w http.ResponseWriter, call int) { stream(w, "end_turn", "no es json") })
	if _, err := notes.Write(ctx, domain.NotesInput{}); !errors.Is(err, ports.ErrAIInvalid) {
		t.Fatalf("a notes answer that is not JSON: %v", err)
	}
	followUps, _ := newFake(t, func(w http.ResponseWriter, call int) { message(w, "end_turn", "no es json") })
	if _, err := followUps.Find(ctx, domain.FollowUpInput{}); !errors.Is(err, ports.ErrAIInvalid) {
		t.Fatalf("a follow-up answer that is not JSON: %v", err)
	}
}

func TestRetriesTransientErrors(t *testing.T) {
	var calls int
	var mu sync.Mutex
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		calls++
		current := calls
		mu.Unlock()
		if current == 1 {
			w.Header().Set("Retry-After", "0")
			http.Error(w, `{"type":"error","error":{"type":"overloaded_error","message":"busy"}}`, 529)
			return
		}
		message(w, "end_turn", `{"follow_ups":[]}`)
	}))
	defer server.Close()
	client := NewClient("test-key", option.WithBaseURL(server.URL))
	if _, err := client.Find(context.Background(), domain.FollowUpInput{}); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("the SDK retries once: %d calls", calls)
	}
}

func TestSpanishDate(t *testing.T) {
	if got := spanishDate(time.Date(2026, 12, 8, 2, 0, 0, 0, time.UTC)); got != "lunes 7 de diciembre de 2026" {
		t.Fatalf("%s", got)
	}
}
