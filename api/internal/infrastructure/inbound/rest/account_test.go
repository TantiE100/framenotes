package rest_test

import (
	"net/http"
	"strings"
	"testing"
)

func TestSignupStartsASessionAndRejectsDuplicates(t *testing.T) {
	h := newHarness(t)
	c := h.client("203.0.113.1")
	created := c.signup("ana@example.com")
	if created["email"] != "ana@example.com" || created["name"] != "Ana" {
		t.Fatalf("account = %v", created)
	}
	if h.cookie(c) == "" {
		t.Fatal("signup sets the session cookie")
	}
	me := c.ok(http.MethodGet, "/auth/me", nil)
	if me["id"] != created["id"] {
		t.Fatalf("me = %v", me)
	}
	got := c.expect(http.MethodPost, "/auth/signup", map[string]string{"name": "Ana", "email": "ANA@example.com", "password": "secret-123"}, http.StatusConflict, "email_taken")
	if got.json(t)["field"] != "email" {
		t.Fatalf("body = %s", got.body)
	}
	if location := c.call(http.MethodPost, "/auth/signup", map[string]string{"name": "B", "email": "b@example.com", "password": "secret-123"}).header.Get("Location"); location != "/api/auth/me" {
		t.Fatalf("location = %q", location)
	}
}

func TestSignupValidation(t *testing.T) {
	h := newHarness(t)
	c := h.client("203.0.113.2")
	cases := []struct {
		name    string
		payload any
		field   string
	}{
		{"short password", map[string]string{"name": "Ana", "email": "a@example.com", "password": "short"}, "password"},
		{"bad email", map[string]string{"name": "Ana", "email": "nope", "password": "secret-123"}, "email"},
		{"empty name", map[string]string{"name": " ", "email": "a@example.com", "password": "secret-123"}, "name"},
		{"unknown field", `{"name":"Ana","email":"a@example.com","password":"secret-123","role":"admin"}`, ""},
		{"not json", `{`, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := c.expect(http.MethodPost, "/auth/signup", tc.payload, http.StatusBadRequest, "invalid_data")
			if tc.field != "" && got.json(t)["field"] != tc.field {
				t.Fatalf("body = %s", got.body)
			}
		})
	}
}

func TestLoginAndLogout(t *testing.T) {
	h := newHarness(t)
	signer := h.client("203.0.113.3")
	signer.signup("ana@example.com")
	c := h.client("203.0.113.4")
	c.expect(http.MethodPost, "/auth/login", map[string]string{"email": "ana@example.com", "password": "wrong-pass"}, http.StatusUnauthorized, "invalid_credentials")
	c.expect(http.MethodPost, "/auth/login", map[string]string{"email": "nobody@example.com", "password": "secret-123"}, http.StatusUnauthorized, "invalid_credentials")
	c.expect(http.MethodGet, "/auth/me", nil, http.StatusUnauthorized, "invalid_session")
	c.ok(http.MethodPost, "/auth/login", map[string]string{"email": "ANA@example.com", "password": "secret-123"})
	c.ok(http.MethodGet, "/auth/me", nil)
	c.expect(http.MethodPost, "/auth/logout", nil, http.StatusNoContent, "")
	c.expect(http.MethodGet, "/auth/me", nil, http.StatusUnauthorized, "invalid_session")
	c.expect(http.MethodPost, "/auth/logout", nil, http.StatusNoContent, "")
}

func TestLoginLocksAfterFiveFailures(t *testing.T) {
	h := newHarness(t)
	h.client("203.0.113.5").signup("ana@example.com")
	c := h.client("203.0.113.6")
	for range 5 {
		c.expect(http.MethodPost, "/auth/login", map[string]string{"email": "ana@example.com", "password": "wrong-pass"}, http.StatusUnauthorized, "invalid_credentials")
	}
	got := c.expect(http.MethodPost, "/auth/login", map[string]string{"email": "ana@example.com", "password": "secret-123"}, http.StatusTooManyRequests, "rate_limited")
	if got.header.Get("Retry-After") == "" {
		t.Fatal("429 carries Retry-After")
	}
	other := h.client("203.0.113.7")
	other.ok(http.MethodPost, "/auth/login", map[string]string{"email": "ana@example.com", "password": "secret-123"})
}

