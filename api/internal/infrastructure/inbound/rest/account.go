package rest

import (
	"errors"
	"net/http"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/httpx"
)

type signupInput struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (a *API) signup(w http.ResponseWriter, r *http.Request) error {
	var input signupInput
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	created, err := a.Accounts.Signup(r.Context(), domain.Signup{Name: input.Name, Email: input.Email, Password: input.Password})
	if err != nil {
		return err
	}
	if err := a.Sessions.Start(w, r, created.ID); err != nil {
		return err
	}
	return httpx.Created(w, location("auth", "me"), accountOf(created))
}

func (a *API) login(w http.ResponseWriter, r *http.Request) error {
	var input loginInput
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	key := domain.NormalizeEmail(input.Email) + "|" + httpx.ClientIP(r)
	if blocked, retryAfter := a.access.lockout.Blocked(key); blocked {
		return httpx.ErrTooManyRequests.WithRetryAfter(retryAfter)
	}
	found, err := a.Accounts.Login(r.Context(), input.Email, input.Password)
	if errors.Is(err, domain.ErrInvalidCredentials) {
		a.access.lockout.Record(key)
	}
	if err != nil {
		return err
	}
	a.access.lockout.Reset(key)
	if err := a.Sessions.Start(w, r, found.ID); err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, accountOf(found))
}

func (a *API) logout(w http.ResponseWriter, r *http.Request) error {
	if err := a.Sessions.End(w, r); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (a *API) me(w http.ResponseWriter, r *http.Request) error {
	found, err := a.Accounts.Me(r.Context(), accountID(r))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, accountOf(found))
}
