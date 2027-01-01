package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// HTTP wraps an http.Server with graceful shutdown.
type HTTP struct {
	srv    *http.Server
	shutdownTimeout time.Duration
}

// NewHTTP creates a new HTTP server wrapper.
func NewHTTP(addr string, handler http.Handler, readTimeout, writeTimeout, shutdownTimeout time.Duration) *HTTP {
	return &HTTP{
		srv: &http.Server{
			Addr:         addr,
			Handler:      handler,
			ReadTimeout:  readTimeout,
			WriteTimeout: writeTimeout,
		},
		shutdownTimeout: shutdownTimeout,
	}
}

// Run starts the server and blocks until ctx is cancelled, then shuts down gracefully.
func (s *HTTP) Run(ctx context.Context) error {
	errCh := make(chan error, 1)

	go func() {
		if err := s.srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("listen: %w", err)
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), s.shutdownTimeout)
		defer cancel()
		if err := s.srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown: %w", err)
		}
		return nil
	}
}