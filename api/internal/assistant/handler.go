package assistant

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"

	"framenotes/internal/httpx"
	"framenotes/internal/messages"
)

const (
	roleUser      = "user"
	roleAssistant = "assistant"

	maxMessageLength = 2000
	maxTurnLength    = 4000
	maxHistoryTurns  = 20
	requestTimeout   = 60 * time.Second
)

type Replier interface {
	Reply(ctx context.Context, system string, history []Turn, message string) (string, error)
}

type Handler struct {
	source  Source
	replier Replier
}

func NewHandler(source Source, replier Replier) *Handler {
	return &Handler{source: source, replier: replier}
}

func (h *Handler) Configured() bool {
	return h.replier != nil
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/chat", httpx.Handle(h.chat))
}

type turnBody struct {
	Role string `json:"role"`
	Text string `json:"text"`
}

type chatBody struct {
	Message   string     `json:"message"`
	History   []turnBody `json:"history"`
	VersionID string     `json:"versionId"`
	Role      string     `json:"role"`
}

type chatResponse struct {
	Reply string `json:"reply"`
}

func (b chatBody) turns() []Turn {
	history := b.History
	if len(history) > maxHistoryTurns {
		history = history[len(history)-maxHistoryTurns:]
	}
	turns := make([]Turn, 0, len(history))
	for _, t := range history {
		text := strings.TrimSpace(t.Text)
		if (t.Role != roleUser && t.Role != roleAssistant) || text == "" {
			continue
		}
		if runes := []rune(text); len(runes) > maxTurnLength {
			text = string(runes[:maxTurnLength])
		}
		turns = append(turns, Turn{Role: t.Role, Text: text})
	}
	for len(turns) > 0 && turns[0].Role != roleUser {
		turns = turns[1:]
	}
	return turns
}

func (h *Handler) chat(w http.ResponseWriter, r *http.Request) error {
	var body chatBody
	if err := httpx.Decode(w, r, &body); err != nil {
		return err
	}
	message := strings.TrimSpace(body.Message)
	if message == "" {
		return httpx.NewError(http.StatusBadRequest, messages.EmptyMessage)
	}
	if len([]rune(message)) > maxMessageLength {
		return httpx.NewError(http.StatusBadRequest, messages.MessageTooLong)
	}
	if !h.Configured() {
		return httpx.NewError(http.StatusServiceUnavailable, messages.AssistantNotConfigured)
	}

	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()

	system, err := BuildSystemPrompt(ctx, h.source, body.VersionID, body.Role)
	if err != nil {
		return err
	}
	reply, err := h.replier.Reply(ctx, system, body.turns(), message)
	if err != nil {
		return upstreamError(err)
	}
	httpx.JSON(w, http.StatusOK, chatResponse{Reply: reply})
	return nil
}

func upstreamError(err error) error {
	var apiErr *anthropic.Error
	switch {
	case errors.As(err, &apiErr):
		slog.Error("anthropic request failed", "status", apiErr.StatusCode, "request_id", apiErr.RequestID, "message", apiErr.Message)
		switch apiErr.StatusCode {
		case http.StatusUnauthorized, http.StatusForbidden:
			return httpx.NewError(http.StatusBadGateway, messages.AssistantInvalidKey)
		case http.StatusTooManyRequests:
			return httpx.NewError(http.StatusTooManyRequests, messages.AssistantRateLimited)
		default:
			return httpx.NewError(http.StatusBadGateway, messages.AssistantFailed+apiErr.Message)
		}
	case errors.Is(err, ErrEmptyReply):
		return httpx.NewError(http.StatusBadGateway, messages.AssistantEmptyReply)
	default:
		slog.Error("anthropic unreachable", "error", err)
		return httpx.NewError(http.StatusBadGateway, messages.AssistantUnreachable)
	}
}
