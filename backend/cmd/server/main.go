package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"

	"subtrack/internal/app"
	"subtrack/internal/config"
	"subtrack/internal/logger"
)

func main() {
	if err := run(); err != nil {
		os.Exit(1)
	}
}

func run() (err error) {
	logger.Init()

	conf, err := config.NewConfig()
	if err != nil {
		slog.Error("init config failed", "err", err)
		return fmt.Errorf("init config: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	defer recoverPanic(&err)

	application, err := app.New(ctx, conf)
	if err != nil {
		slog.Error("app init failed", "err", err)
		return fmt.Errorf("init app: %w", err)
	}
	defer application.Close()

	slog.Info("starting subtrack", "addr", conf.App.HTTPAddr)

	if err := application.Run(ctx); err != nil {
		slog.Error("server failed", "err", err)
		return fmt.Errorf("run server: %w", err)
	}

	slog.Info("server stopped")
	return nil
}

func recoverPanic(err *error) {
	x := recover()
	if x == nil {
		return
	}
	*err = fmt.Errorf("panic: %v", x)
	slog.Error("captured panic", "err", *err, "stack", string(debug.Stack()))
}
