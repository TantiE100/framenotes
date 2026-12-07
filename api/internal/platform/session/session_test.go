package session

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

type users map[int64]Identity

func (u users) lookup(_ context.Context, accountID int64) (Identity, bool, error) {
	identity, found := u[accountID]
	return identity, found, nil
}

type storedSession struct {
	hash      []byte
	accountID int64
	expiresAt time.Time
	revoked   bool
}

type memoryStore struct {
	now      func() time.Time
	sessions []*storedSession
	err      error
}

func (s *memoryStore) Create(_ context.Context, tokenHash []byte, accountID int64, expiresAt time.Time) error {
	if s.err != nil {
		return s.err
	}
	s.sessions = append(s.sessions, &storedSession{hash: tokenHash, accountID: accountID, expiresAt: expiresAt})
	return nil
}

func (s *memoryStore) Find(_ context.Context, tokenHash []byte) (int64, bool, error) {
	if s.err != nil {
		return 0, false, s.err
	}
	for _, session := range s.sessions {
		if bytes.Equal(session.hash, tokenHash) && !session.revoked && session.expiresAt.After(s.now()) {
			return session.accountID, true, nil
		}
	}
	return 0, false, nil
}

func (s *memoryStore) Revoke(_ context.Context, tokenHash []byte) error {
	for _, session := range s.sessions {
		if bytes.Equal(session.hash, tokenHash) {
			session.revoked = true
		}
	}
	return s.err
}

func ok(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Editor", strconv.FormatInt(From(r.Context()).AccountID, 10))
	w.WriteHeader(http.StatusNoContent)
}

func newManager() (*Manager, *memoryStore) {
	store := &memoryStore{now: time.Now}
	manager := NewManager(store, users{
		1: {AccountID: 1},
		2: {AccountID: 2},
	}.lookup)
	return manager, store
}

func login(t *testing.T, manager *Manager, accountID int64, forwardedHTTPS bool) *http.Cookie {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/login", nil)
	if forwardedHTTPS {
		request.Header.Set("X-Forwarded-Proto", "https")
	}
	recorder := httptest.NewRecorder()
	if err := manager.Start(recorder, request, accountID); err != nil {
		t.Fatalf("start session: %v", err)
	}
	cookies := recorder.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("expected one cookie, got %d", len(cookies))
	}
	return cookies[0]
}

func call(handler http.HandlerFunc, cookie *http.Cookie) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	if cookie != nil {
		request.AddCookie(cookie)
	}
	recorder := httptest.NewRecorder()
	handler(recorder, request)
	return recorder
}

func TestCookieAttributes(t *testing.T) {
	manager, _ := newManager()
	cookie := login(t, manager, 1, false)
	if !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || cookie.Secure || cookie.Path != "/" {
		t.Fatalf("unexpected cookie attributes: %+v", cookie)
	}
	if !login(t, manager, 1, true).Secure {
		t.Fatal("cookie must be secure behind an HTTPS proxy")
	}
}

func TestTheCookieCarriesARandomTokenAndTheStoreOnlyItsHash(t *testing.T) {
	manager, store := newManager()
	first, second := login(t, manager, 1, false), login(t, manager, 1, false)
	if first.Value == second.Value || len(first.Value) < 43 {
		t.Fatalf("each session gets its own random token: %q %q", first.Value, second.Value)
	}
	if bytes.Equal(store.sessions[0].hash, []byte(first.Value)) || !bytes.Equal(store.sessions[0].hash, hashToken(first.Value)) {
		t.Fatal("the store keeps the hash of the token, not the token")
	}
	if !store.sessions[0].expiresAt.After(time.Now().Add(Duration - time.Minute)) {
		t.Fatal("a session lasts its duration")
	}
}

func TestAuthenticate(t *testing.T) {
	manager, _ := newManager()
	if got := call(manager.Authenticate(ok), login(t, manager, 2, false)); got.Code != http.StatusNoContent || got.Header().Get("X-Editor") != "2" {
		t.Fatalf("an editor should pass, got %d", got.Code)
	}
	if got := call(manager.Authenticate(ok), nil); got.Code != http.StatusUnauthorized {
		t.Fatalf("missing cookie should be 401, got %d", got.Code)
	}
	if got := call(manager.Authenticate(ok), &http.Cookie{Name: CookieName, Value: "forged"}); got.Code != http.StatusUnauthorized || len(got.Result().Cookies()) != 1 {
		t.Fatalf("an unknown token is 401 and clears the cookie, got %d", got.Code)
	}
}

func TestDeletedUserLosesSession(t *testing.T) {
	manager, _ := newManager()
	cookie := login(t, manager, 9, false)
	if got := call(manager.Authenticate(ok), cookie); got.Code != http.StatusUnauthorized {
		t.Fatalf("a session of a user that no longer exists is invalid, got %d", got.Code)
	}
}

func TestAnExpiredSessionIsRejected(t *testing.T) {
	manager, store := newManager()
	cookie := login(t, manager, 1, false)
	store.now = func() time.Time { return time.Now().Add(Duration + time.Minute) }
	if got := call(manager.Authenticate(ok), cookie); got.Code != http.StatusUnauthorized {
		t.Fatalf("an expired session must be rejected, got %d", got.Code)
	}
}

func TestEndRevokesTheSessionAtOnce(t *testing.T) {
	manager, _ := newManager()
	cookie := login(t, manager, 1, false)
	request := httptest.NewRequest(http.MethodPost, "/logout", nil)
	request.AddCookie(cookie)
	recorder := httptest.NewRecorder()
	if err := manager.End(recorder, request); err != nil {
		t.Fatalf("end: %v", err)
	}
	if cleared := recorder.Result().Cookies(); len(cleared) != 1 || cleared[0].MaxAge >= 0 || cleared[0].Value != "" {
		t.Fatalf("logout must clear the cookie: %+v", cleared)
	}
	if got := call(manager.Authenticate(ok), cookie); got.Code != http.StatusUnauthorized {
		t.Fatalf("a copied cookie is useless after logout, got %d", got.Code)
	}
	if err := manager.End(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/logout", nil)); err != nil {
		t.Fatalf("logging out without a session is fine: %v", err)
	}
}

func TestStoreFailuresAreErrorsNotInvalidSessions(t *testing.T) {
	manager, store := newManager()
	cookie := login(t, manager, 1, false)
	store.err = errors.New("database down")
	if got := call(manager.Authenticate(ok), cookie); got.Code != http.StatusInternalServerError || len(got.Result().Cookies()) != 0 {
		t.Fatalf("a store failure is a 500 that keeps the cookie, got %d", got.Code)
	}
	if err := manager.Start(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/login", nil), 1); err == nil {
		t.Fatal("a session that cannot be stored is not started")
	}
}

func TestAccountIDReachesTheHandler(t *testing.T) {
	manager, _ := newManager()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.AddCookie(login(t, manager, 1, false))
	var seen int64
	manager.Authenticate(func(_ http.ResponseWriter, r *http.Request) { seen = AccountID(r.Context()) })(httptest.NewRecorder(), request)
	if seen != 1 {
		t.Fatalf("the editor id reaches the handler, got %d", seen)
	}
}
