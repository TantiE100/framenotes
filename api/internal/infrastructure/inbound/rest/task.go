package rest

import (
	"net/http"
	"strconv"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/httpx"
)

type taskInput struct {
	Done *bool `json:"done"`
}

func (a *API) listTasks(w http.ResponseWriter, r *http.Request) error {
	query := r.URL.Query()
	filter := domain.TaskFilter{Status: domain.TaskStatus(query.Get("status")), OwnerKey: query.Get("owner")}
	if raw := query.Get("meeting_id"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			return invalidField("La reunión del filtro no es válida.", "meeting_id")
		}
		filter.MeetingID = id
	}
	views, err := a.Tasks.List(r.Context(), accountID(r), filter)
	if err != nil {
		return err
	}
	return httpx.Items(w, tasksOf(views))
}

func (a *API) taskFilters(w http.ResponseWriter, r *http.Request) error {
	filters, err := a.Tasks.Filters(r.Context(), accountID(r))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, filtersOf(filters))
}

func (a *API) updateTask(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "taskId", domain.ErrTaskNotFound)
	if err != nil {
		return err
	}
	var input taskInput
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	if input.Done == nil {
		return errBodyMissing
	}
	view, err := a.Tasks.SetDone(r.Context(), accountID(r), id, *input.Done)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, taskOf(view))
}

func (a *API) searchLibrary(w http.ResponseWriter, r *http.Request) error {
	page, err := a.Search.Search(r.Context(), accountID(r), r.URL.Query().Get("q"), r.URL.Query().Get("before"))
	if err != nil {
		return err
	}
	items := make([]hitBody, 0, len(page.Items))
	for _, hit := range page.Items {
		items = append(items, hitOf(hit))
	}
	var next *string
	if page.Next != "" {
		next = &page.Next
	}
	return httpx.JSON(w, http.StatusOK, struct {
		Items      []hitBody `json:"items"`
		NextCursor *string   `json:"next_cursor"`
	}{Items: items, NextCursor: next})
}
