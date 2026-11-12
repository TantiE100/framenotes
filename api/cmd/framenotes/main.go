package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"framenotes/internal/assistant"
	"framenotes/internal/config"
	"framenotes/internal/database"
	"framenotes/internal/review"
	"framenotes/internal/server"
)

func main() {
	if err := run(); err != nil {
		slog.Error("framenotes stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg := config.Load(".env")
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.Open(ctx, cfg.DBFile)
	if err != nil {
		return err
	}
	defer db.Close()

	repo := review.NewRepository(db)
	var replier assistant.Replier
	if cfg.AnthropicAPIKey != "" {
		replier = assistant.NewClaude(cfg.AnthropicAPIKey, cfg.AnthropicModel)
	} else {
		slog.Warn("assistant disabled: ANTHROPIC_API_KEY is not set")
	}

	handler := server.New(server.Options{
		Review:    review.NewHandler(repo),
		Assistant: assistant.NewHandler(repo, replier),
		WebDir:    cfg.WebDir,
		MediaDir:  cfg.MediaDir,
	})
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	failed := make(chan error, 1)
	go func() {
		slog.Info("framenotes listening", "addr", srv.Addr, "database", cfg.DBFile)
		failed <- srv.ListenAndServe()
	}()

	select {
	case err := <-failed:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return srv.Shutdown(shutdown)
	}
}
