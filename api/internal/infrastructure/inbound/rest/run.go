package rest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/infrastructure/wire"
	"framenotes/api/internal/platform/httpx"
)

const pingInterval = 15 * time.Second

type runInput struct {
	Message   string           `json:"message"`
	Selection *wire.Selection  `json:"selection"`
	Uploads   []uploadRefInput `json:"uploads"`
}

func (a *API) runID(r *http.Request) (int64, error) {
	return httpx.PathInt(r, "runId", domain.ErrRunNotFound)
}

func (a *API) accepted(w http.ResponseWriter, presentationID int64, run domain.Run) error {
	w.Header().Set("Location", location("presentations", idPath(presentationID), "runs", idPath(run.ID)))
	return httpx.JSON(w, http.StatusAccepted, runOf(run))
}

func (a *API) startRun(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	var input runInput
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	var selection *domain.Selection
	if input.Selection != nil {
		selection = &domain.Selection{SlideID: input.Selection.SlideID, ElementID: input.Selection.ElementID}
	}
	run, err := a.Presentations.StartRun(r.Context(), accountID(r), id, input.Message, selection, refsOf(input.Uploads))
	if err != nil {
		return err
	}
	return a.accepted(w, id, run)
}

func (a *API) getRun(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	runID, err := a.runID(r)
	if err != nil {
		return err
	}
	if _, err := a.Presentations.Find(r.Context(), accountID(r), id); err != nil {
		return err
	}
	if subscription, live := a.Hub.Subscribe(runID); live && subscription.Snapshot.PresentationID == id {
		subscription.Cancel()
		return httpx.JSON(w, http.StatusOK, runOf(subscription.Snapshot))
	}
	run, err := a.Agent.Get(r.Context(), id, runID)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, runOf(run))
}

func writeEvent(w http.ResponseWriter, flusher http.Flusher, name domain.EventName, data any) error {
	payload, err := json.Marshal(eventPayload(data))
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", name, payload); err != nil {
		return err
	}
	flusher.Flush()
	return nil
}

func eventPayload(data any) any {
	switch value := data.(type) {
	case domain.Run:
		return runOf(value)
	case domain.Step:
		return stepOf(value)
	case domain.Outline:
		return outlineOf(value)
	case domain.SlideEvent:
		return slideEventOf(value)
	case domain.PresentationEvent:
		return presentationEventOf(value)
	case domain.Offer:
		return offerOf(value)
	case domain.Confirmation:
		return wire.Confirmation{Summary: value.Summary, SlideIDs: ids(value.SlideIDs)}
	case domain.SuggestionsEvent:
		return struct {
			Items []string `json:"items"`
		}{value.Items}
	case domain.TextEvent:
		return struct {
			Text string `json:"text"`
		}{value.Text}
	case domain.DoneEvent:
		return struct {
			Status   string `json:"status"`
			Revision int64  `json:"revision"`
			CanUndo  bool   `json:"can_undo"`
		}{string(value.Status), value.Revision, value.CanUndo}
	case domain.Failure:
		return wire.Failure{Error: value.Message, Code: value.Code}
	}
	return data
}

type positionDTO struct {
	SlideID  int64 `json:"slide_id"`
	Position int   `json:"position"`
}

type slideEventDTO struct {
	Change    string        `json:"change"`
	SlideID   int64         `json:"slide_id"`
	Slide     *wire.Slide   `json:"slide"`
	Positions []positionDTO `json:"positions"`
	Revision  int64         `json:"revision"`
}

func slideEventOf(e domain.SlideEvent) slideEventDTO {
	dto := slideEventDTO{Change: string(e.Change), SlideID: e.SlideID, Positions: make([]positionDTO, len(e.Positions)), Revision: e.Revision}
	for index, position := range e.Positions {
		dto.Positions[index] = positionDTO{SlideID: position.SlideID, Position: position.Position}
	}
	if e.Slide != nil {
		slide := wire.SlideFrom(*e.Slide)
		dto.Slide = &slide
	}
	return dto
}

type presentationEventDTO struct {
	Title    string       `json:"title"`
	Template *templateRef `json:"template"`
	Theme    wire.Theme   `json:"theme"`
	Revision int64        `json:"revision"`
}

