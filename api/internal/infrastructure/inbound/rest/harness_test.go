package rest_test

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
	"sync/atomic"
	"testing"

	"framenotes/api/internal/application/assistant"
	"framenotes/api/internal/application/comment"
	"framenotes/api/internal/application/editor"
	"framenotes/api/internal/application/project"
	"framenotes/api/internal/application/task"
	"framenotes/api/internal/application/verification"
	"framenotes/api/internal/application/version"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/infrastructure/inbound/rest"
	"framenotes/api/internal/infrastructure/outbound/filesystem"
	"framenotes/api/internal/platform/httpx"
	"framenotes/api/internal/platform/session"
	"framenotes/api/internal/testsupport"
)

const (
	editorEmail    = "ana@example.com"
	editorPassword = "7Kq2mXr9TpV4wLz8NcBd"
	videoContent   = "0123456789abcdefghijklmnopqrstuvwxyz"
)

type probe struct {
	down atomic.Bool
}

func (p *probe) Ping(context.Context) error {
	if p.down.Load() {
		return errors.New("database down")
	}
	return nil
}

type server struct {
	t        *testing.T
	url      string
	world    *testsupport.World
	store    *filesystem.Store
	limiters rest.Limiters
	probe    *probe
	clients  int
}

func newServer(t *testing.T) *server {
	t.Helper()
	world := testsupport.NewWorld()
	store := filesystem.NewStore(t.TempDir())
	world.Editors.Seed(domain.EditorProfile{Name: "Ana Rivera", Email: editorEmail}, testsupport.HashOf(editorPassword))

	editors, err := editor.NewUseCase(world.Editors, world.Hasher, rand.Reader)
	if err != nil {
		t.Fatalf("new editor use case: %v", err)
	}
	projects := project.NewUseCase(world.Projects, world.Versions, rand.Reader)
	versions := version.NewUseCase(version.Dependencies{
		Transactor: world.Transactor, Projects: world.Projects, Versions: world.Versions, Comments: world.Comments,
		Tasks: world.Tasks, Verifications: world.Verifications, Transcripts: world.Transcripts,
		Media: store, Processor: world.Processor, Transcriber: world.Transcriber, Queue: world.Queue,
	})
	comments := comment.NewUseCase(comment.Dependencies{Transactor: world.Transactor, Projects: world.Projects, Versions: world.Versions, Comments: world.Comments})
	tasks := task.NewUseCase(task.Dependencies{
		Transactor: world.Transactor, Projects: world.Projects, Versions: world.Versions, Comments: world.Comments,
		Tasks: world.Tasks, Verifications: world.Verifications, Media: store, Processor: world.Processor,
		Writer: world.Writer, Queue: world.Queue,
	})
	checks := verification.NewUseCase(verification.Dependencies{
		Transactor: world.Transactor, Versions: world.Versions, Comments: world.Comments, Tasks: world.Tasks,
		Verifications: world.Verifications, Transcripts: world.Transcripts, Media: store, Processor: world.Processor,
		Verifier: world.Verifier, Queue: world.Queue,
	})
	assistants := assistant.NewUseCase(assistant.Dependencies{
		Projects: world.Projects, Versions: world.Versions, Comments: world.Comments, Tasks: world.Tasks,
		Verifications: world.Verifications, Transcripts: world.Transcripts, Assistant: world.Assistant,
	})
	sessions := session.NewManager(world.Sessions, rest.NewSessionLookup(editors))
	limiters := rest.NewLimiters()
	available := &probe{}
	router := httpx.NewRouter()
	router.TranslateErrors(rest.TranslateFailures)
	rest.RegisterRoutes(router, rest.NewAccess(sessions, limiters, projects), rest.Handlers{
		Health:    rest.NewHealthHandler(),
		Ready:     rest.NewReadyHandler(available),
		Auth:      rest.NewAuthHandler(editors, sessions, limiters.Logins),
		Project:   rest.NewProjectHandler(projects),
		Version:   rest.NewVersionHandler(versions),
		Comment:   rest.NewCommentHandler(comments),
		Task:      rest.NewTaskHandler(tasks, checks),
		Assistant: rest.NewAssistantHandler(assistants),
	})
	httpServer := httptest.NewServer(router.Handler())
	t.Cleanup(httpServer.Close)
	return &server{t: t, url: httpServer.URL, world: world, store: store, limiters: limiters, probe: available}
}

func (s *server) readyVersion(projectID int64, number int) domain.Version {
	s.t.Helper()
	version := s.world.ReadyVersion(projectID, number)
	s.write(s.store.VideoPath(version.ID), videoContent)
	s.write(s.store.PosterPath(version.ID), "poster-bytes")
	return version
}

