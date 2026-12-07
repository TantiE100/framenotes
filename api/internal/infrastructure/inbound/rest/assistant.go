package rest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"framenotes/api/internal/application/assistant"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/failure"
	"framenotes/api/internal/platform/httpx"
)

const (
	conversationMaxMessages = 40
	conversationMaxLength   = 2000
)

type chatMessageRequest struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type deltaEvent struct {
	Text string `json:"text"`
}

type errorEvent struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

type AssistantHandler struct {
	useCase *assistant.UseCase
}

func NewAssistantHandler(useCase *assistant.UseCase) *AssistantHandler {
	return &AssistantHandler{useCase: useCase}
}

func (h *AssistantHandler) Ask(w http.ResponseWriter, r *http.Request) error {
	var input struct {
		Messages []chatMessageRequest `json:"messages"`
	}
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	conversation := mapAll(input.Messages, func(message chatMessageRequest) domain.ChatMessage {
		return domain.ChatMessage{Role: domain.ChatRole(message.Role), Content: message.Content}
	})
	if err := domain.ValidateConversation(conversation, conversationMaxMessages, conversationMaxLength); err != nil {
		return err
	}
	stream, err := openStream(w)
	if err != nil {
		return err
	}
	err = h.useCase.Ask(r.Context(), accessFrom(r.Context()), conversation, func(delta string) error {
		return stream.send("delta", deltaEvent{Text: delta})
	})
	if err != nil {
		return finishWithError(r.Context(), stream, err)
	}
	return stream.send("done", struct{}{})
}

func finishWithError(ctx context.Context, stream *eventStream, err error) error {
	if ctx.Err() != nil || stream.broken {
		slog.InfoContext(ctx, "assistant stream ended by the client", "error", err)
		return nil
	}
	body := errorEvent{Error: "Ocurrió un error inesperado. Intenta de nuevo.", Code: failure.CodeInternal}
	var known *failure.Error
	if translated := TranslateFailures(err); errors.As(translated, &known) {
		body = errorEvent{Error: known.Message, Code: known.Code}
	} else {
		slog.ErrorContext(ctx, "assistant failed", "error", err)
	}
	return stream.send("error", body)
}

type eventStream struct {
	w      http.ResponseWriter
	rc     *http.ResponseController
	broken bool
}

func openStream(w http.ResponseWriter) (*eventStream, error) {
	header := w.Header()
	header.Set("Content-Type", "text/event-stream")
	header.Set("Cache-Control", "no-cache")
	header.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	stream := &eventStream{w: w, rc: http.NewResponseController(w)}
	if err := stream.rc.Flush(); err != nil {
		return nil, fmt.Errorf("flush the event stream: %w", err)
	}
	return stream, nil
}

func (s *eventStream) send(event string, data any) error {
	encoded, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("encode event %s: %w", event, err)
	}
	if _, err := fmt.Fprintf(s.w, "event: %s\ndata: %s\n\n", event, encoded); err != nil {
		s.broken = true
		return err
	}
	if err := s.rc.Flush(); err != nil {
		s.broken = true
		return err
	}
	return nil
}
