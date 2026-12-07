package trace

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"regexp"
)

const logKey = "trace_id"

var validID = regexp.MustCompile(`^[A-Za-z0-9-]{8,64}$`)

type idKey struct{}

func NewID() string {
	buffer := make([]byte, 16)
	rand.Read(buffer)
	return hex.EncodeToString(buffer)
}

func ValidID(id string) bool {
	return validID.MatchString(id)
}

func WithID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, idKey{}, id)
}

func Start(ctx context.Context) context.Context {
	return WithID(ctx, NewID())
}

func ID(ctx context.Context) string {
	id, _ := ctx.Value(idKey{}).(string)
	return id
}

type Handler struct {
	next slog.Handler
}

func NewHandler(next slog.Handler) Handler {
	return Handler{next: next}
}

func (h Handler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.next.Enabled(ctx, level)
}

func (h Handler) Handle(ctx context.Context, record slog.Record) error {
	if id := ID(ctx); id != "" {
		record.AddAttrs(slog.String(logKey, id))
	}
	return h.next.Handle(ctx, record)
}

func (h Handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return Handler{next: h.next.WithAttrs(attrs)}
}

func (h Handler) WithGroup(name string) slog.Handler {
	return Handler{next: h.next.WithGroup(name)}
}
