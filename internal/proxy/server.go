package proxy

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"proxycon/internal/config"
	"proxycon/internal/token"
)

// Server wraps the HTTP server with graceful shutdown support.
type Server struct {
	httpServer *http.Server
	handler    *Handler
	config     *config.Config
	logger     *slog.Logger
	recorder   *ActivityRecorder
}

// ServerOption is a functional option for configuring a Server.
type ServerOption func(*Server)

// WithServerLogger sets a custom logger for the server.
func WithServerLogger(logger *slog.Logger) ServerOption {
	return func(s *Server) {
		s.logger = logger
	}
}

// WithServerActivityRecorder sets an activity recorder for the server.
func WithServerActivityRecorder(recorder *ActivityRecorder) ServerOption {
	return func(s *Server) {
		s.recorder = recorder
	}
}

// NewServer creates a new proxy Server.
func NewServer(cfg *config.Config, refresher *token.Refresher, opts ...ServerOption) *Server {
	logger := slog.Default()

	s := &Server{
		config: cfg,
		logger: logger,
	}

	// Apply options before creating handler
	for _, opt := range opts {
		opt(s)
	}

	// Create handler with logger and optional activity recorder
	handlerOpts := []HandlerOption{WithLogger(s.logger)}
	if s.recorder != nil {
		handlerOpts = append(handlerOpts, WithActivityRecorder(s.recorder))
	}
	handler := NewHandler(refresher, handlerOpts...)
	s.handler = handler

	// Configure HTTP server
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	s.httpServer = &http.Server{
		Addr:         addr,
		Handler:      handler,
		ReadTimeout:  time.Duration(config.DefaultReadTimeout) * time.Second,
		WriteTimeout: time.Duration(config.DefaultWriteTimeout) * time.Second,
		IdleTimeout:  time.Duration(config.DefaultIdleTimeout) * time.Second,
	}

	return s
}

// Start begins listening for requests on the configured address.
// It blocks until the server is stopped or encounters an error.
func (s *Server) Start(ctx context.Context) error {
	// Verify we're binding to localhost only (PROXY-08 security requirement)
	if s.config.Server.Host != config.DefaultHost && s.config.Server.Host != "localhost" {
		s.logger.Warn("server binding to non-localhost address",
			slog.String("host", s.config.Server.Host),
		)
	}

	s.logger.Info("starting proxy server",
		slog.String("address", s.httpServer.Addr),
	)

	// Create listener
	listener, err := net.Listen("tcp", s.httpServer.Addr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", s.httpServer.Addr, err)
	}

	s.logger.Info("proxy server listening",
		slog.String("address", s.httpServer.Addr),
	)

	// Start serving in goroutine
	errCh := make(chan error, 1)
	go func() {
		if err := s.httpServer.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	// Wait for context cancellation or error
	select {
	case <-ctx.Done():
		return s.Shutdown(context.Background())
	case err := <-errCh:
		return err
	}
}

// Shutdown gracefully stops the server with a timeout.
// It waits for in-flight requests to complete before returning.
func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info("shutting down proxy server")

	// Create shutdown context with timeout
	shutdownTimeout := time.Duration(config.GracefulShutdownTimeout) * time.Second
	shutdownCtx, cancel := context.WithTimeout(ctx, shutdownTimeout)
	defer cancel()

	if err := s.httpServer.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("failed to shutdown server gracefully: %w", err)
	}

	s.logger.Info("proxy server stopped")
	return nil
}

// Address returns the server's listening address.
func (s *Server) Address() string {
	return s.httpServer.Addr
}

// RunWithSignals starts the server and handles OS signals for graceful shutdown.
// It listens for SIGTERM and SIGINT signals and triggers shutdown.
func (s *Server) RunWithSignals(ctx context.Context) error {
	// Create context that cancels on signals
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Set up signal handling
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)

	// Handle signals in goroutine
	go func() {
		select {
		case sig := <-sigCh:
			s.logger.Info("received shutdown signal",
				slog.String("signal", sig.String()),
			)
			cancel()
		case <-ctx.Done():
		}
	}()

	return s.Start(ctx)
}

// Handler returns the underlying proxy handler (useful for testing).
func (s *Server) Handler() *Handler {
	return s.handler
}
