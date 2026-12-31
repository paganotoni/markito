package main

import (
	"context"
	"log/slog"
	"markito/internal"
	"os"
	"os/signal"
	"syscall"

	_ "github.com/mattn/go-sqlite3" // sqlite3 driver
	"go.leapkit.dev/core/env"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	if err := env.Load(); err != nil {
		slog.Error("loading .env file", "error", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	s, err := internal.New()
	if err != nil {
		slog.Error("creating server", "error", err)
		os.Exit(1)
	}

	slog.Info("server started", "addr", s.Addr())
	if err := s.ListenAndServe(ctx); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
