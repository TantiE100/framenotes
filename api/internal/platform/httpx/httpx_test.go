package httpx

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"framenotes/api/internal/platform/failure"
)

var open = Access{}

func serve(handler http.Handler, method, path string, body string, headers map[string]string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func decodeError(t *testing.T, recorder *httptest.ResponseRecorder) ErrorBody {
	t.Helper()
	var body ErrorBody
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error body %q: %v", recorder.Body.String(), err)
	}
	return body
}

func TestDecodeJSON(t *testing.T) {
	var target struct {
		Name string `json:"name"`
	}
	cases := map[string]bool{
		`{"name":"Ana"}`:                true,
		`{"name":"Ana","extra":true}`:   false,
		`{"name":"Ana"}{"name":"Luis"}`: false,
		`not json`:                      false,
	}
	for body, valid := range cases {
		err := DecodeJSON(httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)), &target)
		if (err == nil) != valid {
			t.Fatalf("body %q: expected valid=%v, got %v", body, valid, err)
		}
	}
}

func TestWriteErrorUsesTypeCodeAndRetryAfter(t *testing.T) {
	recorder := httptest.NewRecorder()
	WriteError(recorder, httptest.NewRequest(http.MethodGet, "/", nil), failure.TooManyRequests("Espera.").WithRetryAfter(90*time.Second))
	body := decodeError(t, recorder)
	if recorder.Code != http.StatusTooManyRequests || body.Code != failure.CodeTooManyRequests || recorder.Header().Get("Retry-After") != "90" {
		t.Fatalf("unexpected response: %d %+v %q", recorder.Code, body, recorder.Header().Get("Retry-After"))
	}
	recorder = httptest.NewRecorder()
	WriteError(recorder, httptest.NewRequest(http.MethodGet, "/", nil), errors.New("boom"))
	if recorder.Code != http.StatusInternalServerError || decodeError(t, recorder).Code != failure.CodeInternal {
		t.Fatal("unknown errors must be 500 with internal_error")
	}
}

func TestWriteErrorNamesTheFieldOnlyWhenThereIsOne(t *testing.T) {
	recorder := httptest.NewRecorder()
	WriteError(recorder, httptest.NewRequest(http.MethodPut, "/", nil), failure.Invalid("Mal.").WithField("pump_on_pct"))
	if body := decodeError(t, recorder); body.Field != "pump_on_pct" || body.Code != failure.CodeInvalidData {
		t.Fatalf("unexpected body: %+v", body)
	}
	recorder = httptest.NewRecorder()
	WriteError(recorder, httptest.NewRequest(http.MethodPut, "/", nil), failure.Invalid("Mal."))
	if strings.Contains(recorder.Body.String(), "field") {
		t.Fatalf("an error without a field must not send one: %s", recorder.Body.String())
	}
}

func TestRouterAppliesAccessPerRoute(t *testing.T) {
	var order []string
	tag := func(name string) Middleware {
		return func(next http.HandlerFunc) http.HandlerFunc {
			return func(w http.ResponseWriter, r *http.Request) {
				order = append(order, name)
				next(w, r)
			}
		}
	}
	router := NewRouter()
	router.Route("/items", func(items *Router) {
		items.Get("/", func(w http.ResponseWriter, _ *http.Request) error {
			return Items(w, []int{1})
		}, open)
		items.Get("/{id}", func(w http.ResponseWriter, r *http.Request) error {
			id, err := PathInt(r, "id", failure.NotFound("El recurso no existe."))
			if err != nil {
				return err
			}
			return JSON(w, http.StatusOK, map[string]int64{"id": id})
		}, open)
		items.Delete("/{id}", func(w http.ResponseWriter, _ *http.Request) error {
			return NoContent(w)
		}, Access{tag("authenticate"), tag("authorize")})
	})
	handler := router.Handler()

	if got := serve(handler, http.MethodGet, "/items", "", nil); got.Code != http.StatusOK || strings.TrimSpace(got.Body.String()) != `{"items":[1]}` {
		t.Fatalf("list: got %d %s", got.Code, got.Body.String())
	}
	if got := serve(handler, http.MethodGet, "/items/abc", "", nil); got.Code != http.StatusNotFound {
		t.Fatalf("invalid id: got %d", got.Code)
	}
	if got := serve(handler, http.MethodDelete, "/items/7", "", nil); got.Code != http.StatusNoContent || strings.Join(order, ",") != "authenticate,authorize" {
		t.Fatalf("guarded route: got %d %v", got.Code, order)
	}
}

