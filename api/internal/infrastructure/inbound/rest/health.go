package rest

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"framenotes/api/internal/platform/httpx"
)

const (
	readyTimeout = time.Second

	statusOK          = "ok"
	statusUnavailable = "unavailable"
)

type Pinger interface {
	Ping(ctx context.Context) error
}

type statusBody struct {
	Status string `json:"status"`
}

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

func (h *HealthHandler) Get(w http.ResponseWriter, r *http.Request) error {
	return httpx.JSON(w, http.StatusOK, statusBody{Status: statusOK})
}

type ReadyHandler struct {
	database Pinger
}

func NewReadyHandler(database Pinger) *ReadyHandler {
	return &ReadyHandler{database: database}
}

func (h *ReadyHandler) Get(w http.ResponseWriter, r *http.Request) error {
	ctx, cancel := context.WithTimeout(r.Context(), readyTimeout)
	defer cancel()
	if err := h.database.Ping(ctx); err != nil {
		slog.WarnContext(r.Context(), "readiness check failed", "error", err)
		return httpx.JSON(w, http.StatusServiceUnavailable, statusBody{Status: statusUnavailable})
	}
	return httpx.JSON(w, http.StatusOK, statusBody{Status: statusOK})
}
