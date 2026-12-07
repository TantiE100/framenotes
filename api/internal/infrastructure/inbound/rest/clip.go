package rest

import (
	"net/http"

	"framenotes/api/internal/application/clip"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/httpx"
)

type clipBoundInput struct {
	SegmentID int64 `json:"segment_id"`
	Word      int   `json:"word"`
}

type clipInput struct {
	Title string         `json:"title"`
	Start clipBoundInput `json:"start"`
	End   clipBoundInput `json:"end"`
}

func (a *API) clipIDs(r *http.Request) (meetingID, clipID int64, err error) {
	if meetingID, err = a.meetingID(r); err != nil {
		return
	}
	clipID, err = pathID(r, "clipId", domain.ErrClipNotFound)
	return
}

func (a *API) listClips(w http.ResponseWriter, r *http.Request) error {
	id, err := a.meetingID(r)
	if err != nil {
		return err
	}
	clips, err := a.Clips.List(r.Context(), accountID(r), id)
	if err != nil {
		return err
	}
	bodies := make([]clipBody, 0, len(clips))
	for _, found := range clips {
		bodies = append(bodies, clipOf(found))
	}
	return httpx.Items(w, bodies)
}

func (a *API) createClip(w http.ResponseWriter, r *http.Request) error {
	id, err := a.meetingID(r)
	if err != nil {
		return err
	}
	var input clipInput
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	created, err := a.Clips.Create(r.Context(), accountID(r), id, clip.Input{
		Title: input.Title,
		Start: domain.ClipBound{SegmentID: input.Start.SegmentID, Word: input.Start.Word},
		End:   domain.ClipBound{SegmentID: input.End.SegmentID, Word: input.End.Word},
	})
	if err != nil {
		return err
	}
	w.Header().Set("Location", location("meetings", idString(id), "clips", idString(created.ID)))
	return httpx.JSON(w, http.StatusAccepted, clipOf(created))
}

func (a *API) getClip(w http.ResponseWriter, r *http.Request) error {
	meetingID, clipID, err := a.clipIDs(r)
	if err != nil {
		return err
	}
	found, err := a.Clips.Get(r.Context(), accountID(r), meetingID, clipID)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, clipOf(found))
}

func (a *API) deleteClip(w http.ResponseWriter, r *http.Request) error {
	meetingID, clipID, err := a.clipIDs(r)
	if err != nil {
		return err
	}
	if err := a.Clips.Delete(r.Context(), accountID(r), meetingID, clipID); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (a *API) clipVideo(w http.ResponseWriter, r *http.Request) error {
	meetingID, clipID, err := a.clipIDs(r)
	if err != nil {
		return err
	}
	found, err := a.Clips.Get(r.Context(), accountID(r), meetingID, clipID)
	if err != nil {
		return err
	}
	return a.clipFile(w, r, found)
}

func (a *API) shareClip(w http.ResponseWriter, r *http.Request) error {
	meetingID, clipID, err := a.clipIDs(r)
	if err != nil {
		return err
	}
	var input shareInput
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	if input.Enabled == nil {
		return errBodyMissing
	}
	updated, err := a.Clips.Share(r.Context(), accountID(r), meetingID, clipID, *input.Enabled)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, clipOf(updated))
}
