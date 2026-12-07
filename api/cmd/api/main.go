package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"framenotes/api/internal/app"
	"framenotes/api/internal/infrastructure/outbound/anthropic"
	"framenotes/api/internal/infrastructure/outbound/bcrypt"
	"framenotes/api/internal/infrastructure/outbound/ffmpeg"
	"framenotes/api/internal/infrastructure/outbound/filesystem"
	"framenotes/api/internal/infrastructure/outbound/sherpa"
	"framenotes/api/internal/infrastructure/outbound/whisper"
	"framenotes/api/internal/platform/config"
	"framenotes/api/internal/platform/database"
	"framenotes/api/internal/platform/server"
	"framenotes/api/internal/platform/trace"
	"framenotes/api/migrations"
)

const commandHealth = "healthcheck"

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
	if args[0] != commandHealth || len(args) != 1 {
		return fmt.Errorf("usage: run without arguments to start the API or use %s", commandHealth)
	}
	return healthcheck(ctx)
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
		Store:       filesystem.NewStore(settings.MediaDir),
		Processor:   ffmpeg.NewProcessor(),
		Diarizer:    sherpa.NewDiarizer(settings.SegmentationModel, settings.EmbeddingModel),
		Transcriber: whisper.NewTranscriber(settings.WhisperModel),
		Describer:   claude,
		Writer:      claude,
		Finder:      claude,
		Answerer:    claude,
		Hasher:      bcrypt.NewHasher(bcrypt.DefaultCost),
		Random:      rand.Reader,
		Now:         time.Now,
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
