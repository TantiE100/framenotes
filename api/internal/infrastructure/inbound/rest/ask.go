package rest

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"framenotes/api/internal/application/ask"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/failure"
	"framenotes/api/internal/platform/httpx"
)

type chatMessageInput struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type askInput struct {
	Messages []chatMessageInput `json:"messages"`
}

func (i askInput) conversation() []domain.ChatMessage {
	messages := make([]domain.ChatMessage, 0, len(i.Messages))
	for _, message := range i.Messages {
		messages = append(messages, domain.ChatMessage{Role: domain.ChatRole(message.Role), Content: message.Content})
	}
	return messages
}

type citationBody struct {
	Marker       string `json:"marker"`
	MeetingID    int64  `json:"meeting_id"`
	MeetingTitle string `json:"meeting_title"`
	AtMs         int64  `json:"at_ms"`
	SceneID      *int64 `json:"scene_id"`
}

type stream struct {
	w          http.ResponseWriter
	controller *http.ResponseController
}

func (s *stream) event(name string, data any) error {
	raw, err := json.Marshal(data)
	if err != nil {
		return err
	}
	if _, err := s.w.Write([]byte("event: " + name + "\ndata: " + string(raw) + "\n\n")); err != nil {
		return err
	}
	return s.controller.Flush()
}

func (s *stream) Delta(text string) error {
	return s.event("delta", struct {
		Text string `json:"text"`
	}{Text: text})
}

func (s *stream) Cite(cited ask.Cited) error {
	return s.event("citation", citationBody{
		Marker: cited.Citation.Marker, MeetingID: cited.Citation.MeetingID, MeetingTitle: cited.Citation.MeetingTitle, AtMs: cited.Citation.AtMs, SceneID: cited.SceneID,
	})
}

func errorBodyOf(err error) httpx.ErrorBody {
	var known *failure.Error
	if errors.As(TranslateFailures(err), &known) {
		return httpx.ErrorBody{Error: known.Message, Code: known.Code, Field: known.Field}
	}
	return httpx.ErrorBody{Error: "Ocurrió un error inesperado. Intenta de nuevo.", Code: failure.CodeInternal}
}

func (a *API) answer(prepare func(r *http.Request, messages []domain.ChatMessage) (*ask.Prepared, error)) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		var input askInput
		if err := httpx.DecodeJSON(r, &input); err != nil {
			return err
		}
		prepared, err := prepare(r, input.conversation())
		if err != nil {
			return err
		}
		header := w.Header()
		header.Set("Content-Type", "text/event-stream")
		header.Set("Cache-Control", "no-cache")
		header.Set("X-Accel-Buffering", "no")
		w.WriteHeader(http.StatusOK)
		live := &stream{w: w, controller: http.NewResponseController(w)}
		if err := live.controller.Flush(); err != nil {
			return nil
		}
		if err := prepared.Run(r.Context(), live); err != nil {
			if r.Context().Err() != nil {
				return nil
			}
			slog.ErrorContext(r.Context(), "ask failed", "error", err)
			_ = live.event("error", errorBodyOf(err))
			return nil
		}
		_ = live.event("done", struct{}{})
		return nil
	}
}

func (a *API) askMeeting(w http.ResponseWriter, r *http.Request) error {
	id, err := a.meetingID(r)
	if err != nil {
		return err
	}
	return a.answer(func(r *http.Request, messages []domain.ChatMessage) (*ask.Prepared, error) {
		return a.Ask.PrepareMeeting(r.Context(), accountID(r), id, messages)
	})(w, r)
}

func (a *API) askLibrary(w http.ResponseWriter, r *http.Request) error {
	return a.answer(func(r *http.Request, messages []domain.ChatMessage) (*ask.Prepared, error) {
		return a.Ask.PrepareLibrary(r.Context(), accountID(r), messages)
	})(w, r)
}

func (a *API) askSuggestions(w http.ResponseWriter, r *http.Request) error {
	suggestions, err := a.Ask.Suggestions(r.Context(), accountID(r))
	if err != nil {
		return err
	}
	return httpx.Items(w, suggestions)
}