func TestPublicRoutesAreRateLimitedPerIP(t *testing.T) {
	h := newHarness(t)
	c := h.client("203.0.113.8")
	for range 10 {
		c.call(http.MethodPost, "/auth/logout", nil)
	}
	got := c.expect(http.MethodPost, "/auth/logout", nil, http.StatusTooManyRequests, "rate_limited")
	if got.header.Get("Retry-After") == "" {
		t.Fatal("429 carries Retry-After")
	}
	h.client("203.0.113.9").expect(http.MethodPost, "/auth/logout", nil, http.StatusNoContent, "")
}

func TestStateChangesFromAnotherOriginAreRefused(t *testing.T) {
	h := newHarness(t)
	c := h.client("203.0.113.10")
	c.expect(http.MethodPost, "/auth/signup", map[string]string{"name": "Ana", "email": "a@example.com", "password": "secret-123"}, http.StatusCreated, "")
	got := c.call(http.MethodPost, "/auth/logout", nil, "Origin", "https://evil.example.com")
	if got.status != http.StatusForbidden || got.code(t) != "cross_origin" {
		t.Fatalf("got %d %s", got.status, got.body)
	}
	if c.call(http.MethodPost, "/auth/logout", nil, "Origin", h.server.URL).status != http.StatusNoContent {
		t.Fatal("the same origin is allowed")
	}
}

func TestBodyTypeAndMethodErrors(t *testing.T) {
	h := newHarness(t)
	c := h.client("203.0.113.11")
	c.signup("ana@example.com")
	got := c.call(http.MethodPost, "/auth/login", "email=a", "Content-Type", "text/plain")
	if got.status != http.StatusBadRequest || got.code(t) != "body_type" {
		t.Fatalf("got %d %s", got.status, got.body)
	}
	got = c.unlisted(http.MethodPost, "/auth/me")
	if got.status != http.StatusBadRequest || got.code(t) != "method_not_allowed" {
		t.Fatalf("got %d %s", got.status, got.body)
	}
	got = c.unlisted(http.MethodGet, "/nothing/here")
	if got.status != http.StatusNotFound || got.code(t) != "not_found" {
		t.Fatalf("got %d %s", got.status, got.body)
	}
}

func TestProbes(t *testing.T) {
	h := newHarness(t)
	c := h.client("203.0.113.12")
	if got := c.ok(http.MethodGet, "/health", nil); got["status"] != "ok" {
		t.Fatalf("health = %v", got)
	}
	if got := c.ok(http.MethodGet, "/ready", nil); got["status"] != "ok" {
		t.Fatalf("ready = %v", got)
	}
}

func TestLimitsDescribeTheProductRules(t *testing.T) {
	h := newHarness(t)
	c := h.client("203.0.113.13")
	c.expect(http.MethodGet, "/limits", nil, http.StatusUnauthorized, "invalid_session")
	c.signup("ana@example.com")
	limits := c.ok(http.MethodGet, "/limits", nil)
	recording := limits["recording"].(map[string]any)
	if recording["max_bytes"] != float64(2<<30) || recording["max_duration_ms"] != float64(3600000) || !strings.Contains(asText(h.must(c, "/limits")), "mp4") {
		t.Fatalf("limits = %v", limits)
	}
	if limits["clip"].(map[string]any)["min_duration_ms"] != float64(5000) {
		t.Fatalf("limits = %v", limits)
	}
}

func (h *harness) must(c *client, path string) []byte {
	return c.call(http.MethodGet, path, nil).body
}
