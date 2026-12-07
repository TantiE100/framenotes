package rest_test

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"framenotes/api/internal/app"
	"framenotes/api/internal/testsupport"
)

type harness struct {
	t      *testing.T
	env    *testsupport.Env
	server *httptest.Server
	app    *app.App
}

type client struct {
	h    *harness
	http *http.Client
	ip   string
}

type result struct {
	status int
	header http.Header
	body   []byte
}

func (r result) json(t *testing.T) map[string]any {
	t.Helper()
	var decoded map[string]any
	if err := json.Unmarshal(r.body, &decoded); err != nil {
		t.Fatalf("body %q is not a JSON object: %v", r.body, err)
	}
	return decoded
}

func (r result) code(t *testing.T) string {
	t.Helper()
	code, _ := r.json(t)["code"].(string)
	return code
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	env := testsupport.NewEnv(t)
	application, err := app.New(app.Dependencies{
		DB: env.DB, Store: env.Store, Processor: env.Processor, Diarizer: env.Diarizer, Transcriber: env.Transcriber,
		Describer: env.Describer, Writer: env.Writer, Finder: env.Finder, Answerer: env.Answerer, Hasher: env.Hasher,
		Random: rand.Reader, Now: env.Clock,
	})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(application.Handler())
	t.Cleanup(server.Close)
	return &harness{t: t, env: env, server: server, app: application}
}

type forwardedIP struct {
	base http.RoundTripper
	ip   string
}

func (f forwardedIP) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("X-Forwarded-For", f.ip)
	return f.base.RoundTrip(r)
}

func (h *harness) client(ip string) *client {
	jar, err := cookiejar.New(nil)
	if err != nil {
		h.t.Fatal(err)
	}
	return &client{h: h, ip: ip, http: &http.Client{Jar: jar, Transport: forwardedIP{base: http.DefaultTransport, ip: ip}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

func (c *client) send(request *http.Request, body []byte, expectation specification, streaming bool) result {
	t := c.h.t
	t.Helper()
	checked := spec.check(request, body)
	spec.expect(t, expectation, checked, request.Method, request.URL.Path)
	response, err := c.http.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if response.Header.Get("X-Request-ID") == "" {
		t.Fatalf("%s %s answered without X-Request-ID", request.Method, request.URL.Path)
	}
	spec.response(t, checked, response.StatusCode, response.Header, raw, streaming)
	return result{status: response.StatusCode, header: response.Header, body: raw}
}

func (c *client) call(method, path string, payload any, headers ...string) result {
	t := c.h.t
	t.Helper()
	var body []byte
	if payload != nil {
		switch value := payload.(type) {
		case string:
			body = []byte(value)
		default:
			var err error
			if body, err = json.Marshal(value); err != nil {
				t.Fatal(err)
			}
		}
	}
	request, err := http.NewRequest(method, c.h.server.URL+path, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if payload != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	for index := 0; index+1 < len(headers); index += 2 {
		request.Header.Set(headers[index], headers[index+1])
	}
	return c.send(request, body, specAny, strings.HasSuffix(path, "/subtitles"))
}

func (c *client) expect(method, path string, payload any, status int, code string) result {
	t := c.h.t
	t.Helper()
	got := c.call(method, path, payload)
	if got.status != status {
		t.Fatalf("%s %s = %d, want %d: %s", method, path, got.status, status, got.body)
	}
	if code != "" && got.code(t) != code {
		t.Fatalf("%s %s code = %q, want %q: %s", method, path, got.code(t), code, got.body)
	}
	return got
}

func (c *client) ok(method, path string, payload any) map[string]any {
	t := c.h.t
	t.Helper()
	got := c.call(method, path, payload)
	if got.status < 200 || got.status > 299 {
		t.Fatalf("%s %s = %d: %s", method, path, got.status, got.body)
	}
	if len(got.body) == 0 {
		return nil
	}
	return got.json(t)
}

func (c *client) stream(path string, payload any) result {
	t := c.h.t
	t.Helper()
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	request, err := http.NewRequest(http.MethodPost, c.h.server.URL+path, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	return c.send(request, body, specValid, true)
}

func (c *client) upload(fields map[string]string, filename, content string) result {
	t := c.h.t
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for _, name := range []string{"title", "source"} {
		if value, found := fields[name]; found {
			if err := writer.WriteField(name, value); err != nil {
				t.Fatal(err)
			}
		}
	}
	if filename != "" {
		part, err := writer.CreateFormFile("file", filename)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request, err := http.NewRequest(http.MethodPost, c.h.server.URL+"/meetings", bytes.NewReader(body.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())
	return c.send(request, body.Bytes(), specAny, false)
}

func (c *client) signup(email string) map[string]any {
	c.h.t.Helper()
	return c.ok(http.MethodPost, "/auth/signup", map[string]string{"name": "Ana", "email": email, "password": "secret-123"})
}

func (h *harness) cookie(c *client) string {
	u, _ := url.Parse(h.server.URL)
	for _, cookie := range c.http.Jar.Cookies(u) {
		if cookie.Name == "session" {
			return cookie.Value
		}
	}
	return ""
}

func asText(raw []byte) string {
	return strings.TrimSpace(string(raw))
}

func (c *client) unlisted(method, path string) result {
	t := c.h.t
	t.Helper()
	request, err := http.NewRequest(method, c.h.server.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	return c.send(request, nil, specUnlisted, false)
}

func jsonDecode(text string, target any) error {
	return json.Unmarshal([]byte(text), target)
}

func (c *client) raw(method, path string) result {
	t := c.h.t
	t.Helper()
	request, err := http.NewRequest(method, c.h.server.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	return c.send(request, nil, specAny, strings.HasSuffix(path, "/subtitles"))
}
