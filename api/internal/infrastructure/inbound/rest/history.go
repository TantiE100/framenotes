package rest

import (
	"context"
	"framenotes/api/internal/application/presentation"
	"net/http"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/httpx"
)

func (a *API) listRevisions(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	page, err := a.Presentations.Revisions(r.Context(), accountID(r), id, r.URL.Query().Get("before"))
	if err != nil {
		return err
	}
	items := make([]revisionDTO, len(page.Items))
	for index, item := range page.Items {
		items[index] = revisionOf(item)
	}
	return httpx.JSON(w, http.StatusOK, struct {
		Items      []revisionDTO `json:"items"`
		NextCursor *string       `json:"next_cursor"`
	}{items, page.Next})
}

func (a *API) undo(w http.ResponseWriter, r *http.Request) error {
	return a.step(w, r, a.Presentations.Undo)
}

func (a *API) redo(w http.ResponseWriter, r *http.Request) error {
	return a.step(w, r, a.Presentations.Redo)
}

func (a *API) step(w http.ResponseWriter, r *http.Request, apply func(ctx context.Context, accountID, id, revision int64) (presentation.View, error)) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	var input revisionInput
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	view, err := apply(r.Context(), accountID(r), id, input.Revision)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, presentationOf(view))
}

func (a *API) restoreRevision(w http.ResponseWriter, r *http.Request) error {
	return a.target(w, r, a.Presentations.Restore)
}

func (a *API) revertRevision(w http.ResponseWriter, r *http.Request) error {
	return a.target(w, r, a.Presentations.Revert)
}

func (a *API) target(w http.ResponseWriter, r *http.Request, apply func(ctx context.Context, accountID, id, revisionID, revision int64) (presentation.View, error)) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	revisionID, err := httpx.PathInt(r, "revisionId", domain.ErrRevisionNotFound)
	if err != nil {
		return err
	}
	var input revisionInput
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	view, err := apply(r.Context(), accountID(r), id, revisionID, input.Revision)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, presentationOf(view))
}

func (a *API) listMessages(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	page, err := a.Presentations.Messages(r.Context(), accountID(r), id, r.URL.Query().Get("before"))
	if err != nil {
		return err
	}
	items := make([]messageDTO, len(page.Items))
	for index, item := range page.Items {
		items[index] = messageOf(item)
	}
	return httpx.JSON(w, http.StatusOK, struct {
		Items      []messageDTO `json:"items"`
		NextCursor *string      `json:"next_cursor"`
	}{items, page.Next})
}