func TestUnknownRoutesAndMethodsAnswerJSON(t *testing.T) {
	router := NewRouter()
	router.Get("/known", func(w http.ResponseWriter, _ *http.Request) error { return NoContent(w) }, open)
	handler := router.Handler()

	notFound := serve(handler, http.MethodGet, "/unknown", "", nil)
	if notFound.Code != http.StatusNotFound || decodeError(t, notFound).Code != failure.CodeNotFound {
		t.Fatalf("404: got %d %s", notFound.Code, notFound.Body.String())
	}
	notAllowed := serve(handler, http.MethodPut, "/known", "", nil)
	if notAllowed.Code != http.StatusBadRequest || decodeError(t, notAllowed).Code != "method_not_allowed" {
		t.Fatalf("method not allowed: got %d %s", notAllowed.Code, notAllowed.Body.String())
	}
}

func TestRouteWithoutAccessPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("a route without access policy must not be registered")
		}
	}()
	NewRouter().Get("/forgotten", func(http.ResponseWriter, *http.Request) error { return nil }, nil)
}

func TestNoStoreAndRequestID(t *testing.T) {
	router := NewRouter()
	router.Get("/known", func(w http.ResponseWriter, _ *http.Request) error { return NoContent(w) }, open)
	got := serve(router.Handler(), http.MethodGet, "/known", "", nil)
	for name, want := range map[string]string{"Cache-Control": "no-store", "X-Frame-Options": ""} {
		if got.Header().Get(name) != want {
			t.Fatalf("header %s: got %q", name, got.Header().Get(name))
		}
	}
	if len(got.Header().Get(HeaderRequestID)) != 32 {
		t.Fatalf("a request id must be generated, got %q", got.Header().Get(HeaderRequestID))
	}
	kept := serve(router.Handler(), http.MethodGet, "/known", "", map[string]string{HeaderRequestID: "caddy-1234-abcd"})
	if kept.Header().Get(HeaderRequestID) != "caddy-1234-abcd" {
		t.Fatal("a valid incoming request id must be kept")
	}
}

func TestCrossOriginGuard(t *testing.T) {
	router := NewRouter()
	router.Post("/things", func(w http.ResponseWriter, _ *http.Request) error { return NoContent(w) }, open)
	handler := router.Handler()
	jsonHeader := map[string]string{"Content-Type": "application/json; charset=utf-8"}

	if got := serve(handler, http.MethodPost, "/things", `{}`, jsonHeader); got.Code != http.StatusNoContent {
		t.Fatalf("json body: got %d", got.Code)
	}
	if got := serve(handler, http.MethodPost, "/things", `name=x`, map[string]string{"Content-Type": "application/x-www-form-urlencoded"}); got.Code != http.StatusBadRequest || decodeError(t, got).Code != "body_type" {
		t.Fatalf("form body: got %d %s", got.Code, got.Body.String())
	}
	if got := serve(handler, http.MethodPost, "/things", "", map[string]string{"Origin": "https://evil.example"}); got.Code != http.StatusForbidden || decodeError(t, got).Code != "cross_origin" {
		t.Fatalf("cross origin: got %d %s", got.Code, got.Body.String())
	}
	if got := serve(handler, http.MethodPost, "/things", "", map[string]string{"Origin": "http://example.com"}); got.Code != http.StatusNoContent {
		t.Fatalf("same origin without body: got %d %s", got.Code, got.Body.String())
	}
}

func TestRateLimitMiddleware(t *testing.T) {
	limiter := limiterFunc(func(key string) (bool, time.Duration) { return key != "203.0.113.7", time.Minute })
	router := NewRouter()
	router.Get("/limited", func(w http.ResponseWriter, _ *http.Request) error { return NoContent(w) }, Access{RateLimit(limiter, ClientIP)})
	got := serve(router.Handler(), http.MethodGet, "/limited", "", map[string]string{"X-Forwarded-For": "203.0.113.7"})
	if got.Code != http.StatusTooManyRequests || got.Header().Get("Retry-After") != "60" {
		t.Fatalf("limited request: got %d %q", got.Code, got.Header().Get("Retry-After"))
	}
}

func TestClientIP(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.RemoteAddr = "172.18.0.5:41000"
	if got := ClientIP(request); got != "172.18.0.5" {
		t.Fatalf("remote address: got %s", got)
	}
	request.Header.Set("X-Forwarded-For", "198.51.100.1, 203.0.113.9")
	if got := ClientIP(request); got != "203.0.113.9" {
		t.Fatalf("forwarded: got %s", got)
	}
}

