package app_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"framenotes/api/internal/app"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/infrastructure/outbound/bcrypt"
	"framenotes/api/internal/infrastructure/outbound/filesystem"
	"framenotes/api/internal/platform/database/databasetest"
	"framenotes/api/internal/testsupport"
)

const (
	notAVideo  = "this is not a video"
	waitFor    = 15 * time.Second
	tickEvery  = 20 * time.Millisecond
	videoBytes = "0123456789abcdefghijklmnopqrstuvwxyz"
)

var errUnreadable = errors.New("the file is not a video")

type files struct{}

func (files) Probe(_ context.Context, path string) (domain.MediaInfo, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return domain.MediaInfo{}, err
	}
	if string(content) == notAVideo {
		return domain.MediaInfo{}, errUnreadable
	}
	return testsupport.ValidInfo(), nil
}

func put(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o640)
}

func (files) Normalize(_ context.Context, source, target string, _ domain.MediaInfo) error {
	content, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	return put(target, string(content))
}

func (files) Poster(_ context.Context, _, target string, atMs int64) error {
	return put(target, fmt.Sprintf("poster@%d", atMs))
}

func (files) Waveform(_ context.Context, _ string, _ int) ([]float64, error) {
	return domain.FlatWaveform(), nil
}

func (files) ExtractAudio(_ context.Context, _, target string) error {
	return put(target, "audio")
}

func (files) Frame(_ context.Context, video string, atMs int64, target string) error {
	return put(target, fmt.Sprintf("frame@%d of %s", atMs, filepath.Base(filepath.Dir(video))))
}

type speech struct{}

func (speech) Transcribe(context.Context, string) ([]domain.TranscriptSegment, error) {
	return []domain.TranscriptSegment{{StartMs: 0, EndMs: 2000, Text: "Bienvenidos a nuestro spot."}}, nil
}

type world struct {
	t         *testing.T
	url       string
	password  string
	writer    *testsupport.Writer
	verifier  *testsupport.Verifier
	assistant *testsupport.Assistant
}

type client struct {
	w    *world
	http *http.Client
}

type answer struct {
	status int
	header http.Header
	raw    []byte
	body   map[string]any
}

func newWorld(t *testing.T) *world {
	t.Helper()
	db := databasetest.NewDB(t)
	w := &world{t: t, writer: testsupport.NewWriter(), verifier: testsupport.NewVerifier(), assistant: testsupport.NewAssistant()}
	application, err := app.New(app.Dependencies{
		DB: db, Media: filesystem.NewStore(t.TempDir()), Processor: files{}, Transcriber: speech{},
		Writer: w.writer, Verifier: w.verifier, Assistant: w.assistant, BcryptCost: bcrypt.MinCost, Random: rand.Reader,
	})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	if err := application.Start(context.Background()); err != nil {
		t.Fatalf("start: %v", err)
	}
	t.Cleanup(application.Stop)
	server := httptest.NewServer(application.Handler())
	t.Cleanup(server.Close)
	w.url = server.URL

	var output bytes.Buffer
	if err := app.CreateEditor(context.Background(), app.EditorDependencies{DB: db, BcryptCost: bcrypt.MinCost, Random: rand.Reader, Output: &output}, "ana@example.com", "Ana Rivera"); err != nil {
		t.Fatalf("create editor: %v", err)
	}
	_, password, _ := strings.Cut(output.String(), "Contraseña: ")
	w.password = strings.TrimSpace(password)
	return w
}

func (w *world) client() *client {
	jar, _ := cookiejar.New(nil)
	return &client{w: w, http: &http.Client{Jar: jar}}
}

func (w *world) editor() *client {
	c := w.client()
	got := c.send(http.MethodPost, "/auth/login", map[string]string{"email": "ana@example.com", "password": w.password}, nil)
	if got.status != http.StatusOK {
		w.t.Fatalf("login: %d %s", got.status, got.raw)
	}
	return c
}

