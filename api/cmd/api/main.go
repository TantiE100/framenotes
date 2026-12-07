package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"framenotes/api/internal/app"
	"framenotes/api/internal/domain/ports"
	"framenotes/api/internal/infrastructure/outbound/anthropic"
	"framenotes/api/internal/infrastructure/outbound/bcrypt"
	"framenotes/api/internal/infrastructure/outbound/docx"
	"framenotes/api/internal/infrastructure/outbound/filesystem"
	"framenotes/api/internal/infrastructure/outbound/poppler"
	"framenotes/api/internal/infrastructure/outbound/pptx"
	"framenotes/api/internal/infrastructure/outbound/render"
	"framenotes/api/internal/infrastructure/outbound/spreadsheet"
	"framenotes/api/internal/platform/config"
	"framenotes/api/internal/platform/database"
	"framenotes/api/internal/platform/server"
	"framenotes/api/internal/platform/trace"
	"framenotes/api/internal/seed"
	"framenotes/api/migrations"
)

const (
	commandHealth = "healthcheck"
	commandSeed   = "seed"
)

func main() {
	slog.SetDefault(slog.New(trace.NewHandler(slog.NewJSONHandler(os.Stdout, nil))))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := dispatch(ctx, os.Args[1:])
	stop()
	if err == nil {
		return
	}
	if len(os.Args) > 1 {
		fmt.Fprintln(os.Stderr, "error:", err)
	} else {
		slog.Error("api stopped", "error", err)
	}
	os.Exit(1)
}

func dispatch(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return serve(ctx)
	}
	if len(args) != 1 {
		return fmt.Errorf("usage: run without arguments to start the API, or use %s or %s", commandHealth, commandSeed)
	}
	switch args[0] {
	case commandHealth:
		return healthcheck(ctx)
	case commandSeed:
		return seedDemo(ctx)
	}
	return fmt.Errorf("unknown command %q", args[0])
}

func build(ctx context.Context, settings config.Config, model ports.AgentModel, summarizer ports.Summarizer, analyst ports.Analyst) (*app.App, *database.DB, error) {
	version, err := database.Migrate(settings.DatabaseURL, migrations.Files)
	if err != nil {
		return nil, nil, err
	}
	slog.Info("database migrated", "version", version)
	db, err := database.Connect(ctx, settings.DatabaseURL)
	if err != nil {
		return nil, nil, err
	}
	application, err := app.New(app.Dependencies{
		DB: db, Store: filesystem.NewStore(settings.FilesDir), PDF: poppler.NewReader(), DOCX: docx.NewReader(), Sheets: spreadsheet.NewReader(), PPTX: pptx.NewReader(),
		Renderer: render.NewClient(settings.RenderURL), Model: model, Summarizer: summarizer, Analyst: analyst, Hasher: bcrypt.NewHasher(bcrypt.DefaultCost),
		Examples: seed.Examples(), Now: time.Now,
	})
	if err != nil {
		db.Close()
		return nil, nil, err
	}
	return application, db, nil
}

func serve(ctx context.Context) error {
	settings, err := config.Load()
	if err != nil {
		return err
	}
	claude := anthropic.NewClient(settings.AnthropicAPIKey)
	application, db, err := build(ctx, settings, claude, claude, claude)
	if err != nil {
		return err
	}
	defer db.Close()
	defer application.Stop()
	if err := application.Start(ctx); err != nil {
		return err
	}
	return server.Run(ctx, settings.Port, application.Handler())
}

func seedDemo(ctx context.Context) error {
	settings, err := config.Load()
	if err != nil {
		return err
	}
	password, err := config.LoadDemoPassword()
	if err != nil {
		return err
	}
	script := seed.NewScript()
	application, db, err := build(ctx, settings, script, script, script)
	if err != nil {
		return err
	}
	defer db.Close()
	defer application.Stop()
	if err := application.Templates.SyncBuiltin(ctx); err != nil {
		return err
	}
	script.Bind(application)
	return seed.Run(ctx, application, script, password)
}
