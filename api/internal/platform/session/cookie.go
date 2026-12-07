package session

import (
	"net/http"
	"time"

	"framenotes/api/internal/platform/httpx"
)

const CookieName = "session"

func cookie(r *http.Request, value string, expires time.Time) *http.Cookie {
	return &http.Cookie{
		Name:     CookieName,
		Value:    value,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		Secure:   httpx.IsHTTPS(r),
		SameSite: http.SameSiteLaxMode,
	}
}

func (m *Manager) Start(w http.ResponseWriter, r *http.Request, accountID int64) error {
	token, err := newToken()
	if err != nil {
		return err
	}
	expires := m.now().Add(Duration)
	if err := m.store.Create(r.Context(), hashToken(token), accountID, expires); err != nil {
		return err
	}
	http.SetCookie(w, cookie(r, token, expires))
	return nil
}

func (m *Manager) End(w http.ResponseWriter, r *http.Request) error {
	clear := cookie(r, "", time.Unix(0, 0))
	clear.MaxAge = -1
	http.SetCookie(w, clear)
	current, err := r.Cookie(CookieName)
	if err != nil || current.Value == "" {
		return nil
	}
	return m.store.Revoke(r.Context(), hashToken(current.Value))
}
