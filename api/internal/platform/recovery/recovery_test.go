package recovery

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
)

func capture(t *testing.T) *bytes.Buffer {
	t.Helper()
	var output bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&output, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return &output
}

func TestLogRecoversAndReportsThePanicWithItsContext(t *testing.T) {
	output := capture(t)
	func() {
		defer Log(context.Background(), "task panicked", "topic", "aquanode/device/state")
		panic("boom")
	}()
	logged := output.String()
	for _, want := range []string{`"msg":"task panicked"`, `"level":"ERROR"`, `"panic":"boom"`, `"topic":"aquanode/device/state"`, `"stack"`} {
		if !strings.Contains(logged, want) {
			t.Fatalf("log must contain %s, got %s", want, logged)
		}
	}
}

func TestLogStaysSilentWithoutAPanic(t *testing.T) {
	output := capture(t)
	func() {
		defer Log(context.Background(), "task panicked")
	}()
	if output.Len() != 0 {
		t.Fatalf("nothing to report, got %s", output.String())
	}
}
