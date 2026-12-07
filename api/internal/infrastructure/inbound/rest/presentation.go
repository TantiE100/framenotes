package rest

import (
	"net/http"
	"strconv"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/failure"
	"framenotes/api/internal/platform/httpx"
)

var errRevisionRequired = failure.Invalid("Indica la versión que tienes.").WithField("revision")

func (a *API) presentationID(r *http.Request) (int64, error) {
	return httpx.PathInt(r, "id", domain.ErrPresentationNotFound)
}

func revisionQuery(r *http.Request) (int64, error) {
	revision, err := strconv.ParseInt(r.URL.Query().Get("revision"), 10, 64)
	if err != nil || revision < 0 {
		return 0, errRevisionRequired
	}
	return revision, nil
}

type presentationInput struct {
	Prompt     string           `json:"prompt"`
	TemplateID int64            `json:"template_id"`
	Uploads    []uploadRefInput `json:"uploads"`
}

func (a *API) createPresentation(w http.ResponseWriter, r *http.Request) error {
	var input presentationInput
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	view, err := a.Presentations.Create(r.Context(), accountID(r), input.Prompt, input.TemplateID, refsOf(input.Uploads))
	if err != nil {
		return err
	}
	return httpx.Created(w, location("presentations", idPath(view.Presentation.ID)), presentationOf(view))
}

func (a *API) listPresentations(w http.ResponseWriter, r *http.Request) error {
	page, err := a.Presentations.List(r.Context(), accountID(r), r.URL.Query().Get("q"), r.URL.Query().Get("before"))
	if err != nil {
		return err
	}
	items := make([]summaryDTO, len(page.Items))
	for index, item := range page.Items {
		items[index] = summaryOf(item)
	}
	return httpx.JSON(w, http.StatusOK, struct {
		Items      []summaryDTO `json:"items"`
		NextCursor *string      `json:"next_cursor"`
	}{items, page.Next})
}

func (a *API) getPresentation(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	view, err := a.Presentations.Get(r.Context(), accountID(r), id)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, presentationOf(view))
}

type renameInput struct {
	Title    string `json:"title"`
	Revision int64  `json:"revision"`
}

func (a *API) renamePresentation(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	var input renameInput
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	view, err := a.Presentations.Rename(r.Context(), accountID(r), id, input.Title, input.Revision)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, presentationOf(view))
}

func (a *API) deletePresentation(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	if err := a.Presentations.Delete(r.Context(), accountID(r), id); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (a *API) duplicatePresentation(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	view, err := a.Presentations.Duplicate(r.Context(), accountID(r), id)
	if err != nil {
		return err
	}
	return httpx.Created(w, location("presentations", idPath(view.Presentation.ID)), presentationOf(view))
}

type templateChoice struct {
	TemplateID int64 `json:"template_id"`
	Revision   int64 `json:"revision"`
}

func (a *API) applyTemplate(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	var input templateChoice
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	view, err := a.Presentations.ApplyTemplate(r.Context(), accountID(r), id, input.TemplateID, input.Revision)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, presentationOf(view))
}

type nameInput struct {
	Name string `json:"name"`
}

func (a *API) saveAsTemplate(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	var input nameInput
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	found, err := a.Presentations.Find(r.Context(), accountID(r), id)
	if err != nil {
		return err
	}
	created, err := a.Templates.SaveAs(r.Context(), found, input.Name)
	if err != nil {
		return err
	}
	return httpx.Created(w, location("templates", idPath(created.ID)), templateOf(created))
}

type shareInput struct {
	Enabled bool `json:"enabled"`
}

func (a *API) setShare(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	var input shareInput
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	token, err := a.Presentations.ToggleShare(r.Context(), accountID(r), id, input.Enabled)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, shareDTO{Enabled: token != nil, Token: token})
}

type editDTO struct {
	Op        string     `json:"op"`
	ElementID string     `json:"element_id"`
	Text      string     `json:"text"`
	Heading   *string    `json:"heading"`
	Items     []string   `json:"items"`
	Author    *string    `json:"author"`
	Notes     string     `json:"notes"`
	Layout    string     `json:"layout"`
	ChartType string     `json:"chart_type"`
	Query     *wireQuery `json:"query"`
	Category  string     `json:"category"`
	Series    *string    `json:"series"`
	Unit      *string    `json:"unit"`
	Header    []string   `json:"header"`
	Rows      [][]string `json:"rows"`
	Slot      string     `json:"slot"`
	AssetID   int64      `json:"asset_id"`
	Alt       string     `json:"alt"`
}

type slideEditInput struct {
	Revision int64     `json:"revision"`
	Edits    []editDTO `json:"edits"`
}

func (a *API) editSlide(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	slideID, err := httpx.PathInt(r, "slideId", domain.ErrSlideNotFound)
	if err != nil {
		return err
	}
	var input slideEditInput
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	edits := make([]domain.SlideEdit, len(input.Edits))
	for index, item := range input.Edits {
		edit := domain.SlideEdit{Op: domain.EditOp(item.Op), ElementID: item.ElementID, Text: item.Text, Heading: item.Heading, Items: item.Items, Author: item.Author, Notes: item.Notes, Layout: domain.Layout(item.Layout), ChartType: domain.ChartType(item.ChartType), Category: item.Category, Series: item.Series, Unit: item.Unit, Header: item.Header, Rows: item.Rows, Slot: domain.Slot(item.Slot), AssetID: item.AssetID, Alt: item.Alt}
		if item.Query != nil {
			query := item.Query.ToDomain()
			edit.Query = &query
		}
		edits[index] = edit
	}
	change, err := a.Presentations.EditSlide(r.Context(), accountID(r), id, slideID, input.Revision, edits)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, slideChangeDTO{Slide: wireSlide(change.Slide), Revision: change.Revision, Can: canOf(change.Can), UndoLabel: change.UndoLabel, RedoLabel: change.RedoLabel})
}

func (a *API) duplicateSlide(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	slideID, err := httpx.PathInt(r, "slideId", domain.ErrSlideNotFound)
	if err != nil {
		return err
	}
	var input revisionInput
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	if _, err := a.Presentations.DuplicateSlide(r.Context(), accountID(r), id, slideID, input.Revision); err != nil {
		return err
	}
	return a.respondPresentation(w, r, id)
}

func (a *API) respondPresentation(w http.ResponseWriter, r *http.Request, id int64) error {
	view, err := a.Presentations.Get(r.Context(), accountID(r), id)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, presentationOf(view))
}

type revisionInput struct {
	Revision int64 `json:"revision"`
}

func (a *API) deleteSlide(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	slideID, err := httpx.PathInt(r, "slideId", domain.ErrSlideNotFound)
	if err != nil {
		return err
	}
	revision, err := revisionQuery(r)
	if err != nil {
		return err
	}
	view, err := a.Presentations.DeleteSlide(r.Context(), accountID(r), id, slideID, revision)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, presentationOf(view))
}

type orderInput struct {
	Revision int64   `json:"revision"`
	SlideIDs []int64 `json:"slide_ids"`
}

func (a *API) reorderSlides(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	var input orderInput
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	view, err := a.Presentations.Reorder(r.Context(), accountID(r), id, input.Revision, input.SlideIDs)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, presentationOf(view))
}
