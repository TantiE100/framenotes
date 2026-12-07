package recovery

import (
	"context"
	"log/slog"
	"runtime/debug"
)

func Log(ctx context.Context, message string, attributes ...any) {
	recovered := recover()
	if recovered == nil {
		return
	}
	attributes = append(attributes, "panic", recovered, "stack", string(debug.Stack()))
	slog.ErrorContext(ctx, message, attributes...)
}
