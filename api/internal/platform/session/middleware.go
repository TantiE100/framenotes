package session

import (
	"context"
	"errors"
	"net/http"
	"time"

	"framenotes/api/internal/platform/failure"
	"framenotes/api/internal/platform/httpx"
)

var ErrInvalidSession = failure.Unauthorized("Tu sesión no es válida. Vuelve a iniciar sesión.").WithCode("invalid_session")

type Identity struct {
	AccountID int64
}

type Store interface {
	Create(ctx context.Context, tokenHash []byte, accountID int64, expiresAt time.Time) error
	Find(ctx context.Context, tokenHash []byte) (int64, bool, error)
	Revoke(ctx context.Context, tokenHash []byte) error
}

type Lookup func(ctx context.Context, accountID int64) (Identity, bool, error)

type Manager struct {
	store  Store
	lookup Lookup
	now    func() time.Time
}

type contextKey struct{}

func NewManager(store Store, lookup Lookup) *Manager {
	return &Manager{store: store, lookup: lookup, now: time.Now}
}

func (m *Manager) Authenticate(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		identity, err := m.identify(r)
		if errors.Is(err, ErrInvalidSession) {
			clear := cookie(r, "", time.Unix(0, 0))
			clear.MaxAge = -1
			http.SetCookie(w, clear)
		}
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), contextKey{}, identity)))
	}
}

func (m *Manager) identify(r *http.Request) (Identity, error) {
	current, err := r.Cookie(CookieName)
	if err != nil || current.Value == "" {
		return Identity{}, ErrInvalidSession
	}
	accountID, found, err := m.store.Find(r.Context(), hashToken(current.Value))
	if err != nil {
		return Identity{}, err
	}
	if !found {
		return Identity{}, ErrInvalidSession
	}
	identity, found, err := m.lookup(r.Context(), accountID)
	if err != nil {
		return Identity{}, err
	}
	if !found {
		return Identity{}, ErrInvalidSession
	}
	return identity, nil
}

func From(ctx context.Context) Identity {
	identity, _ := ctx.Value(contextKey{}).(Identity)
	return identity
}

func AccountID(ctx context.Context) int64 {
	return From(ctx).AccountID
}