func TestClientIPCountsAnIPv6HostByItsSlash64(t *testing.T) {
	cases := []struct{ remote, forwarded, want string }{
		{"[2001:db8:1:2:aaaa:bbbb:cccc:dddd]:41000", "", "2001:db8:1:2::/64"},
		{"[2001:db8:1:2:1111:2222:3333:4444]:41000", "", "2001:db8:1:2::/64"},
		{"[2001:db8:1:3::1]:41000", "", "2001:db8:1:3::/64"},
		{"172.18.0.5:41000", "2001:db8:9:9:5:6:7:8", "2001:db8:9:9::/64"},
		{"172.18.0.5:41000", "198.51.100.1, 2001:db8:9:9:ffff::1", "2001:db8:9:9::/64"},
		{"172.18.0.5:41000", "::ffff:203.0.113.9", "::ffff:203.0.113.9"},
		{"172.18.0.5:41000", "not-an-address", "not-an-address"},
		{"203.0.113.9", "", "203.0.113.9"},
	}
	for _, c := range cases {
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.RemoteAddr = c.remote
		if c.forwarded != "" {
			request.Header.Set("X-Forwarded-For", c.forwarded)
		}
		if got := ClientIP(request); got != c.want {
			t.Errorf("remote %q forwarded %q: got %s, want %s", c.remote, c.forwarded, got, c.want)
		}
	}
}

type limiterFunc func(key string) (bool, time.Duration)

func (f limiterFunc) Allow(key string) (bool, time.Duration) { return f(key) }

func TestResponsesAndPutRoutes(t *testing.T) {
	router := NewRouter()
	router.Put("/things/{id}", func(w http.ResponseWriter, r *http.Request) error {
		id, err := PathInt(r, "id", failure.NotFound("missing").WithCode("thing_not_found"))
		if err != nil {
			return err
		}
		return Created(w, "/things/1", map[string]int64{"id": id})
	}, open)
	router.Get("/things", func(w http.ResponseWriter, r *http.Request) error {
		return Items[int](w, nil)
	}, open)
	router.Get("/panic", func(w http.ResponseWriter, r *http.Request) error { panic("boom") }, open)
	created := serve(router.Handler(), http.MethodPut, "/things/7", "{}", map[string]string{"Content-Type": "application/json"})
	if created.Code != http.StatusCreated || created.Header().Get("Location") != "/things/1" || !strings.Contains(created.Body.String(), `"id":7`) {
		t.Fatalf("created: %d %v %s", created.Code, created.Header(), created.Body)
	}
	if missing := serve(router.Handler(), http.MethodPut, "/things/abc", "{}", map[string]string{"Content-Type": "application/json"}); decodeError(t, missing).Code != "thing_not_found" {
		t.Fatalf("a bad id is the resource not found: %s", missing.Body)
	}
	if list := serve(router.Handler(), http.MethodGet, "/things", "", nil); strings.TrimSpace(list.Body.String()) != `{"items":[]}` {
		t.Fatalf("an empty list is an empty array, not null: %s", list.Body)
	}
	if crashed := serve(router.Handler(), http.MethodGet, "/panic", "", nil); crashed.Code != http.StatusInternalServerError || decodeError(t, crashed).Code != "internal_error" {
		t.Fatalf("a panic answers 500 internal_error: %d %s", crashed.Code, crashed.Body)
	}
}

func TestIsHTTPS(t *testing.T) {
	plain := httptest.NewRequest(http.MethodGet, "/", nil)
	proxied := httptest.NewRequest(http.MethodGet, "/", nil)
	proxied.Header.Set("X-Forwarded-Proto", "https")
	if IsHTTPS(plain) || !IsHTTPS(proxied) {
		t.Fatal("HTTPS is detected from the proxy header")
	}
}

func TestCrossOriginGuardAcceptsAFileUpload(t *testing.T) {
	router := NewRouter()
	router.Post("/uploads", func(w http.ResponseWriter, _ *http.Request) error { return NoContent(w) }, open)
	got := serve(router.Handler(), http.MethodPost, "/uploads", "--x--", map[string]string{"Content-Type": "multipart/form-data; boundary=x"})
	if got.Code != http.StatusNoContent {
		t.Fatalf("a multipart body is allowed, got %d %s", got.Code, got.Body.String())
	}
}
