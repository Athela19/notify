package app

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"notifwa/internal/platform/config"
	"notifwa/internal/platform/logger"
)

type RunFunc func(context.Context, *slog.Logger, config.Config) error

func Main(name string, run RunFunc) {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", name, err)
		os.Exit(1)
	}

	log := logger.New(cfg.LogLevel).With("service", name, "env", cfg.Env)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Info("service starting")
	if err := run(ctx, log, cfg); err != nil {
		log.Error("service failed", "error", err)
		os.Exit(1)
	}
	log.Info("service stopped")
}
