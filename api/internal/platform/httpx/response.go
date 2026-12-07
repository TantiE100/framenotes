package httpx

import (
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"net/http"
	"strconv"

	"framenotes/api/internal/platform/failure"
)

const unexpectedMessage = "Ocurrió un error inesperado. Intenta de nuevo."

var failureStatus = map[failure.Type]int{
	failure.TypeInvalid:         http.StatusBadRequest,
	failure.TypeNotFound:        http.StatusNotFound,
	failure.TypeConflict:        http.StatusConflict,
	failure.TypeUnauthorized:    http.StatusUnauthorized,
	failure.TypeForbidden:       http.StatusForbidden,
	failure.TypeTooManyRequests: http.StatusTooManyRequests,
	failure.TypeUnavailable:     http.StatusServiceUnavailable,
	failure.TypeTooLarge:        http.StatusRequestEntityTooLarge,
}

type ErrorBody struct {
	Error string `json:"error"`
	Code  string `json:"code"`
	Field string `json:"field,omitempty"`
}

type List[T any] struct {
	Items []T `json:"items"`
}

func JSON(w http.ResponseWriter, status int, value any) error {
	writeJSON(w, status, value)
	return nil
}

func Items[T any](w http.ResponseWriter, items []T) error {
	if items == nil {
		items = []T{}
	}
	return JSON(w, http.StatusOK, List[T]{Items: items})
}

func Created(w http.ResponseWriter, location string, value any) error {
	w.Header().Set("Location", location)
	return JSON(w, http.StatusCreated, value)
}

func NoContent(w http.ResponseWriter) error {
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	var known *failure.Error
	if errors.As(err, &known) {
		if known.RetryAfter > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(known.RetryAfter.Seconds()))))
		}
		writeJSON(w, failureStatus[known.Type], ErrorBody{Error: known.Message, Code: known.Code, Field: known.Field})
		return
	}
	slog.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "error", err)
	writeJSON(w, http.StatusInternalServerError, ErrorBody{Error: unexpectedMessage, Code: failure.CodeInternal})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		slog.Error("write json response failed", "error", err)
	}
}