func (c *client) send(method, path string, body any, header map[string]string) answer {
	c.w.t.Helper()
	var payload io.Reader
	contentType := ""
	switch typed := body.(type) {
	case nil:
	case []byte:
		payload = bytes.NewReader(typed)
	default:
		encoded, _ := json.Marshal(typed)
		payload, contentType = bytes.NewReader(encoded), "application/json"
	}
	request, _ := http.NewRequest(method, c.w.url+path, payload)
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	for name, value := range header {
		request.Header.Set(name, value)
	}
	response, err := c.http.Do(request)
	if err != nil {
		c.w.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer response.Body.Close()
	raw, _ := io.ReadAll(response.Body)
	result := answer{status: response.StatusCode, header: response.Header, raw: raw}
	json.Unmarshal(raw, &result.body)
	return result
}

func (c *client) expect(status int, method, path string, body any) answer {
	c.w.t.Helper()
	got := c.send(method, path, body, nil)
	if got.status != status {
		c.w.t.Fatalf("%s %s: expected %d, got %d %s", method, path, status, got.status, got.raw)
	}
	return got
}

func (c *client) upload(path, content string) answer {
	var payload bytes.Buffer
	form := multipart.NewWriter(&payload)
	part, _ := form.CreateFormFile("file", "spot.mp4")
	part.Write([]byte(content))
	form.Close()
	return c.send(http.MethodPost, path, payload.Bytes(), map[string]string{"Content-Type": form.FormDataContentType()})
}

func eventually(t *testing.T, what string, check func() bool) {
	t.Helper()
	deadline := time.Now().Add(waitFor)
	for !check() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(tickEvery)
	}
}

func (c *client) waitVersion(base string, number int, status string) answer {
	c.w.t.Helper()
	var last answer
	eventually(c.w.t, fmt.Sprintf("version %d to be %s", number, status), func() bool {
		last = c.send(http.MethodGet, fmt.Sprintf("%s/versions/%d", base, number), nil, nil)
		return last.body["status"] == status
	})
	return last
}

func (c *client) waitTasks(base string, number int, status string) answer {
	c.w.t.Helper()
	var last answer
	eventually(c.w.t, "tasks to be "+status, func() bool {
		last = c.send(http.MethodGet, fmt.Sprintf("%s/versions/%d/tasks", base, number), nil, nil)
		return last.body["tasks_status"] == status
	})
	return last
}

