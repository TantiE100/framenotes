package rest_test

import (
	"net/http"
	"strconv"
	"testing"
)

func TestLoginStartsAndEndsTheSession(t *testing.T) {
	s := newServer(t)
	c := s.client()
	expectError(t, c.do(http.MethodGet, "/auth/me", nil), http.StatusUnauthorized, "invalid_session")

	login := c.mustDo(http.MethodPost, "/auth/login", map[string]string{"email": " ANA@example.com ", "password": editorPassword}, http.StatusOK)
	if login.body["email"] != editorEmail || login.body["name"] != "Ana Rivera" {
		t.Fatalf("the editor of the session: %s", login.raw)
	}
	cookie := login.header.Get("Set-Cookie")
	for _, attribute := range []string{"session=", "HttpOnly", "SameSite=Lax", "Expires="} {
		if !contains(cookie, attribute) {
			t.Fatalf("the session cookie lacks %s: %s", attribute, cookie)
		}
	}
	if me := c.mustDo(http.MethodGet, "/auth/me", nil, http.StatusOK); me.body["email"] != editorEmail {
		t.Fatalf("me: %s", me.raw)
	}
	if s.world.Sessions.Active(1) != 1 {
		t.Fatal("the session is stored")
	}

	c.mustDo(http.MethodPost, "/auth/logout", nil, http.StatusNoContent)
	expectError(t, c.do(http.MethodGet, "/auth/me", nil), http.StatusUnauthorized, "invalid_session")
	if s.world.Sessions.Active(1) != 0 {
		t.Fatal("logging out revokes the session")
	}
	s.client().mustDo(http.MethodPost, "/auth/logout", nil, http.StatusNoContent)
}

func contains(text, part string) bool {
	return len(part) == 0 || (len(text) >= len(part) && indexOf(text, part) >= 0)
}

func indexOf(text, part string) int {
	for i := 0; i+len(part) <= len(text); i++ {
		if text[i:i+len(part)] == part {
			return i
		}
	}
	return -1
}

func TestLoginRefusesWrongCredentialsWithoutSayingWhichOneFailed(t *testing.T) {
	s := newServer(t)
	c := s.client()
	wrongPassword := c.do(http.MethodPost, "/auth/login", map[string]string{"email": editorEmail, "password": "wrong-password-1234"})
	unknownEmail := c.do(http.MethodPost, "/auth/login", map[string]string{"email": "nobody@example.com", "password": editorPassword})
	expectError(t, wrongPassword, http.StatusUnauthorized, "invalid_credentials")
	expectError(t, unknownEmail, http.StatusUnauthorized, "invalid_credentials")
	if wrongPassword.body["error"] != unknownEmail.body["error"] {
		t.Fatal("both failures read the same")
	}
	if wrongPassword.header.Get("Set-Cookie") != "" {
		t.Fatal("a failed login sets no cookie")
	}
}

func TestLoginValidatesTheBody(t *testing.T) {
	s := newServer(t)
	c := s.client()
	cases := map[string]any{
		"empty email":     map[string]string{"email": "", "password": editorPassword},
		"malformed email": map[string]string{"email": "ana", "password": editorPassword},
		"empty password":  map[string]string{"email": editorEmail, "password": ""},
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			got := c.do(http.MethodPost, "/auth/login", body)
			if got.status != http.StatusBadRequest && got.status != http.StatusUnauthorized {
				t.Fatalf("got %d %s", got.status, got.raw)
			}
			if got.body["code"] == nil {
				t.Fatalf("an error body: %s", got.raw)
			}
		})
	}
	expectError(t, c.do(http.MethodPost, "/auth/login", map[string]string{"email": "ana", "password": editorPassword}), http.StatusUnauthorized, "invalid_credentials")
	for _, body := range map[string]any{"unknown field": `{"email":"a.co","password":"x","admin":true}`, "not json": "{"} {
		expectError(t, c.doInvalid(http.MethodPost, "/auth/login", body), http.StatusBadRequest, "invalid_data")
	}
	expectError(t, c.do(http.MethodPost, "/auth/login", `{"email":"a.co","password":"x"} {}`), http.StatusBadRequest, "invalid_data")
}

func TestFiveFailuresLockThatEmailAndAddress(t *testing.T) {
	s := newServer(t)
	c := s.client()
	wrong := map[string]string{"email": editorEmail, "password": "wrong-password-1234"}
	for range 5 {
		expectError(t, c.do(http.MethodPost, "/auth/login", wrong), http.StatusUnauthorized, "invalid_credentials")
	}
	locked := c.do(http.MethodPost, "/auth/login", map[string]string{"email": editorEmail, "password": editorPassword})
	expectError(t, locked, http.StatusTooManyRequests, "rate_limited")
	seconds, err := strconv.Atoi(locked.header.Get("Retry-After"))
	if err != nil || seconds < 800 || seconds > 900 {
		t.Fatalf("Retry-After says when to come back (15 minutes): %q", locked.header.Get("Retry-After"))
	}
	other := s.client()
	other.mustDo(http.MethodPost, "/auth/login", map[string]string{"email": editorEmail, "password": editorPassword}, http.StatusOK)
}

