package rest

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"time"

	"framenotes/api/internal/application/editor"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/httpx"
	"framenotes/api/internal/platform/session"
)

type LoginGuard interface {
	Blocked(key string) (bool, time.Duration)
	Record(key string)
	Reset(key string)
}

type editorResponse struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func newEditorResponse(found domain.Editor) editorResponse {
	return editorResponse{ID: found.ID, Name: found.Name, Email: found.Email}
}

type AuthHandler struct {
	useCase  *editor.UseCase
	sessions *session.Manager
	logins   LoginGuard
}

func NewAuthHandler(useCase *editor.UseCase, sessions *session.Manager, logins LoginGuard) *AuthHandler {
	return &AuthHandler{useCase: useCase, sessions: sessions, logins: logins}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) error {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	if err := domain.ValidateCredentials(input.Email, input.Password); err != nil {
		return err
	}
	key := loginKey(input.Email, httpx.ClientIP(r))
	if blocked, retryAfter := h.logins.Blocked(key); blocked {
		return httpx.ErrTooManyRequests.WithRetryAfter(retryAfter)
	}
	found, err := h.useCase.Login(r.Context(), input.Email, input.Password)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidCredentials) {
			h.logins.Record(key)
		}
		return err
	}
	h.logins.Reset(key)
	if err := h.sessions.Start(w, r, found.ID); err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, newEditorResponse(found))
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) error {
	if err := h.sessions.End(w, r); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) error {
	found, err := h.useCase.Find(r.Context(), session.EditorID(r.Context()))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, newEditorResponse(found))
}

func loginKey(email, clientIP string) string {
	digest := sha256.Sum256([]byte(domain.NormalizeEmail(email)))
	return "login:" + hex.EncodeToString(digest[:]) + "@" + clientIP
}