func TestTheWholeFlowOfAProject(t *testing.T) {
	w := newWorld(t)
	editor, client := w.editor(), w.client()

	created := editor.expect(http.StatusCreated, http.MethodPost, "/projects", map[string]string{"name": "Spot de lanzamiento", "client": "Café Andino"})
	editorBase := fmt.Sprintf("/projects/%d", int64(created.body["id"].(float64)))
	reviewBase := "/reviews/" + created.body["review_token"].(string)

	if got := editor.upload(editorBase+"/versions", notAVideo); got.status != http.StatusAccepted {
		t.Fatalf("upload of a broken file: %d %s", got.status, got.raw)
	}
	failed := editor.waitVersion(editorBase, 1, "failed")
	if failed.body["failure"] != domain.ErrProcessingUnreadable.Message {
		t.Fatalf("the editor learns why: %s", failed.raw)
	}
	client.expect(http.StatusNotFound, http.MethodGet, reviewBase+"/versions/1", nil)

	if got := editor.upload(editorBase+"/versions", videoBytes); got.status != http.StatusAccepted {
		t.Fatalf("upload: %d %s", got.status, got.raw)
	}
	ready := editor.waitVersion(editorBase, 1, "ready")
	if ready.body["failure"] != nil || ready.body["media"] == nil {
		t.Fatalf("the retry replaces the failed attempt: %s", ready.raw)
	}
	detail := client.expect(http.StatusOK, http.MethodGet, reviewBase, nil)
	if detail.body["status"] != "in_review" || len(detail.body["versions"].([]any)) != 1 || detail.body["review_token"] != nil {
		t.Fatalf("the client sees one version in review: %s", detail.raw)
	}

	part := client.send(http.MethodGet, reviewBase+"/versions/1/video", nil, map[string]string{"Range": "bytes=10-15"})
	if part.status != http.StatusPartialContent || string(part.raw) != "abcdef" {
		t.Fatalf("video range: %d %q", part.status, part.raw)
	}
	subtitles := client.expect(http.StatusOK, http.MethodGet, reviewBase+"/versions/1/subtitles", nil)
	if !strings.Contains(string(subtitles.raw), "00:00:00.000 --> 00:00:02.000\nBienvenidos a nuestro spot.") {
		t.Fatalf("subtitles: %q", subtitles.raw)
	}
	if transcript := client.expect(http.StatusOK, http.MethodGet, reviewBase+"/versions/1/transcript", nil); len(transcript.body["items"].([]any)) != 1 {
		t.Fatalf("transcript: %s", transcript.raw)
	}
	client.expect(http.StatusOK, http.MethodGet, reviewBase+"/versions/1/poster", nil)

	for _, comment := range []map[string]any{
		{"frame": 30, "author": "Lucía Rojas", "body": "El logo se ve chico"},
		{"frame": 60, "author": "Lucía Rojas", "body": "Sube el volumen de la música"},
	} {
		client.expect(http.StatusCreated, http.MethodPost, reviewBase+"/versions/1/comments", comment)
	}
	client.expect(http.StatusOK, http.MethodPost, reviewBase+"/versions/1/decision", map[string]string{"decision": "changes_requested", "author": "Lucía Rojas"})
	board := client.waitTasks(reviewBase, 1, "ready")
	if len(board.body["tasks"].([]any)) != 2 {
		t.Fatalf("every comment became a task: %s", board.raw)
	}
	if inputs := w.writer.Inputs(); len(inputs) != 1 || len(inputs[0].Comments) != 2 || len(inputs[0].Comments[0].Image) == 0 {
		t.Fatalf("the writer received both comments with their frames: %+v", inputs)
	}

	if got := editor.upload(editorBase+"/versions", videoBytes+"-v2"); got.status != http.StatusAccepted {
		t.Fatalf("upload of the second version: %d %s", got.status, got.raw)
	}
	editor.waitVersion(editorBase, 2, "ready")
	var verified []any
	eventually(t, "both tasks to be verified in v2", func() bool {
		verified = client.send(http.MethodGet, reviewBase+"/versions/2/tasks", nil, nil).body["tasks"].([]any)
		done := 0
		for _, item := range verified {
			if verification, ok := item.(map[string]any)["verification"].(map[string]any); ok && verification["status"] == "done" {
				done++
			}
		}
		return len(verified) == 2 && done == 2
	})
	if inputs := w.verifier.Inputs(); len(inputs) != 2 || len(inputs[0].BeforeImage) == 0 || len(inputs[0].AfterImage) == 0 {
		t.Fatalf("the verifier compared frames of both versions: %d inputs", len(inputs))
	}
	first := verified[0].(map[string]any)
	taskPath := fmt.Sprintf("%s/versions/2/tasks/%d", reviewBase, int64(first["id"].(float64)))
	if frame := client.expect(http.StatusOK, http.MethodGet, taskPath+"/frames/before", nil); !strings.HasPrefix(string(frame.raw), "frame@") {
		t.Fatalf("before frame: %q", frame.raw)
	}
	client.expect(http.StatusOK, http.MethodGet, taskPath+"/frames/after", nil)

	for _, item := range verified {
		path := fmt.Sprintf("%s/versions/2/tasks/%d/confirmation", reviewBase, int64(item.(map[string]any)["id"].(float64)))
		closed := client.expect(http.StatusOK, http.MethodPut, path, map[string]string{"confirmation": "closed", "author": "Lucía Rojas"})
		if closed.body["status"] != "closed" {
			t.Fatalf("closed: %s", closed.raw)
		}
	}
	approved := client.expect(http.StatusOK, http.MethodPost, reviewBase+"/versions/2/decision", map[string]string{"decision": "approved", "author": "Lucía Rojas"})
	if approved.body["decision"] != "approved" {
		t.Fatalf("approved: %s", approved.raw)
	}
	if status := editor.expect(http.StatusOK, http.MethodGet, editorBase, nil).body["status"]; status != "approved" {
		t.Fatalf("the project is approved: %v", status)
	}
	if got := editor.upload(editorBase+"/versions", videoBytes); got.status != http.StatusConflict || got.body["code"] != "project_approved" {
		t.Fatalf("no uploads after approval: %d %s", got.status, got.raw)
	}

	stream := client.send(http.MethodPost, reviewBase+"/assistant", map[string]any{"messages": []map[string]string{{"role": "user", "content": "¿Qué falta?"}}}, nil)
	if stream.status != http.StatusOK || !strings.HasSuffix(string(stream.raw), "event: done\ndata: {}\n\n") {
		t.Fatalf("assistant: %d %q", stream.status, stream.raw)
	}
	if digests := w.assistant.Digests(); len(digests) != 1 || digests[0].Status != domain.ProjectStatusApproved || len(digests[0].Versions) != 2 || len(digests[0].Tasks) != 2 {
		t.Fatalf("the assistant knows the whole project: %+v", digests)
	}
}