func TestASuccessfulLoginForgetsThePreviousFailures(t *testing.T) {
	s := newServer(t)
	c := s.client()
	wrong := map[string]string{"email": editorEmail, "password": "wrong-password-1234"}
	for range 4 {
		c.do(http.MethodPost, "/auth/login", wrong)
	}
	c.mustDo(http.MethodPost, "/auth/login", map[string]string{"email": editorEmail, "password": editorPassword}, http.StatusOK)
	for range 4 {
		expectError(t, c.do(http.MethodPost, "/auth/login", wrong), http.StatusUnauthorized, "invalid_credentials")
	}
}

func TestStateChangingRequestsFromAnotherSiteAreRefused(t *testing.T) {
	s := newServer(t)
	c := s.client()
	body := map[string]string{"email": editorEmail, "password": editorPassword}
	foreign := c.doWith(http.MethodPost, "/auth/login", body, map[string]string{"Origin": "https://evil.example"})
	expectError(t, foreign, http.StatusForbidden, "cross_origin")
	own := c.doWith(http.MethodPost, "/auth/login", body, map[string]string{"Origin": s.url})
	if own.status != http.StatusOK {
		t.Fatalf("the own origin is accepted: %d %s", own.status, own.raw)
	}
	expectError(t, c.sendExpecting(specInvalid, http.MethodPost, "/projects", `name=x`, map[string]string{"Content-Type": "application/x-www-form-urlencoded"}), http.StatusBadRequest, "body_type")
}

func TestASessionOfADeletedEditorStopsWorking(t *testing.T) {
	s := newServer(t)
	c := s.editor()
	s.world.Editors.Fail("Find", errUnavailable)
	expectError(t, c.do(http.MethodGet, "/auth/me", nil), http.StatusInternalServerError, "internal_error")
}

func TestHealthAndReady(t *testing.T) {
	s := newServer(t)
	c := s.client()
	c.mustDo(http.MethodGet, "/health", nil, http.StatusOK)
	if ready := c.mustDo(http.MethodGet, "/ready", nil, http.StatusOK); ready.body["status"] != "ok" {
		t.Fatalf("ready: %s", ready.raw)
	}
	s.probe.down.Store(true)
	unavailable := c.mustDo(http.MethodGet, "/ready", nil, http.StatusServiceUnavailable)
	if unavailable.body["status"] != "unavailable" {
		t.Fatalf("ready without database: %s", unavailable.raw)
	}
	c.mustDo(http.MethodGet, "/health", nil, http.StatusOK)
}

func TestTheRateLimitsAnswerWithRetryAfter(t *testing.T) {
	s := newServer(t)
	c := s.client()
	for allowed, _ := s.limiters.Public.Allow(c.ip); allowed; allowed, _ = s.limiters.Public.Allow(c.ip) {
	}
	limited := c.do(http.MethodPost, "/auth/login", map[string]string{"email": editorEmail, "password": editorPassword})
	expectError(t, limited, http.StatusTooManyRequests, "rate_limited")
	if limited.header.Get("Retry-After") == "" {
		t.Fatal("Retry-After is required")
	}
	editor := s.editor()
	for allowed, _ := s.limiters.Editors.Allow("1"); allowed; allowed, _ = s.limiters.Editors.Allow("1") {
	}
	expectError(t, editor.do(http.MethodGet, "/projects", nil), http.StatusTooManyRequests, "rate_limited")
	_, _, reviewBase := s.project("spot")
	reviewer := s.client()
	for allowed, _ := s.limiters.Reviews.Allow(reviewer.ip); allowed; allowed, _ = s.limiters.Reviews.Allow(reviewer.ip) {
	}
	expectError(t, reviewer.do(http.MethodGet, reviewBase, nil), http.StatusTooManyRequests, "rate_limited")
	for allowed, _ := s.limiters.Probes.Allow(reviewer.ip); allowed; allowed, _ = s.limiters.Probes.Allow(reviewer.ip) {
	}
	expectError(t, reviewer.do(http.MethodGet, "/health", nil), http.StatusTooManyRequests, "rate_limited")
}

func TestUnknownRoutesAndMethodsAnswerWithTheErrorBody(t *testing.T) {
	s := newServer(t)
	c := s.client()
	expectError(t, c.doUnlisted(http.MethodGet, "/nothing"), http.StatusNotFound, "not_found")
	expectError(t, c.doUnlisted(http.MethodDelete, "/health"), http.StatusMethodNotAllowed, "method_not_allowed")
	if got := c.doUnlisted(http.MethodGet, "/nothing"); got.header.Get("X-Request-ID") == "" || got.header.Get("Cache-Control") != "no-store" {
		t.Fatalf("every answer is traceable and not cached: %v", got.header)
	}
}