func presentationEventOf(e domain.PresentationEvent) presentationEventDTO {
	return presentationEventDTO{Title: e.Title, Template: templateRefOf(e.TemplateID, e.TemplateName), Theme: wire.ThemeFrom(e.Theme), Revision: e.Revision}
}

func (a *API) streamRun(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	runID, err := a.runID(r)
	if err != nil {
		return err
	}
	if _, err := a.Presentations.Find(r.Context(), accountID(r), id); err != nil {
		return err
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		return fmt.Errorf("the response writer cannot stream")
	}
	subscription, live := a.Hub.Subscribe(runID)
	if live && subscription.Snapshot.PresentationID != id {
		subscription.Cancel()
		return domain.ErrRunNotFound
	}
	var stored domain.Run
	if !live {
		if stored, err = a.Agent.Get(r.Context(), id, runID); err != nil {
			return err
		}
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	if !live {
		return a.replay(w, flusher, stored)
	}
	defer subscription.Cancel()
	if err := writeEvent(w, flusher, domain.EventSnapshot, subscription.Snapshot); err != nil {
		return nil
	}
	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done():
			return nil
		case <-ticker.C:
			if _, err := fmt.Fprint(w, ": ping\n\n"); err != nil {
				return nil
			}
			flusher.Flush()
		case event, open := <-subscription.Events:
			if !open {
				return nil
			}
			if err := writeEvent(w, flusher, event.Name, event.Data); err != nil {
				return nil
			}
			if event.Name == domain.EventDone || event.Name == domain.EventError {
				return nil
			}
		}
	}
}

func (a *API) replay(w http.ResponseWriter, flusher http.Flusher, run domain.Run) error {
	if err := writeEvent(w, flusher, domain.EventSnapshot, run); err != nil {
		return nil
	}
	switch run.Status {
	case domain.RunFailed:
		failure := domain.Failure{Message: "La respuesta falló.", Code: "internal_error"}
		if run.Failure != nil {
			failure = *run.Failure
		}
		return writeEvent(w, flusher, domain.EventError, failure)
	case domain.RunRunning:
		return nil
	}
	return writeEvent(w, flusher, domain.EventDone, domain.DoneEvent{Status: run.Status, Revision: 0, CanUndo: run.CanUndo})
}

func (a *API) cancelRun(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	runID, err := a.runID(r)
	if err != nil {
		return err
	}
	if _, err := a.Presentations.Find(r.Context(), accountID(r), id); err != nil {
		return err
	}
	run, err := a.Agent.Cancel(r.Context(), id, runID)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, runOf(run))
}

func (a *API) retryRun(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	runID, err := a.runID(r)
	if err != nil {
		return err
	}
	found, err := a.Presentations.Find(r.Context(), accountID(r), id)
	if err != nil {
		return err
	}
	run, err := a.Agent.Retry(r.Context(), found, runID)
	if err != nil {
		return err
	}
	return a.accepted(w, id, run)
}

func (a *API) confirmRun(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	runID, err := a.runID(r)
	if err != nil {
		return err
	}
	found, err := a.Presentations.Find(r.Context(), accountID(r), id)
	if err != nil {
		return err
	}
	run, err := a.Agent.Confirm(r.Context(), found, runID)
	if err != nil {
		return err
	}
	return a.accepted(w, id, run)
}

func (a *API) offerID(r *http.Request) (int64, error) {
	return httpx.PathInt(r, "offerId", domain.ErrOfferNotFound)
}

func (a *API) acceptOffer(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	offerID, err := a.offerID(r)
	if err != nil {
		return err
	}
	found, err := a.Presentations.Find(r.Context(), accountID(r), id)
	if err != nil {
		return err
	}
	created, err := a.Preferences.Accept(r.Context(), found, offerID)
	if err != nil {
		return err
	}
	return httpx.Created(w, location("preferences"), preferenceOf(created))
}

func (a *API) dismissOffer(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	offerID, err := a.offerID(r)
	if err != nil {
		return err
	}
	found, err := a.Presentations.Find(r.Context(), accountID(r), id)
	if err != nil {
		return err
	}
	if err := a.Preferences.Dismiss(r.Context(), found, offerID); err != nil {
		return err
	}
	return httpx.NoContent(w)
}
