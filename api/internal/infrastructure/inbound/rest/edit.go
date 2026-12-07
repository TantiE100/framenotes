package rest

import (
	"net/http"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/httpx"
)

type segmentInput struct {
	Text      *string `json:"text"`
	SpeakerID *int64  `json:"speaker_id"`
}

type speakerInput struct {
	Name optionalName `json:"name"`
}

func (a *API) updateSegment(w http.ResponseWriter, r *http.Request) error {
	meetingID, err := a.meetingID(r)
	if err != nil {
		return err
	}
	segmentID, err := pathID(r, "segmentId", domain.ErrSegmentNotFound)
	if err != nil {
		return err
	}
	var input segmentInput
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	segment, err := a.Transcript.EditSegment(r.Context(), accountID(r), meetingID, segmentID, domain.SegmentEdit{Text: input.Text, SpeakerID: input.SpeakerID})
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, segmentOf(segment))
}

func (a *API) createSpeaker(w http.ResponseWriter, r *http.Request) error {
	meetingID, err := a.meetingID(r)
	if err != nil {
		return err
	}
	detail, err := a.Transcript.CreateSpeaker(r.Context(), accountID(r), meetingID)
	if err != nil {
		return err
	}
	return httpx.Created(w, location("meetings", idString(meetingID), "speakers", idString(detail.Speaker.ID)), speakerDetailOf(detail))
}

func (a *API) renameSpeaker(w http.ResponseWriter, r *http.Request) error {
	meetingID, err := a.meetingID(r)
	if err != nil {
		return err
	}
	speakerID, err := pathID(r, "speakerId", domain.ErrSpeakerNotFound)
	if err != nil {
		return err
	}
	var input speakerInput
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	if !input.Name.Present {
		return errBodyMissing
	}
	detail, err := a.Transcript.RenameSpeaker(r.Context(), accountID(r), meetingID, speakerID, input.Name.Value)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, speakerDetailOf(detail))
}

func (a *API) suggestionIDs(r *http.Request) (meetingID, speakerID, suggestionID int64, err error) {
	if meetingID, err = a.meetingID(r); err != nil {
		return
	}
	if speakerID, err = pathID(r, "speakerId", domain.ErrSpeakerNotFound); err != nil {
		return
	}
	suggestionID, err = pathID(r, "suggestionId", domain.ErrSuggestionNotFound)
	return
}

func (a *API) acceptSuggestion(w http.ResponseWriter, r *http.Request) error {
	meetingID, speakerID, suggestionID, err := a.suggestionIDs(r)
	if err != nil {
		return err
	}
	detail, err := a.Transcript.AcceptSuggestion(r.Context(), accountID(r), meetingID, speakerID, suggestionID)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, speakerDetailOf(detail))
}

func (a *API) dismissSuggestion(w http.ResponseWriter, r *http.Request) error {
	meetingID, speakerID, suggestionID, err := a.suggestionIDs(r)
	if err != nil {
		return err
	}
	if err := a.Transcript.DismissSuggestion(r.Context(), accountID(r), meetingID, speakerID, suggestionID); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (a *API) regenerateNotes(w http.ResponseWriter, r *http.Request) error {
	id, err := a.meetingID(r)
	if err != nil {
		return err
	}
	if err := a.Notes.Regenerate(r.Context(), accountID(r), id); err != nil {
		return err
	}
	view, err := a.Meetings.Get(r.Context(), accountID(r), id)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusAccepted, meetingOf(view))
}
