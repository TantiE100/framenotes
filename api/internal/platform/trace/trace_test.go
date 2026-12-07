package trace

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"testing"
)

func TestHandlerAddsTheTraceOfTheContext(t *testing.T) {
	var output bytes.Buffer
	logger := slog.New(NewHandler(slog.NewJSONHandler(&output, nil))).With("service", "api").WithGroup("detail")
	ctx := WithID(context.Background(), "trace-1234")
	logger.InfoContext(ctx, "state received", "topic", "framenotes/state")
	logger.Info("no trace here")

	lines := bytes.Split(bytes.TrimSpace(output.Bytes()), []byte("\n"))
	var traced, untraced map[string]any
	json.Unmarshal(lines[0], &traced)
	json.Unmarshal(lines[1], &untraced)
	if traced["service"] != "api" || traced["detail"].(map[string]any)["trace_id"] != "trace-1234" {
		t.Fatalf("the trace must be added to every record with a traced context: %s", lines[0])
	}
	if _, found := untraced["detail"]; found {
		t.Fatalf("a record without trace must not carry one: %s", lines[1])
	}
}

func TestIDs(t *testing.T) {
	first, second := NewID(), NewID()
	if first == second || !ValidID(first) || len(first) != 32 {
		t.Fatalf("ids are random and valid: %s %s", first, second)
	}
	for _, invalid := range []string{"", "short", "with spaces in it", "x;drop table"} {
		if ValidID(invalid) {
			t.Fatalf("%q must be invalid", invalid)
		}
	}
	if ID(context.Background()) != "" || ID(Start(context.Background())) == "" {
		t.Fatal("start opens a trace; a plain context has none")
	}
}
