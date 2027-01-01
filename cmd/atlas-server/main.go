package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"anthology-dav/internal/infrastructure/config"
	"anthology-dav/internal/infrastructure/database"
	"anthology-dav/internal/infrastructure/di"
	"anthology-dav/internal/infrastructure/logger"
	"anthology-dav/internal/infrastructure/telemetry"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	// Configuration
	cfg, err := config.Load(".")
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	// Logger
	log, err := logger.New(cfg.Log)
	if err != nil {
		return fmt.Errorf("create logger: %w", err)
	}
	defer log.Sync()

	// Context with signal handling
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Telemetry
	telemetryShutdown, err := telemetry.Setup(ctx, cfg.Telemetry)
	if err != nil {
		log.Slog.Warn("telemetry setup failed", "error", err)
	}

	// Database
	pool, err := database.NewPostgres(ctx, cfg.Database)
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	defer pool.Close()

	// Build container with all dependencies
	container, err := di.NewContainer(ctx)
	if err != nil {
		return fmt.Errorf("build container: %w", err)
	}
	defer container.Close(ctx)

	// HTTP Server
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	server := &http.Server{
		Addr:    addr,
		Handler: container.Router,
	}

	// Graceful shutdown
	errCh := make(chan error, 1)
	go func() {
		log.Slog.Info("starting server", "addr", addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- fmt.Errorf("listen: %w", err)
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		log.Slog.Info("shutting down server")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
		defer cancel()

		if telemetryShutdown != nil {
			if err := telemetryShutdown(shutdownCtx); err != nil {
				log.Slog.Error("telemetry shutdown failed", "error", err)
			}
		}

		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown: %w", err)
		}
		log.Slog.Info("server stopped")
		return nil
	}
}