package rest

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/httpx"
)

const (
	readyTimeout      = time.Second
	statusOK          = "ok"
	statusUnavailable = "unavailable"
)

type statusBody struct {
	Status string `json:"status"`
}

func (a *API) health(w http.ResponseWriter, r *http.Request) error {
	return httpx.JSON(w, http.StatusOK, statusBody{Status: statusOK})
}

func (a *API) ready(w http.ResponseWriter, r *http.Request) error {
	ctx, cancel := context.WithTimeout(r.Context(), readyTimeout)
	defer cancel()
	if err := a.Pinger.Ping(ctx); err != nil {
		slog.WarnContext(r.Context(), "readiness check failed", "error", err)
		return httpx.JSON(w, http.StatusServiceUnavailable, statusBody{Status: statusUnavailable})
	}
	return httpx.JSON(w, http.StatusOK, statusBody{Status: statusOK})
}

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

type fileLimits struct {
	MaxCount   int      `json:"max_count"`
	MaxBytes   int64    `json:"max_bytes"`
	Extensions []string `json:"extensions"`
}

type limitsDTO struct {
	Sources  fileLimits `json:"sources"`
	Datasets struct {
		MaxCount   int      `json:"max_count"`
		MaxBytes   int64    `json:"max_bytes"`
		MaxRows    int      `json:"max_rows"`
		Extensions []string `json:"extensions"`
	} `json:"datasets"`
	Images    fileLimits `json:"images"`
	Templates fileLimits `json:"templates"`
	Slides    struct {
		Min int `json:"min"`
		Max int `json:"max"`
	} `json:"slides"`
	Message struct {
		MaxLength int `json:"max_length"`
	} `json:"message"`
	Preferences struct {
		MaxCount  int `json:"max_count"`
		MinLength int `json:"min_length"`
		MaxLength int `json:"max_length"`
	} `json:"preferences"`
	UnconfirmedSlideChanges int      `json:"unconfirmed_slide_changes"`
	Icons                   []string `json:"icons"`
}

func (a *API) limits(w http.ResponseWriter, r *http.Request) error {
	var dto limitsDTO
	dto.Sources = fileLimits{MaxCount: domain.MaxSourcesPerPresentation, MaxBytes: domain.MaxSourceBytes, Extensions: domain.SourceExtensions}
	dto.Datasets.MaxCount, dto.Datasets.MaxBytes, dto.Datasets.MaxRows, dto.Datasets.Extensions = domain.MaxDatasetsPerPresentation, domain.MaxDatasetBytes, domain.MaxDatasetRows, domain.DatasetExtensions
	dto.Images = fileLimits{MaxCount: domain.MaxImagesPerPresentation, MaxBytes: domain.MaxImageBytes, Extensions: domain.ImageExtensions}
	dto.Templates = fileLimits{MaxCount: domain.MaxTemplates, MaxBytes: domain.MaxTemplateBytes, Extensions: domain.TemplateExtensions}
	dto.Slides.Min, dto.Slides.Max = domain.MinSlides, domain.MaxSlides
	dto.Message.MaxLength = domain.MessageMaxLength
	dto.Preferences.MaxCount, dto.Preferences.MinLength, dto.Preferences.MaxLength = domain.MaxPreferences, domain.PreferenceMinLength, domain.PreferenceMaxLength
	dto.UnconfirmedSlideChanges = domain.MaxUnconfirmedSlideChanges
	dto.Icons = domain.IconCatalog
	return httpx.JSON(w, http.StatusOK, dto)
}
