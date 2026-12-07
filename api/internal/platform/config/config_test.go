package config

import (
	"strings"
	"testing"
)

func setValidEnv(t *testing.T) {
	t.Setenv("PORT", "8080")
	t.Setenv("POSTGRES_HOST", "database:5432")
	t.Setenv("POSTGRES_USER", "framenotes_app")
	t.Setenv("POSTGRES_PASSWORD", "p@ss word")
	t.Setenv("POSTGRES_DB", "framenotes_db")
	t.Setenv("ANTHROPIC_API_KEY", "key")
	t.Setenv("MEDIA_DIR", "/media")
	t.Setenv("WHISPER_MODEL", "/models/model.bin")
	t.Setenv("DIARIZATION_SEGMENTATION_MODEL", "/models/segmentation.onnx")
	t.Setenv("DIARIZATION_EMBEDDING_MODEL", "/models/embedding.onnx")
}

func TestLoadValid(t *testing.T) {
	setValidEnv(t)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != 8080 || cfg.AnthropicAPIKey != "key" || cfg.MediaDir != "/media" || cfg.WhisperModel != "/models/model.bin" || cfg.SegmentationModel != "/models/segmentation.onnx" || cfg.EmbeddingModel != "/models/embedding.onnx" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	if cfg.DatabaseURL != "postgres://framenotes_app:p%40ss%20word@database:5432/framenotes_db?sslmode=disable&statement_timeout=5000" {
		t.Fatalf("unexpected database url: %s", cfg.DatabaseURL)
	}
}

func TestLoadReportsAllMissingVariables(t *testing.T) {
	setValidEnv(t)
	t.Setenv("MEDIA_DIR", "")
	t.Setenv("POSTGRES_DB", "")
	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "MEDIA_DIR") || !strings.Contains(err.Error(), "POSTGRES_DB") {
		t.Fatalf("expected both missing variables in error, got %v", err)
	}
}

func TestLoadRejectsBlankVariables(t *testing.T) {
	setValidEnv(t)
	t.Setenv("WHISPER_MODEL", "   ")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "WHISPER_MODEL") {
		t.Fatalf("a blank value is a missing value, got %v", err)
	}
}

func TestLoadDatabaseURLNeedsOnlyTheDatabaseVariables(t *testing.T) {
	t.Setenv("POSTGRES_HOST", "database:5432")
	t.Setenv("POSTGRES_USER", "framenotes_app")
	t.Setenv("POSTGRES_PASSWORD", "p@ss word")
	t.Setenv("POSTGRES_DB", "framenotes_db")
	t.Setenv("PORT", "")
	url, err := LoadDatabaseURL()
	if err != nil || url != "postgres://framenotes_app:p%40ss%20word@database:5432/framenotes_db?sslmode=disable&statement_timeout=5000" {
		t.Fatalf("the reset command does not need the HTTP or AI settings: %q %v", url, err)
	}
	t.Setenv("POSTGRES_PASSWORD", "")
	if _, err := LoadDatabaseURL(); err == nil || !strings.Contains(err.Error(), "POSTGRES_PASSWORD") {
		t.Fatalf("a missing database variable fails, got %v", err)
	}
}

func TestLoadRejectsInvalidPort(t *testing.T) {
	for _, port := range []string{"abc", "0", "70000"} {
		setValidEnv(t)
		t.Setenv("PORT", port)
		if _, err := Load(); err == nil {
			t.Fatalf("expected error for PORT=%s", port)
		}
	}
}

func TestLoadPortNeedsOnlyThePort(t *testing.T) {
	t.Setenv("PORT", "8080")
	t.Setenv("POSTGRES_HOST", "")
	port, err := LoadPort()
	if err != nil || port != 8080 {
		t.Fatalf("the healthcheck needs only PORT: %d %v", port, err)
	}
	t.Setenv("PORT", "70000")
	if _, err := LoadPort(); err == nil {
		t.Fatal("an out of range port fails")
	}
	t.Setenv("PORT", "")
	if _, err := LoadPort(); err == nil || !strings.Contains(err.Error(), "PORT") {
		t.Fatalf("a missing port fails, got %v", err)
	}
}
