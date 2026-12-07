package rest

import (
	"net/http"
	"net/url"
	"strings"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/infrastructure/wire"
	"framenotes/api/internal/platform/httpx"
)

func urlEscape(text string) string {
	return strings.ReplaceAll(url.QueryEscape(text), "+", "%20")
}

func (a *API) templateID(r *http.Request) (int64, error) {
	return httpx.PathInt(r, "templateId", domain.ErrTemplateNotFound)
}

func (a *API) listTemplates(w http.ResponseWriter, r *http.Request) error {
	templates, err := a.Templates.List(r.Context(), accountID(r))
	if err != nil {
		return err
	}
	items := make([]templateDTO, len(templates))
	for index, item := range templates {
		items[index] = templateOf(item)
	}
	return httpx.Items(w, items)
}

type templateImportInput struct {
	UploadID int64  `json:"upload_id"`
	Name     string `json:"name"`
	Family   string `json:"family"`
}

func (a *API) importTemplate(w http.ResponseWriter, r *http.Request) error {
	var input templateImportInput
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	file, err := a.Uploads.Find(r.Context(), accountID(r), input.UploadID)
	if err != nil {
		return err
	}
	created, err := a.Templates.Import(r.Context(), accountID(r), file, input.Name, domain.Family(input.Family))
	if err != nil {
		return err
	}
	if err := a.Uploads.Consume(r.Context(), file); err != nil {
		return err
	}
	return httpx.Created(w, location("templates", idPath(created.ID)), templateOf(created))
}

func (a *API) getTemplate(w http.ResponseWriter, r *http.Request) error {
	id, err := a.templateID(r)
	if err != nil {
		return err
	}
	found, err := a.Templates.Get(r.Context(), accountID(r), id)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, templateOf(found))
}

func (a *API) renameTemplate(w http.ResponseWriter, r *http.Request) error {
	id, err := a.templateID(r)
	if err != nil {
		return err
	}
	var input nameInput
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	updated, err := a.Templates.Rename(r.Context(), accountID(r), id, input.Name)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, templateOf(updated))
}

func (a *API) deleteTemplate(w http.ResponseWriter, r *http.Request) error {
	id, err := a.templateID(r)
	if err != nil {
		return err
	}
	if err := a.Templates.Delete(r.Context(), accountID(r), id); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (a *API) templateLogo(w http.ResponseWriter, r *http.Request) error {
	id, err := a.templateID(r)
	if err != nil {
		return err
	}
	logo, err := a.Templates.Logo(r.Context(), accountID(r), id)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", logo.Asset.MediaType)
	w.Header().Set("Cache-Control", "private, max-age=3600")
	_, err = w.Write(logo.Data)
	return err
}

type preferenceInput struct {
	Category string `json:"category"`
	Text     string `json:"text"`
}

func (a *API) preferenceID(r *http.Request) (int64, error) {
	return httpx.PathInt(r, "preferenceId", domain.ErrPreferenceNotFound)
}

func (a *API) listPreferences(w http.ResponseWriter, r *http.Request) error {
	preferences, err := a.Preferences.List(r.Context(), accountID(r))
	if err != nil {
		return err
	}
	items := make([]preferenceDTO, len(preferences))
	for index, item := range preferences {
		items[index] = preferenceOf(item)
	}
	return httpx.Items(w, items)
}

func (a *API) createPreference(w http.ResponseWriter, r *http.Request) error {
	var input preferenceInput
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	created, err := a.Preferences.Create(r.Context(), accountID(r), domain.PreferenceCategory(input.Category), input.Text)
	if err != nil {
		return err
	}
	return httpx.Created(w, location("preferences"), preferenceOf(created))
}

func (a *API) updatePreference(w http.ResponseWriter, r *http.Request) error {
	id, err := a.preferenceID(r)
	if err != nil {
		return err
	}
	var input preferenceInput
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	updated, err := a.Preferences.Update(r.Context(), accountID(r), id, domain.PreferenceCategory(input.Category), input.Text)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, preferenceOf(updated))
}

func (a *API) deletePreference(w http.ResponseWriter, r *http.Request) error {
	id, err := a.preferenceID(r)
	if err != nil {
		return err
	}
	if err := a.Preferences.Delete(r.Context(), accountID(r), id); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

type favoriteInput struct {
	TemplateID *int64 `json:"template_id"`
}

func (a *API) setFavorite(w http.ResponseWriter, r *http.Request) error {
	var input favoriteInput
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	updated, err := a.Templates.SetFavorite(r.Context(), accountID(r), input.TemplateID)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, accountOf(updated))
}

type exampleSummaryDTO struct {
	Key         string     `json:"key"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Audience    string     `json:"audience"`
	Theme       wire.Theme `json:"theme"`
	Cover       wire.Slide `json:"cover"`
	SlideCount  int        `json:"slide_count"`
}

type exampleDTO struct {
	Key    string            `json:"key"`
	Title  string            `json:"title"`
	Theme  wire.Theme        `json:"theme"`
	Slides []wire.Slide      `json:"slides"`
	Images map[string]string `json:"images"`
}

func (a *API) listExamples(w http.ResponseWriter, r *http.Request) error {
	decks := a.Examples.List()
	items := make([]exampleSummaryDTO, len(decks))
	for index, deck := range decks {
		items[index] = exampleSummaryDTO{Key: deck.Key, Title: deck.Title, Description: deck.Description, Audience: deck.Audience, Theme: wire.ThemeFrom(a.Examples.Theme(deck)), Cover: wire.SlideFrom(deck.Slides[0]), SlideCount: len(deck.Slides)}
	}
	return httpx.Items(w, items)
}

func (a *API) getExample(w http.ResponseWriter, r *http.Request) error {
	deck, err := a.Examples.Get(r.PathValue("key"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, exampleDTO{Key: deck.Key, Title: deck.Title, Theme: wire.ThemeFrom(a.Examples.Theme(deck)), Slides: slidesOf(deck.Slides), Images: map[string]string{}})
}

func (a *API) copyExample(w http.ResponseWriter, r *http.Request) error {
	id, err := a.Examples.Copy(r.Context(), accountID(r), r.PathValue("key"))
	if err != nil {
		return err
	}
	view, err := a.Presentations.Get(r.Context(), accountID(r), id)
	if err != nil {
		return err
	}
	return httpx.Created(w, location("presentations", idPath(id)), presentationOf(view))
}
