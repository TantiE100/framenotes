package app_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"framenotes/api/internal/app"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/testsupport"
)

type flow struct {
	t      *testing.T
	env    *testsupport.Env
	app    *app.App
	server *httptest.Server
	client *http.Client
}

func newFlow(t *testing.T, env *testsupport.Env) *flow {
	t.Helper()
	application, err := app.New(app.Dependencies{
		DB: env.DB, Store: env.Store, Processor: env.Processor, Diarizer: env.Diarizer, Transcriber: env.Transcriber,
		Describer: env.Describer, Writer: env.Writer, Finder: env.Finder, Answerer: env.Answerer, Hasher: env.Hasher,
		Random: rand.Reader, Now: time.Now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := application.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(application.Stop)
	server := httptest.NewServer(application.Handler())
	t.Cleanup(server.Close)
	jar, _ := cookiejar.New(nil)
	return &flow{t: t, env: env, app: application, server: server, client: &http.Client{Jar: jar}}
}

func (f *flow) do(method, path string, payload any) (int, map[string]any) {
	f.t.Helper()
	var body io.Reader
	if payload != nil {
		raw, _ := json.Marshal(payload)
		body = bytes.NewReader(raw)
	}
	request, _ := http.NewRequest(method, f.server.URL+path, body)
	if payload != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := f.client.Do(request)
	if err != nil {
		f.t.Fatal(err)
	}
	defer response.Body.Close()
	raw, _ := io.ReadAll(response.Body)
	var decoded map[string]any
	_ = json.Unmarshal(raw, &decoded)
	return response.StatusCode, decoded
}

func (f *flow) upload(title string) map[string]any {
	f.t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	_ = writer.WriteField("title", title)
	_ = writer.WriteField("source", "upload")
	part, _ := writer.CreateFormFile("file", "reunion.mp4")
	_, _ = part.Write([]byte("recording"))
	_ = writer.Close()
	request, _ := http.NewRequest(http.MethodPost, f.server.URL+"/meetings", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response, err := f.client.Do(request)
	if err != nil {
		f.t.Fatal(err)
	}
	defer response.Body.Close()
	raw, _ := io.ReadAll(response.Body)
	if response.StatusCode != http.StatusCreated {
		f.t.Fatalf("upload = %d %s", response.StatusCode, raw)
	}
	var decoded map[string]any
	_ = json.Unmarshal(raw, &decoded)
	return decoded
}

func (f *flow) waitFor(path, status string) map[string]any {
	f.t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		_, meeting := f.do(http.MethodGet, path, nil)
		if meeting["status"] == status {
			return meeting
		}
		time.Sleep(50 * time.Millisecond)
	}
	f.t.Fatalf("%s never reached %s", path, status)
	return nil
}

func configure(env *testsupport.Env) {
	env.Diarizer.Turns = []domain.SpeechTurn{{StartMs: 0, EndMs: 5000, Group: 0}, {StartMs: 10000, EndMs: 15000, Group: 1}}
	env.Transcriber.Words = append(testsupport.Words("Hola", "soy", "Lucía."), testsupport.WordsFrom(10000, "Hola", "Lucía,", "yo", "soy", "Martín.")...)
	env.Processor.Scores = []domain.SceneScore{{AtMs: 20000, Score: 0.4}}
	env.Describer.Visible = "Ventas Q3: 1.240 unidades"
	env.Writer.Build = func(input domain.NotesInput) domain.NotesDraft {
		first, second := input.Digest.Segments[0], input.Digest.Segments[1]
		return domain.NotesDraft{
			Summary:     "Se presentaron " + domain.SpeakerMarker(first.SpeakerID) + " y " + domain.SpeakerMarker(second.SpeakerID) + ".",
			Chapters:    []domain.ChapterDraft{{Title: "Presentaciones", Summary: "Se presentan.", SegmentID: first.ID}},
			Tasks:       []domain.TaskDraft{{Text: "Enviar el informe.", OwnerSpeakerID: &first.SpeakerID, DueOn: "2026-12-15", DueText: "el lunes", SegmentID: &second.ID}},
			Suggestions: []domain.SuggestionDraft{{SpeakerID: first.SpeakerID, Name: "Lucía", SegmentID: first.ID}},
			Questions:   []string{"¿Quién se presentó?"},
		}
	}
	env.Answerer.Chunks = []string{"Se presentaron dos personas."}
}

func TestProductFlowFromUploadToAnswers(t *testing.T) {
	env := testsupport.NewEnv(t)
	configure(env)
	f := newFlow(t, env)
	status, _ := f.do(http.MethodPost, "/auth/signup", map[string]string{"name": "Ana", "email": "ana@example.com", "password": "secret-123"})
	if status != http.StatusCreated {
		t.Fatalf("signup = %d", status)
	}
	created := f.upload("Reunión de ventas")
	path := "/meetings/" + formatID(created["id"])
	ready := f.waitFor(path, "ready")
	if ready["stage"] != nil || ready["has_speech"] != true || len(ready["speakers"].([]any)) != 2 || ready["notes_stale"] != false {
		t.Fatalf("meeting = %v", ready)
	}
	_, transcript := f.do(http.MethodGet, path+"/transcript", nil)
	if len(transcript["items"].([]any)) != 2 {
		t.Fatalf("transcript = %v", transcript)
	}
	_, notes := f.do(http.MethodGet, path+"/notes", nil)
	if !strings.Contains(notes["summary"].(string), "Hablante 1") || len(notes["tasks"].([]any)) != 1 {
		t.Fatalf("notes = %v", notes)
	}
	_, speakers := f.do(http.MethodGet, path+"/speakers", nil)
	first := speakers["items"].([]any)[0].(map[string]any)
	suggestion := first["suggestions"].([]any)[0].(map[string]any)
	accept := path + "/speakers/" + formatID(first["id"]) + "/suggestions/" + formatID(suggestion["id"]) + "/accept"
	if status, named := f.do(http.MethodPost, accept, nil); status != http.StatusOK || named["name"] != "Lucía" {
		t.Fatalf("accept = %d %v", status, named)
	}
	_, notes = f.do(http.MethodGet, path+"/notes", nil)
	if !strings.Contains(notes["summary"].(string), "Lucía") {
		t.Fatalf("names are resolved on read: %v", notes["summary"])
	}
	_, search := f.do(http.MethodGet, "/search?q=ventas", nil)
	if len(search["items"].([]any)) == 0 {
		t.Fatalf("search = %v", search)
	}
	if status, _ := f.do(http.MethodPost, path+"/notes/regenerate", nil); status != http.StatusAccepted {
		t.Fatalf("regenerate = %d", status)
	}
	f.waitFor(path, "ready")
	clipStatus, clipBody := f.do(http.MethodPost, path+"/clips", map[string]any{
		"title": "Presentación",
		"start": map[string]any{"segment_id": firstSegment(transcript), "word": 0},
		"end":   map[string]any{"segment_id": firstSegment(transcript), "word": 2},
	})
	if clipStatus != http.StatusBadRequest {
		t.Fatalf("a clip shorter than 5 seconds is refused: %d %v", clipStatus, clipBody)
	}
	segments := transcript["items"].([]any)
	clipStatus, clipBody = f.do(http.MethodPost, path+"/clips", map[string]any{
		"title": "Presentación",
		"start": map[string]any{"segment_id": firstSegment(transcript), "word": 0},
		"end":   map[string]any{"segment_id": segments[1].(map[string]any)["id"], "word": 4},
	})
	if clipStatus != http.StatusAccepted {
		t.Fatalf("clip = %d %v", clipStatus, clipBody)
	}
	clipPath := path + "/clips/" + formatID(clipBody["id"])
	f.waitFor(clipPath, "ready")
	if len(env.Processor.LastRender.Cues) == 0 {
		t.Fatal("the clip was rendered with subtitles")
	}
}

func firstSegment(transcript map[string]any) any {
	return transcript["items"].([]any)[0].(map[string]any)["id"]
}

func formatID(value any) string {
	return strings.TrimSuffix(strings.TrimSpace(jsonString(value)), ".0")
}

func jsonString(value any) string {
	raw, _ := json.Marshal(value)
	return string(raw)
}

func TestFailedMeetingRetriesFromItsStage(t *testing.T) {
	env := testsupport.NewEnv(t)
	configure(env)
	env.Writer.Err = testsupport.ErrInjected
	f := newFlow(t, env)
	f.do(http.MethodPost, "/auth/signup", map[string]string{"name": "Ana", "email": "ana@example.com", "password": "secret-123"})
	created := f.upload("Falla")
	path := "/meetings/" + formatID(created["id"])
	failed := f.waitFor(path, "failed")
	if failed["failure"].(map[string]any)["stage"] != "notes" || failed["can"].(map[string]any)["retry"] != true {
		t.Fatalf("meeting = %v", failed)
	}
	_, transcript := f.do(http.MethodGet, path+"/transcript", nil)
	if len(transcript["items"].([]any)) == 0 {
		t.Fatal("the transcript stays visible after a notes failure")
	}
	env.Writer.Err = nil
	if status, _ := f.do(http.MethodPost, path+"/retry", nil); status != http.StatusAccepted {
		t.Fatalf("retry = %d", status)
	}
	f.waitFor(path, "ready")
}

func TestStartupResumesWhatWasProcessing(t *testing.T) {
	env := testsupport.NewEnv(t)
	configure(env)
	account := env.Account(t, "ana@example.com")
	pending := env.Uploaded(t, account.ID, "Interrumpida", true, true)
	f := newFlow(t, env)
	f.do(http.MethodPost, "/auth/login", map[string]string{"email": "ana@example.com", "password": "secret-123"})
	f.waitFor("/meetings/"+formatID(float64(pending.ID)), "ready")
}
