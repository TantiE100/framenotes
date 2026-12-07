package main

import (
	"context"
	"strings"
	"testing"
)

func TestDispatchRejectsWhatIsNotACommand(t *testing.T) {
	cases := map[string][]string{
		"unknown command":    {"migrate"},
		"removed command":    {"create-editor", "ana@example.com", "Ana"},
		"healthcheck extras": {"healthcheck", "extra"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			err := dispatch(context.Background(), args)
			if err == nil || !strings.Contains(err.Error(), "usage") {
				t.Fatalf("the error must show how to use the command, got %v", err)
			}
		})
	}
}

func TestServeNeedsItsVariables(t *testing.T) {
	for _, key := range []string{"POSTGRES_HOST", "POSTGRES_USER", "POSTGRES_PASSWORD", "POSTGRES_DB", "PORT", "ANTHROPIC_API_KEY", "MEDIA_DIR", "WHISPER_MODEL", "DIARIZATION_SEGMENTATION_MODEL", "DIARIZATION_EMBEDDING_MODEL"} {
		t.Setenv(key, "")
	}
	err := dispatch(context.Background(), nil)
	if err == nil || !strings.Contains(err.Error(), "missing environment variables") {
		t.Fatalf("without configuration the API fails instead of using defaults, got %v", err)
	}
}
