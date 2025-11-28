package dashboard

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"time"

	"proxycon/internal/config"
	"proxycon/internal/oauth"
	"proxycon/internal/token"
	"proxycon/web"
)

// ServerConfig holds configuration for the dashboard server.
type ServerConfig struct {
	// Port is the port to listen on (default: 8318)
	Port int

	// Host is the host to bind to (default: 127.0.0.1)
	Host string

	// ReadTimeout is the maximum duration for reading the entire request
	ReadTimeout time.Duration

	// WriteTimeout is the maximum duration before timing out writes
	WriteTimeout time.Duration

	// IdleTimeout is the maximum duration to wait for the next request
	IdleTimeout time.Duration
}

// DefaultServerConfig returns default server configuration.
func DefaultServerConfig() ServerConfig {
	return ServerConfig{
		Port:         8318,
		Host:         "127.0.0.1",
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 0, // No timeout for SSE
		IdleTimeout:  120 * time.Second,
	}
}

// Server is the dashboard HTTP server.
type Server struct {
	httpServer    *http.Server
	store         *Store
	collector     *Collector
	config        ServerConfig
	appConfig     *config.Config
	logger        *slog.Logger
	tokenStorage  *token.Storage
	tokenRefresh  *token.Refresher
	authenticator *oauth.Authenticator
	startTime     time.Time
}

// ServerOption is a functional option for configuring a Server.
type ServerOption func(*Server)

// WithLogger sets the logger for the server.
func WithLogger(logger *slog.Logger) ServerOption {
	return func(s *Server) {
		s.logger = logger
	}
}

// WithServerConfig sets the server configuration.
func WithServerConfig(cfg ServerConfig) ServerOption {
	return func(s *Server) {
		s.config = cfg
	}
}

// WithAppConfig sets the application configuration.
func WithAppConfig(cfg *config.Config) ServerOption {
	return func(s *Server) {
		s.appConfig = cfg
	}
}

// WithTokenStorage sets the token storage.
func WithTokenStorage(storage *token.Storage) ServerOption {
	return func(s *Server) {
		s.tokenStorage = storage
	}
}

// WithTokenRefresher sets the token refresher.
func WithTokenRefresher(refresher *token.Refresher) ServerOption {
	return func(s *Server) {
		s.tokenRefresh = refresher
	}
}

// WithAuthenticator sets the OAuth authenticator.
func WithAuthenticator(auth *oauth.Authenticator) ServerOption {
	return func(s *Server) {
		s.authenticator = auth
	}
}

// NewServer creates a new dashboard server.
func NewServer(store *Store, collector *Collector, opts ...ServerOption) *Server {
	s := &Server{
		store:        store,
		collector:    collector,
		config:       DefaultServerConfig(),
		logger:       slog.Default(),
		tokenStorage: token.NewStorage(),
		startTime:    time.Now(),
	}

	for _, opt := range opts {
		opt(s)
	}

	// Create token refresher if not provided
	if s.tokenRefresh == nil {
		s.tokenRefresh = token.NewRefresher(s.tokenStorage)
	}

	// Create authenticator if not provided
	if s.authenticator == nil {
		s.authenticator = oauth.NewAuthenticator(oauth.WithStorage(s.tokenStorage))
	}

	// Load app config if not provided
	if s.appConfig == nil {
		cfg, err := config.Load()
		if err != nil {
			s.appConfig = config.New()
		} else {
			s.appConfig = cfg
		}
	}

	return s
}

// Start starts the dashboard server.
func (s *Server) Start(ctx context.Context) error {
	mux := http.NewServeMux()
	s.registerRoutes(mux)

	addr := fmt.Sprintf("%s:%d", s.config.Host, s.config.Port)

	s.httpServer = &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  s.config.ReadTimeout,
		WriteTimeout: s.config.WriteTimeout,
		IdleTimeout:  s.config.IdleTimeout,
	}

	s.logger.Info("starting dashboard server", "address", addr)

	// Start server in goroutine
	errCh := make(chan error, 1)
	go func() {
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
		close(errCh)
	}()

	// Wait for context cancellation or error
	select {
	case <-ctx.Done():
		s.logger.Info("context cancelled, shutting down dashboard server")
		return s.Shutdown(context.Background())
	case err := <-errCh:
		return err
	}
}

// StartAsync starts the server without blocking.
// Returns an error channel that will receive any server errors.
func (s *Server) StartAsync() (chan error, error) {
	mux := http.NewServeMux()
	s.registerRoutes(mux)

	addr := fmt.Sprintf("%s:%d", s.config.Host, s.config.Port)

	s.httpServer = &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  s.config.ReadTimeout,
		WriteTimeout: s.config.WriteTimeout,
		IdleTimeout:  s.config.IdleTimeout,
	}

	s.logger.Info("starting dashboard server", "address", addr)

	errCh := make(chan error, 1)
	go func() {
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
		close(errCh)
	}()

	return errCh, nil
}

// Shutdown gracefully shuts down the server.
func (s *Server) Shutdown(ctx context.Context) error {
	if s.httpServer == nil {
		return nil
	}

	s.logger.Info("shutting down dashboard server")

	// Create shutdown context with timeout
	shutdownCtx, cancel := context.WithTimeout(ctx, time.Duration(config.GracefulShutdownTimeout)*time.Second)
	defer cancel()

	if err := s.httpServer.Shutdown(shutdownCtx); err != nil {
		s.logger.Error("error during shutdown", "error", err)
		return err
	}

	s.logger.Info("dashboard server stopped")
	return nil
}

// Address returns the server address.
func (s *Server) Address() string {
	return fmt.Sprintf("%s:%d", s.config.Host, s.config.Port)
}

// registerRoutes registers all HTTP routes.
func (s *Server) registerRoutes(mux *http.ServeMux) {
	// API routes
	mux.HandleFunc("GET /api/status", s.handleStatus)
	mux.HandleFunc("GET /api/activity", s.handleActivity)
	mux.HandleFunc("GET /api/stats", s.handleStats)
	mux.HandleFunc("GET /api/config", s.handleConfigGet)
	mux.HandleFunc("POST /api/config", s.handleConfigPost)
	mux.HandleFunc("POST /api/login", s.handleLogin)
	mux.HandleFunc("POST /api/logout", s.handleLogout)
	mux.HandleFunc("POST /api/refresh", s.handleRefresh)
	mux.HandleFunc("GET /api/events", s.handleEvents)

	// Static files - serve embedded files from web package
	staticFS, err := fs.Sub(web.StaticFiles, "static")
	if err != nil {
		s.logger.Error("failed to create static file sub-filesystem", "error", err)
		return
	}

	fileServer := http.FileServer(http.FS(staticFS))

	// Handle root path
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			// Serve index.html for root
			r.URL.Path = "/index.html"
		}
		fileServer.ServeHTTP(w, r)
	})
}
