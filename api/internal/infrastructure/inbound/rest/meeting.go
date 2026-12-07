package rest

import (
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"time"

	"framenotes/api/internal/application/meeting"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/httpx"
)

const (
	uploadDeadline  = 30 * time.Minute
	uploadOverhead  = 1 << 20
	uploadFieldMax  = 1 << 10
	uploadFieldFile = "file"
)

type titleInput struct {
	Title string `json:"title"`
}

type shareInput struct {
	Enabled *bool `json:"enabled"`
}

func (a *API) limits(w http.ResponseWriter, r *http.Request) error {
	return httpx.JSON(w, http.StatusOK, limitsOf(a.Meetings.Limits()))
}

func (a *API) listMeetings(w http.ResponseWriter, r *http.Request) error {
	cursor, err := decodeMeetingCursor(r.URL.Query().Get("before"))
	if err != nil {
		return err
	}
	page, err := a.Meetings.List(r.Context(), accountID(r), cursor)
	if err != nil {
		return err
	}
	items := make([]summaryBody, 0, len(page.Items))
	for _, view := range page.Items {
		items = append(items, summaryOf(view))
	}
	return httpx.JSON(w, http.StatusOK, struct {
		Items      []summaryBody `json:"items"`
		NextCursor *string       `json:"next_cursor"`
	}{Items: items, NextCursor: encodeMeetingCursor(page.Next)})
}

func readField(part *multipart.Part) (string, error) {
	raw, err := io.ReadAll(io.LimitReader(part, uploadFieldMax+1))
	if err != nil {
		return "", err
	}
	if len(raw) > uploadFieldMax {
		return "", invalidField("El dato es demasiado largo.", part.FormName())
	}
	return string(raw), nil
}

func (a *API) upload(w http.ResponseWriter, r *http.Request) error {
	controller := http.NewResponseController(w)
	if err := controller.SetReadDeadline(time.Now().Add(uploadDeadline)); err != nil {
		return err
	}
	r.Body = http.MaxBytesReader(w, r.Body, domain.RecordingMaxBytes+uploadOverhead)
	reader, err := r.MultipartReader()
	if err != nil {
		return domain.ErrUploadMissing
	}
	var title, source string
	for {
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			return domain.ErrUploadMissing
		}
		if err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				return err
			}
			return domain.ErrUploadMissing
		}
		switch part.FormName() {
		case "title":
			if title, err = readField(part); err != nil {
				return err
			}
		case "source":
			if source, err = readField(part); err != nil {
				return err
			}
		case uploadFieldFile:
			view, err := a.Meetings.Upload(r.Context(), meeting.Upload{
				AccountID: accountID(r), Title: title, Source: domain.Source(source), Filename: part.FileName(), Content: part,
			})
			if err != nil {
				return err
			}
			return httpx.Created(w, location("meetings", idString(view.Meeting.ID)), meetingOf(view))
		}
	}
}

func (a *API) meetingID(r *http.Request) (int64, error) {
	return pathID(r, "id", domain.ErrMeetingNotFound)
}

func (a *API) getMeeting(w http.ResponseWriter, r *http.Request) error {
	id, err := a.meetingID(r)
	if err != nil {
		return err
	}
	view, err := a.Meetings.Get(r.Context(), accountID(r), id)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, meetingOf(view))
}

func (a *API) renameMeeting(w http.ResponseWriter, r *http.Request) error {
	id, err := a.meetingID(r)
	if err != nil {
		return err
	}
	var input titleInput
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	view, err := a.Meetings.Rename(r.Context(), accountID(r), id, input.Title)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, meetingOf(view))
}

func (a *API) deleteMeeting(w http.ResponseWriter, r *http.Request) error {
	id, err := a.meetingID(r)
	if err != nil {
		return err
	}
	if err := a.Meetings.Delete(r.Context(), accountID(r), id); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (a *API) retryMeeting(w http.ResponseWriter, r *http.Request) error {
	id, err := a.meetingID(r)
	if err != nil {
		return err
	}
	view, err := a.Meetings.Retry(r.Context(), accountID(r), id)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusAccepted, meetingOf(view))
}

func (a *API) shareMeeting(w http.ResponseWriter, r *http.Request) error {
	id, err := a.meetingID(r)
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
	view, err := a.Meetings.Share(r.Context(), accountID(r), id, *input.Enabled)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, meetingOf(view))
}
