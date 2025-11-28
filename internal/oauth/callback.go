// Package oauth provides OAuth authentication flow for Anthropic Max subscription.
package oauth

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"

	"proxycon/internal/config"
)

// Callback errors
var (
	// ErrCallbackTimeout indicates the OAuth callback was not received within the timeout period.
	ErrCallbackTimeout = errors.New("oauth callback timeout: no response received within the allowed time")

	// ErrPortInUse indicates the callback server port is already in use.
	ErrPortInUse = errors.New("oauth callback port is already in use")

	// ErrInvalidState indicates the state parameter does not match the expected value.
	ErrInvalidState = errors.New("oauth state mismatch: possible CSRF attack")

	// ErrMissingCode indicates the authorization code was not provided in the callback.
	ErrMissingCode = errors.New("oauth callback missing authorization code")

	// ErrCallbackError indicates an error was returned in the OAuth callback.
	ErrCallbackError = errors.New("oauth callback returned an error")

	// ErrServerNotStarted indicates an attempt to stop a server that was not started.
	ErrServerNotStarted = errors.New("callback server not started")
)

// CallbackResult contains the result of an OAuth callback.
type CallbackResult struct {
	Code  string
	State string
	Error error
}

// CallbackServer handles OAuth callbacks from the authorization server.
type CallbackServer struct {
	port          int
	path          string
	timeout       time.Duration
	expectedState string

	server     *http.Server
	listener   net.Listener
	resultChan chan CallbackResult
	mu         sync.Mutex
	started    bool
}

// NewCallbackServer creates a new OAuth callback server.
func NewCallbackServer(expectedState string) *CallbackServer {
	return &CallbackServer{
		port:          config.OAuthCallbackPort,
		path:          config.OAuthCallbackPath,
		timeout:       time.Duration(config.OAuthCallbackTimeout) * time.Minute,
		expectedState: expectedState,
		resultChan:    make(chan CallbackResult, 1),
	}
}

// Start starts the callback server and waits for the OAuth callback.
// Returns the authorization code on success, or an error on failure/timeout.
func (s *CallbackServer) Start(ctx context.Context) (string, error) {
	s.mu.Lock()
	if s.started {
		s.mu.Unlock()
		return "", errors.New("callback server already started")
	}

	// Create listener first to detect port conflicts early
	addr := fmt.Sprintf("127.0.0.1:%d", s.port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		s.mu.Unlock()
		if isAddrInUse(err) {
			return "", fmt.Errorf("%w: port %d", ErrPortInUse, s.port)
		}
		return "", fmt.Errorf("failed to start callback server: %w", err)
	}
	s.listener = listener

	// Create HTTP server with mux
	mux := http.NewServeMux()
	mux.HandleFunc(s.path, s.handleCallback)

	s.server = &http.Server{
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	s.started = true
	s.mu.Unlock()

	// Start serving in a goroutine
	serverErr := make(chan error, 1)
	go func() {
		if err := s.server.Serve(listener); err != nil && err != http.ErrServerClosed {
			serverErr <- err
		}
		close(serverErr)
	}()

	// Create timeout context
	timeoutCtx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	// Wait for callback, timeout, context cancellation, or server error
	select {
	case result := <-s.resultChan:
		s.shutdownServer()
		if result.Error != nil {
			return "", result.Error
		}
		return result.Code, nil

	case <-timeoutCtx.Done():
		s.shutdownServer()
		if ctx.Err() != nil {
			return "", fmt.Errorf("oauth flow cancelled: %w", ctx.Err())
		}
		return "", ErrCallbackTimeout

	case err := <-serverErr:
		s.shutdownServer()
		return "", fmt.Errorf("callback server error: %w", err)
	}
}

// Stop gracefully shuts down the callback server.
func (s *CallbackServer) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.started {
		return ErrServerNotStarted
	}

	return s.shutdownServerLocked()
}