func (s *server) write(path, content string) {
	s.t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		s.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o640); err != nil {
		s.t.Fatal(err)
	}
}

type client struct {
	s    *server
	http *http.Client
	ip   string
}

type response struct {
	status int
	header http.Header
	raw    []byte
	body   map[string]any
	items  []any
}

func (s *server) client() *client {
	jar, _ := cookiejar.New(nil)
	s.clients++
	return &client{s: s, http: &http.Client{Jar: jar}, ip: fmt.Sprintf("198.51.%d.%d", s.clients/250, s.clients%250+1)}
}

func (s *server) editor() *client {
	c := s.client()
	c.mustDo(http.MethodPost, "/auth/login", map[string]string{"email": editorEmail, "password": editorPassword}, http.StatusOK)
	return c
}

func (c *client) request(method, path string, payload []byte, header map[string]string) *http.Request {
	request, _ := http.NewRequest(method, c.s.url+path, bytes.NewReader(payload))
	request.Header.Set("X-Forwarded-For", c.ip)
	if payload != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	for name, value := range header {
		request.Header.Set(name, value)
	}
	return request
}

func encodeBody(body any) []byte {
	switch typed := body.(type) {
	case nil:
		return nil
	case string:
		return []byte(typed)
	case []byte:
		return typed
	default:
		encoded, _ := json.Marshal(typed)
		return encoded
	}
}

func (c *client) sendExpecting(expectation specification, method, path string, body any, header map[string]string) response {
	c.s.t.Helper()
	payload := encodeBody(body)
	request := c.request(method, path, payload, header)
	checked := spec.check(request, payload)
	spec.expect(c.s.t, expectation, checked, method, path)
	raw, err := c.http.Do(request)
	if err != nil {
		c.s.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer raw.Body.Close()
	answer, err := io.ReadAll(raw.Body)
	if err != nil {
		c.s.t.Fatalf("%s %s: read the answer: %v", method, path, err)
	}
	contentType := raw.Header.Get("Content-Type")
	structured := strings.HasPrefix(contentType, "application/json")
	if expectation != specUnlisted || structured {
		spec.response(c.s.t, checked, raw.StatusCode, raw.Header, answer, !structured)
	}
	result := response{status: raw.StatusCode, header: raw.Header, raw: answer}
	if structured {
		var decoded map[string]any
		json.Unmarshal(answer, &decoded)
		result.body = decoded
		if items, ok := decoded["items"].([]any); ok {
			result.items = items
		}
	}
	return result
}

func (c *client) do(method, path string, body any) response {
	c.s.t.Helper()
	return c.sendExpecting(specValid, method, path, body, nil)
}

func (c *client) doInvalid(method, path string, body any) response {
	c.s.t.Helper()
	return c.sendExpecting(specInvalid, method, path, body, nil)
}

func (c *client) doUnlisted(method, path string) response {
	c.s.t.Helper()
	return c.sendExpecting(specUnlisted, method, path, nil, nil)
}

func (c *client) doWith(method, path string, body any, header map[string]string) response {
	c.s.t.Helper()
	return c.sendExpecting(specValid, method, path, body, header)
}

func (c *client) mustDo(method, path string, body any, status int) response {
	c.s.t.Helper()
	got := c.do(method, path, body)
	if got.status != status {
		c.s.t.Fatalf("%s %s: expected %d, got %d %s", method, path, status, got.status, got.raw)
	}
	return got
}

func (c *client) upload(path, filename, content string) response {
	c.s.t.Helper()
	var payload bytes.Buffer
	writer := multipart.NewWriter(&payload)
	part, _ := writer.CreateFormFile("file", filename)
	part.Write([]byte(content))
	writer.Close()
	return c.doWith(http.MethodPost, path, payload.Bytes(), map[string]string{"Content-Type": writer.FormDataContentType()})
}

func expectError(t *testing.T, got response, status int, code string) {
	t.Helper()
	if got.status != status || got.body["code"] != code || got.body["error"] == "" {
		t.Fatalf("expected %d %s with a message, got %d %s", status, code, got.status, got.raw)
	}
}

func (s *server) project(name string) (domain.Project, string, string) {
	s.t.Helper()
	token, err := domain.NewReviewToken(rand.Reader)
	if err != nil {
		s.t.Fatal(err)
	}
	project := s.world.Projects.Add(domain.Project{Name: name, Client: "Andina Films", ReviewToken: token, CreatedBy: 1})
	return project, fmt.Sprintf("/projects/%d", project.ID), "/reviews/" + token
}

var errUnavailable = errors.New("store unavailable")
