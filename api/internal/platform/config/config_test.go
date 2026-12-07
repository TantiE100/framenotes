package config_test

import (
	"strings"
	"testing"

	"framenotes/api/internal/platform/config"
)

func setDatabase(t *testing.T) {
	t.Setenv("POSTGRES_HOST", "db:5432")
	t.Setenv("POSTGRES_USER", "deploy")
	t.Setenv("POSTGRES_PASSWORD", "p@ss word")
	t.Setenv("POSTGRES_DB", "app")
}

func TestLoadReadsEverything(t *testing.T) {
	setDatabase(t)
	t.Setenv("PORT", "8080")
	t.Setenv("ANTHROPIC_API_KEY", "key")
	t.Setenv("FILES_DIR", "/srv/files")
	t.Setenv("RENDER_URL", "http://render:8080")
	loaded, err := config.Load()
	if err != nil || loaded.Port != 8080 || loaded.FilesDir != "/srv/files" || loaded.RenderURL != "http://render:8080" || loaded.AnthropicAPIKey != "key" {
		t.Fatalf("%+v %v", loaded, err)
	}
	if !strings.HasPrefix(loaded.DatabaseURL, "postgres://deploy:p%40ss%20word@db:5432/app?") || !strings.Contains(loaded.DatabaseURL, "statement_timeout=5000") {
		t.Fatal(loaded.DatabaseURL)
	}
}

func TestLoadReportsMissingVariables(t *testing.T) {
	for _, name := range []string{"POSTGRES_HOST", "POSTGRES_USER", "POSTGRES_PASSWORD", "POSTGRES_DB", "PORT", "ANTHROPIC_API_KEY", "FILES_DIR", "RENDER_URL", "DEMO_PASSWORD"} {
		t.Setenv(name, "")
	}
	if _, err := config.Load(); err == nil || !strings.Contains(err.Error(), "PORT") {
		t.Fatalf("%v", err)
	}
	if _, err := config.LoadDatabaseURL(); err == nil {
		t.Fatal("database")
	}
	if _, err := config.LoadPort(); err == nil {
		t.Fatal("port")
	}
	if _, err := config.LoadDemoPassword(); err == nil {
		t.Fatal("demo password")
	}
}

func TestPortsAndHelpers(t *testing.T) {
	for _, bad := range []string{"abc", "0", "70000"} {
		t.Setenv("PORT", bad)
		if _, err := config.LoadPort(); err == nil {
			t.Errorf("port %s", bad)
		}
	}
	t.Setenv("PORT", "9000")
	if port, err := config.LoadPort(); err != nil || port != 9000 {
		t.Fatal("good port")
	}
	setDatabase(t)
	if url, err := config.LoadDatabaseURL(); err != nil || url == "" {
		t.Fatal("database url")
	}
	t.Setenv("PORT", "x")
	setDatabase(t)
	t.Setenv("ANTHROPIC_API_KEY", "k")
	t.Setenv("FILES_DIR", "/f")
	t.Setenv("RENDER_URL", "http://r")
	if _, err := config.Load(); err == nil {
		t.Fatal("bad port in load")
	}
	t.Setenv("DEMO_PASSWORD", "secret")
	if value, err := config.LoadDemoPassword(); err != nil || value != "secret" {
		t.Fatal("demo")
	}
}
