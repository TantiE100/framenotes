package rest

import (
	"net/http"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/httpx"
)

type resolver func(r *http.Request) (domain.Meeting, error)

func (a *API) owned(r *http.Request) (domain.Meeting, error) {
	id, err := a.meetingID(r)
	if err != nil {
		return domain.Meeting{}, err
	}
	view, err := a.Meetings.Get(r.Context(), accountID(r), id)
	return view.Meeting, err
}

func (a *API) guestMeeting(r *http.Request) (domain.Meeting, error) {
	return a.Shared.Meeting(r.Context(), r.PathValue("token"))
}

func (a *API) transcript(resolve resolver) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		current, err := resolve(r)
		if err != nil {
			return err
		}
		segments, err := a.Transcript.ListSegments(r.Context(), current)
		if err != nil {
			return err
		}
		bodies := make([]segmentBody, 0, len(segments))
		for _, segment := range segments {
			bodies = append(bodies, segmentOf(segment))
		}
		return httpx.Items(w, bodies)
	}
}

func (a *API) scenes(resolve resolver) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		current, err := resolve(r)
		if err != nil {
			return err
		}
		scenes, err := a.Meetings.ListScenes(r.Context(), current)
		if err != nil {
			return err
		}
		bodies := make([]sceneBody, 0, len(scenes))
		for _, scene := range scenes {
			bodies = append(bodies, sceneOf(scene))
		}
		return httpx.Items(w, bodies)
	}
}

func (a *API) notes(resolve resolver, guest bool) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		current, err := resolve(r)
		if err != nil {
			return err
		}
		view, err := a.Notes.View(r.Context(), current, !guest)
		if err != nil {
			return err
		}
		if guest {
			return httpx.JSON(w, http.StatusOK, sharedNotesOf(view))
		}
		return httpx.JSON(w, http.StatusOK, notesOf(view))
	}
}

func (a *API) speakers(resolve resolver, guest bool) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		current, err := resolve(r)
		if err != nil {
			return err
		}
		details, err := a.Transcript.ListSpeakers(r.Context(), current)
		if err != nil {
			return err
		}
		if guest {
			bodies := make([]speakerBody, 0, len(details))
			for _, detail := range details {
				bodies = append(bodies, speakerOf(detail.Speaker))
			}
			return httpx.Items(w, bodies)
		}
		bodies := make([]speakerDetailBody, 0, len(details))
		for _, detail := range details {
			bodies = append(bodies, speakerDetailOf(detail))
		}
		return httpx.Items(w, bodies)
	}
}

func (a *API) sharedMeeting(w http.ResponseWriter, r *http.Request) error {
	current, err := a.guestMeeting(r)
	if err != nil {
		return err
	}
	speakers, err := a.Meetings.ListSpeakers(r.Context(), current)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, sharedMeetingOf(current, speakers))
}

func (a *API) sharedClip(w http.ResponseWriter, r *http.Request) error {
	found, err := a.Shared.Clip(r.Context(), r.PathValue("token"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, sharedClipOf(found.Clip, found.Meeting))
}

func (a *API) sharedClipVideo(w http.ResponseWriter, r *http.Request) error {
	found, err := a.Shared.Clip(r.Context(), r.PathValue("token"))
	if err != nil {
		return err
	}
	return a.clipFile(w, r, found.Clip)
}