// handleCallback processes the OAuth callback request.
func (s *CallbackServer) handleCallback(w http.ResponseWriter, r *http.Request) {
	// Only accept GET requests
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	query := r.URL.Query()

	// Check for error response from OAuth provider
	if errCode := query.Get("error"); errCode != "" {
		errDesc := query.Get("error_description")
		if errDesc == "" {
			errDesc = errCode
		}
		s.sendResult(CallbackResult{
			Error: fmt.Errorf("%w: %s", ErrCallbackError, errDesc),
		})
		s.renderErrorPage(w, "Authentication Failed", errDesc)
		return
	}

	// Extract authorization code
	code := query.Get("code")
	if code == "" {
		s.sendResult(CallbackResult{Error: ErrMissingCode})
		s.renderErrorPage(w, "Authentication Failed", "No authorization code received")
		return
	}

	// Validate state parameter (CSRF protection)
	state := query.Get("state")
	if state != s.expectedState {
		s.sendResult(CallbackResult{Error: ErrInvalidState})
		s.renderErrorPage(w, "Authentication Failed", "Security validation failed")
		return
	}

	// Success - send result and render success page
	s.sendResult(CallbackResult{Code: code, State: state})
	s.renderSuccessPage(w)
}

// sendResult sends a result to the result channel (non-blocking).
func (s *CallbackServer) sendResult(result CallbackResult) {
	select {
	case s.resultChan <- result:
	default:
		// Channel already has a result, ignore subsequent callbacks
	}
}

// shutdownServer gracefully shuts down the HTTP server.
func (s *CallbackServer) shutdownServer() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.shutdownServerLocked()
}

// shutdownServerLocked shuts down the server (caller must hold mutex).
func (s *CallbackServer) shutdownServerLocked() error {
	if !s.started || s.server == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err := s.server.Shutdown(ctx)
	s.started = false
	s.server = nil
	s.listener = nil

	return err
}

// renderSuccessPage renders the success HTML page to the browser.
func (s *CallbackServer) renderSuccessPage(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, successHTML)
}

// renderErrorPage renders an error HTML page to the browser.
func (s *CallbackServer) renderErrorPage(w http.ResponseWriter, title, message string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusBadRequest)
	fmt.Fprintf(w, errorHTML, title, message)
}

// isAddrInUse checks if the error indicates the address is already in use.
func isAddrInUse(err error) bool {
	var opErr *net.OpError
	if errors.As(err, &opErr) {
		return opErr.Op == "listen"
	}
	return false
}

// Address returns the callback server address.
func (s *CallbackServer) Address() string {
	return fmt.Sprintf("http://127.0.0.1:%d%s", s.port, s.path)
}

// HTML templates for callback responses
const successHTML = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Authentication Successful</title>
    <style>
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, sans-serif;
            display: flex;
            justify-content: center;
            align-items: center;
            min-height: 100vh;
            margin: 0;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
        }
        .container {
            text-align: center;
            padding: 40px;
            background: white;
            border-radius: 12px;
            box-shadow: 0 10px 40px rgba(0,0,0,0.2);
            max-width: 400px;
        }
        .success-icon {
            font-size: 64px;
            margin-bottom: 20px;
        }
        h1 {
            color: #2d3748;
            margin-bottom: 16px;
        }
        p {
            color: #718096;
            line-height: 1.6;
        }
        .note {
            margin-top: 24px;
            padding: 16px;
            background: #f7fafc;
            border-radius: 8px;
            font-size: 14px;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="success-icon">&#10003;</div>
        <h1>Authentication Successful</h1>
        <p>You have successfully authenticated with Anthropic.</p>
        <div class="note">
            You can close this window and return to the terminal.
        </div>
    </div>
</body>
</html>`

const errorHTML = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>%s</title>
    <style>
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, sans-serif;
            display: flex;
            justify-content: center;
            align-items: center;
            min-height: 100vh;
            margin: 0;
            background: linear-gradient(135deg, #f56565 0%, #c53030 100%);
        }
        .container {
            text-align: center;
            padding: 40px;
            background: white;
            border-radius: 12px;
            box-shadow: 0 10px 40px rgba(0,0,0,0.2);
            max-width: 400px;
        }
        .error-icon {
            font-size: 64px;
            margin-bottom: 20px;
        }
        h1 {
            color: #2d3748;
            margin-bottom: 16px;
        }
        p {
            color: #718096;
            line-height: 1.6;
        }
        .note {
            margin-top: 24px;
            padding: 16px;
            background: #fff5f5;
            border-radius: 8px;
            font-size: 14px;
            color: #c53030;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="error-icon">&#10007;</div>
        <h1>%s</h1>
        <div class="note">
            Please close this window and try again.
        </div>
    </div>
</body>
</html>`
