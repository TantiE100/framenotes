package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestDispatchRejectsWhatIsNotACommand(t *testing.T) {
	cases := map[string][]string{
		"unknown command":     {"migrate"},
		"create without args": {"create-editor"},
		"create without name": {"create-editor", "ana@example.com"},
		"create with extras":  {"create-editor", "ana@example.com", "Ana", "extra"},
		"healthcheck extras":  {"healthcheck", "extra"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			var output bytes.Buffer
			err := dispatch(context.Background(), args, &output)
			if err == nil || !strings.Contains(err.Error(), "usage") && !strings.Contains(err.Error(), "create-editor <email> <name>") {
				t.Fatalf("the error must show how to use the command, got %v", err)
			}
			if output.Len() != 0 {
				t.Fatalf("a rejected command prints nothing, got %q", output.String())
			}
		})
	}
}

func TestCommandsNeedTheirVariables(t *testing.T) {
	for _, key := range []string{"POSTGRES_HOST", "POSTGRES_USER", "POSTGRES_PASSWORD", "POSTGRES_DB", "PORT", "ANTHROPIC_API_KEY", "MEDIA_DIR", "WHISPER_MODEL"} {
		t.Setenv(key, "")
	}
	cases := map[string][]string{
		"create-editor": {"create-editor", "ana@example.com", "Ana"},
		"serve":         {},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			err := dispatch(context.Background(), args, &bytes.Buffer{})
			if err == nil || !strings.Contains(err.Error(), "missing environment variables") {
				t.Fatalf("without configuration the command fails instead of using defaults, got %v", err)
			}
		})
	}
}
