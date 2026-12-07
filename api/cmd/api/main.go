package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"framenotes/api/internal/app"
	"framenotes/api/internal/infrastructure/outbound/anthropic"
	"framenotes/api/internal/infrastructure/outbound/bcrypt"
	"framenotes/api/internal/infrastructure/outbound/ffmpeg"
	"framenotes/api/internal/infrastructure/outbound/filesystem"
	"framenotes/api/internal/infrastructure/outbound/whisper"
	"framenotes/api/internal/platform/config"
	"framenotes/api/internal/platform/database"
	"framenotes/api/internal/platform/server"
	"framenotes/api/internal/platform/trace"
	"framenotes/api/migrations"
)

const (
	commandCreateEditor = "create-editor"
	commandHealth       = "healthcheck"
	createEditorUsage   = commandCreateEditor + " <email> <name>"
)

func main() {
	slog.SetDefault(slog.New(trace.NewHandler(slog.NewJSONHandler(os.Stdout, nil))))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := dispatch(ctx, os.Args[1:], os.Stdout)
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

func dispatch(ctx context.Context, args []string, output io.Writer) error {
	if len(args) == 0 {
		return serve(ctx)
	}
	switch args[0] {
	case commandHealth:
		if len(args) != 1 {
			return fmt.Errorf("usage: %s", commandHealth)
		}
		return healthcheck(ctx)
	case commandCreateEditor:
		if len(args) != 3 {
			return fmt.Errorf("usage: %s", createEditorUsage)
		}
		return createEditor(ctx, args[1], args[2], output)
	default:
		return fmt.Errorf("unknown command %q: run without arguments to start the API or use %s or %s", args[0], createEditorUsage, commandHealth)
	}
}

func createEditor(ctx context.Context, email, name string, output io.Writer) error {
	databaseURL, err := config.LoadDatabaseURL()
	if err != nil {
		return err
	}
	db, err := database.Connect(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	return app.CreateEditor(ctx, app.EditorDependencies{DB: db, BcryptCost: bcrypt.DefaultCost, Random: rand.Reader, Output: output}, email, name)
}

func serve(ctx context.Context) error {
	settings, err := config.Load()
	if err != nil {
		return err
	}

	version, err := database.Migrate(settings.DatabaseURL, migrations.Files)
	if err != nil {
		return err
	}
	slog.Info("database migrated", "version", version)

	db, err := database.Connect(ctx, settings.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	slog.Info("database connected")

	claude := anthropic.NewClient(settings.AnthropicAPIKey)
	application, err := app.New(app.Dependencies{
		DB:          db,
		Media:       filesystem.NewStore(settings.MediaDir),
		Processor:   ffmpeg.NewProcessor(),
		Transcriber: whisper.NewTranscriber(settings.WhisperModel),
		Writer:      claude,
		Verifier:    claude,
		Assistant:   claude,
		BcryptCost:  bcrypt.DefaultCost,
		Random:      rand.Reader,
	})
	if err != nil {
		return err
	}
	defer application.Stop()
	if err := application.Start(ctx); err != nil {
		return err
	}
	return server.Run(ctx, settings.Port, application.Handler())
}
