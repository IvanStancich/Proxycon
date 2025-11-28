package proxy

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"proxycon/internal/config"
	"proxycon/internal/token"
)

// ActivityRecorder holds function references for recording proxy activity.
// This approach avoids interface matching issues with return types.
type ActivityRecorder struct {
	// RecordRequest records an incoming request event.
	RecordRequest func(method, path, model string, streaming bool)
	// RecordResponse records a response event with status and latency.
	RecordResponse func(method, path, model string, status int, startTime time.Time, streaming bool)
	// RecordError records an error event.
	RecordError func(method, path, model string, errMsg string, streaming bool)
}

// Error codes for proxy errors
const (
	ErrCodeTokenError     = "token_error"
	ErrCodeUpstreamError  = "upstream_error"
	ErrCodeInternalError  = "internal_error"
	ErrCodeConnectionError = "connection_error"
)

// ProxyError represents an error response from the proxy.
type ProxyError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
	Code    string `json:"code"`
}

// ProxyErrorResponse is the JSON response format for errors.
type ProxyErrorResponse struct {
	Error ProxyError `json:"error"`
}

// Handler is the main HTTP handler for proxying requests to the Anthropic API.
type Handler struct {
	tokenRefresher *token.Refresher
	httpClient     *http.Client
	upstreamURL    string
	logger         *slog.Logger
	recorder       *ActivityRecorder
}

// HandlerOption is a functional option for configuring a Handler.
type HandlerOption func(*Handler)

// WithHTTPClient sets a custom HTTP client for upstream requests.
func WithHandlerHTTPClient(client *http.Client) HandlerOption {
	return func(h *Handler) {
		h.httpClient = client
	}
}

// WithLogger sets a custom logger for the handler.
func WithLogger(logger *slog.Logger) HandlerOption {
	return func(h *Handler) {
		h.logger = logger
	}
}

// WithUpstreamURL sets a custom upstream URL (useful for testing).
func WithUpstreamURL(url string) HandlerOption {
	return func(h *Handler) {
		h.upstreamURL = url
	}
}

// WithActivityRecorder sets an activity recorder for the handler.
func WithActivityRecorder(recorder *ActivityRecorder) HandlerOption {
	return func(h *Handler) {
		h.recorder = recorder
	}
}

// NewHandler creates a new proxy Handler.
func NewHandler(refresher *token.Refresher, opts ...HandlerOption) *Handler {
	h := &Handler{
		tokenRefresher: refresher,
		httpClient: &http.Client{
			Timeout: 0, // No timeout for streaming support
		},
		upstreamURL: config.AnthropicAPIBaseURL,
		logger:      slog.Default(),
	}

	for _, opt := range opts {
		opt(h)
	}

	return h
}

// ServeHTTP implements http.Handler interface.
// It handles incoming requests, transforms them, and forwards to the Anthropic API.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	startTime := time.Now()

	// Extract model and streaming info from request body (before consuming it)
	model, isStreaming, err := h.extractRequestInfo(r)
	if err != nil {
		h.logger.Error("failed to extract request info",
			slog.String("error_type", fmt.Sprintf("%T", err)),
		)
		h.recordError(r.Method, r.URL.Path, model, "Failed to parse request body", isStreaming)
		h.writeError(w, http.StatusBadRequest, ErrCodeInternalError, "Failed to parse request body")
		return
	}

	// Record incoming request
	h.recordRequest(r.Method, r.URL.Path, model, isStreaming)

	// Get valid token (may trigger refresh)
	tkn, err := h.tokenRefresher.GetValidToken(ctx)
	if err != nil {
		h.logger.Error("failed to get valid token",
			slog.String("error_type", fmt.Sprintf("%T", err)),
		)
		h.recordError(r.Method, r.URL.Path, model, "Authentication required", isStreaming)
		h.writeError(w, http.StatusUnauthorized, ErrCodeTokenError, "Authentication required. Please run 'proxycon login'.")
		return
	}

	// Transform request headers
	upstreamReq := TransformRequest(r, tkn.AccessToken)

	// Build upstream URL
	upstreamURL, err := h.buildUpstreamURL(r)
	if err != nil {
		h.logger.Error("failed to build upstream URL",
			slog.String("error_type", fmt.Sprintf("%T", err)),
		)
		h.recordError(r.Method, r.URL.Path, model, "Failed to build upstream URL", isStreaming)
		h.writeError(w, http.StatusInternalServerError, ErrCodeInternalError, "Failed to build upstream URL")
		return
	}

	// Update request URL
	upstreamReq.URL = upstreamURL
	upstreamReq.RequestURI = "" // Must be cleared for client requests

	// Log request (without sensitive data)
	h.logger.Info("proxying request",
		slog.String("method", r.Method),
		slog.String("path", r.URL.Path),
		slog.String("model", model),
		slog.Bool("streaming", isStreaming),
	)

	// Execute request with retry logic
	resp, err := h.executeWithRetry(ctx, upstreamReq, isStreaming)
	if err != nil {
		h.logger.Error("upstream request failed",
			slog.String("error_type", fmt.Sprintf("%T", err)),
		)
		h.recordError(r.Method, r.URL.Path, model, "Failed to connect to upstream API", isStreaming)
		h.writeError(w, http.StatusBadGateway, ErrCodeConnectionError, "Failed to connect to upstream API")
		return
	}
	defer resp.Body.Close()

	// Handle 401 - try force refresh and retry once
	if resp.StatusCode == http.StatusUnauthorized {
		resp.Body.Close()
		resp, err = h.handleUnauthorized(ctx, upstreamReq, isStreaming)
		if err != nil {
			h.logger.Error("retry after token refresh failed",
				slog.String("error_type", fmt.Sprintf("%T", err)),
			)
			h.recordError(r.Method, r.URL.Path, model, "Token refresh failed", isStreaming)
			h.writeError(w, http.StatusUnauthorized, ErrCodeTokenError, "Token refresh failed. Please run 'proxycon login'.")
			return
		}
		defer resp.Body.Close()

		// If still unauthorized, pass through the response
		if resp.StatusCode == http.StatusUnauthorized {
			h.logger.Warn("still unauthorized after token refresh")
		}
	}

	// Log response (without body)
	h.logger.Info("upstream response",
		slog.Int("status", resp.StatusCode),
	)

	// Transform and forward response
	resp = TransformResponse(resp)

	if isStreaming && resp.StatusCode == http.StatusOK {
		if err := StreamResponse(w, resp); err != nil {
			h.logger.Error("streaming response failed",
				slog.String("error_type", fmt.Sprintf("%T", err)),
			)
			// Can't write error response as headers are already sent
			// Still record the response with the status we got
			h.recordResponse(r.Method, r.URL.Path, model, resp.StatusCode, startTime, isStreaming)
			return
		}
	} else {
		if err := CopyResponse(w, resp); err != nil {
			h.logger.Error("copying response failed",
				slog.String("error_type", fmt.Sprintf("%T", err)),
			)
			// Can't write error response as headers may already be sent
			// Still record the response with the status we got
			h.recordResponse(r.Method, r.URL.Path, model, resp.StatusCode, startTime, isStreaming)
			return
		}
	}

	// Record successful response
	h.recordResponse(r.Method, r.URL.Path, model, resp.StatusCode, startTime, isStreaming)
}

// executeWithRetry executes the request with retry logic for 5xx and connection errors.
// It does not retry 4xx errors.
func (h *Handler) executeWithRetry(ctx context.Context, req *http.Request, isStreaming bool) (*http.Response, error) {
	var lastErr error
	delay := time.Duration(config.InitialRetryDelay) * time.Second

	for attempt := 0; attempt < config.MaxRetries; attempt++ {
		// Clone request for retry (body needs to be re-readable)
		reqCopy, err := h.cloneRequest(req)
		if err != nil {
			return nil, fmt.Errorf("failed to clone request: %w", err)
		}

		resp, err := h.httpClient.Do(reqCopy)
		if err != nil {
			lastErr = err
			h.logger.Warn("request failed, will retry",
				slog.Int("attempt", attempt+1),
				slog.Int("max_attempts", config.MaxRetries),
			)
			if attempt < config.MaxRetries-1 {
				select {
				case <-ctx.Done():
					return nil, ctx.Err()
				case <-time.After(delay):
					delay = h.nextDelay(delay)
				}
			}
			continue
		}

		// Don't retry 4xx errors
		if resp.StatusCode >= 400 && resp.StatusCode < 500 {
			return resp, nil
		}

		// Retry 5xx errors
		if resp.StatusCode >= 500 {
			lastErr = fmt.Errorf("upstream returned status %d", resp.StatusCode)
			resp.Body.Close()
			h.logger.Warn("upstream returned 5xx, will retry",
				slog.Int("status", resp.StatusCode),
				slog.Int("attempt", attempt+1),
				slog.Int("max_attempts", config.MaxRetries),
			)
			if attempt < config.MaxRetries-1 {
				select {
				case <-ctx.Done():
					return nil, ctx.Err()
				case <-time.After(delay):
					delay = h.nextDelay(delay)
				}
			}
			continue
		}

		return resp, nil
	}

	return nil, fmt.Errorf("max retries exceeded: %w", lastErr)
}

// handleUnauthorized handles 401 responses by force-refreshing the token and retrying.
func (h *Handler) handleUnauthorized(ctx context.Context, req *http.Request, isStreaming bool) (*http.Response, error) {
	h.logger.Info("received 401, attempting token refresh")

	// Force refresh the token
	newToken, err := h.tokenRefresher.ForceRefresh(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh token: %w", err)
	}

	// Update request with new token
	req.Header.Set("Authorization", "Bearer "+newToken.AccessToken)

	// Clone and retry
	reqCopy, err := h.cloneRequest(req)
	if err != nil {
		return nil, fmt.Errorf("failed to clone request: %w", err)
	}

	return h.httpClient.Do(reqCopy)
}

// buildUpstreamURL constructs the full upstream URL from the request.
func (h *Handler) buildUpstreamURL(r *http.Request) (*url.URL, error) {
	upstream, err := url.Parse(h.upstreamURL)
	if err != nil {
		return nil, fmt.Errorf("invalid upstream URL: %w", err)
	}

	// Preserve path and query from original request
	upstream.Path = r.URL.Path
	upstream.RawQuery = r.URL.RawQuery

	return upstream, nil
}

// cloneRequest creates a copy of the request with a fresh body.
func (h *Handler) cloneRequest(req *http.Request) (*http.Request, error) {
	clone := req.Clone(req.Context())

	if req.Body != nil {
		bodyBytes, err := io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}
		req.Body = io.NopCloser(bytes.NewReader(bodyBytes))
		clone.Body = io.NopCloser(bytes.NewReader(bodyBytes))
		clone.ContentLength = int64(len(bodyBytes))
	}

	return clone, nil
}

// nextDelay calculates the next retry delay using exponential backoff.
func (h *Handler) nextDelay(current time.Duration) time.Duration {
	next := time.Duration(float64(current) * config.RetryBackoffMultiplier)
	maxDelay := time.Duration(config.MaxRetryDelay) * time.Second
	if next > maxDelay {
		return maxDelay
	}
	return next
}

// writeError writes a JSON error response.
func (h *Handler) writeError(w http.ResponseWriter, statusCode int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	errResp := ProxyErrorResponse{
		Error: ProxyError{
			Type:    "proxy_error",
			Message: message,
			Code:    code,
		},
	}

	if err := json.NewEncoder(w).Encode(errResp); err != nil {
		h.logger.Error("failed to write error response",
			slog.String("error_type", fmt.Sprintf("%T", err)),
		)
	}
}

// extractRequestInfo extracts model name and streaming flag from the request body.
// It reads the body, extracts the info, and restores the body for further processing.
func (h *Handler) extractRequestInfo(r *http.Request) (model string, streaming bool, err error) {
	if r.Body == nil {
		return "", false, nil
	}

	// Read the body
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		return "", false, err
	}

	// Restore the body for further processing
	r.Body = io.NopCloser(bytes.NewReader(bodyBytes))

	// If empty body, return defaults
	if len(bodyBytes) == 0 {
		return "", false, nil
	}

	// Parse JSON to extract model and stream fields
	var reqBody struct {
		Model  string `json:"model"`
		Stream bool   `json:"stream"`
	}

	if err := json.Unmarshal(bodyBytes, &reqBody); err != nil {
		// If we can't parse the JSON, that's okay - just return defaults
		// The request might not be a JSON request
		return "", false, nil
	}

	return reqBody.Model, reqBody.Stream, nil
}

// recordRequest records an incoming request if a recorder is configured.
func (h *Handler) recordRequest(method, path, model string, streaming bool) {
	if h.recorder != nil && h.recorder.RecordRequest != nil {
		h.recorder.RecordRequest(method, path, model, streaming)
	}
}

// recordResponse records a response if a recorder is configured.
func (h *Handler) recordResponse(method, path, model string, status int, startTime time.Time, streaming bool) {
	if h.recorder != nil && h.recorder.RecordResponse != nil {
		h.recorder.RecordResponse(method, path, model, status, startTime, streaming)
	}
}

// recordError records an error if a recorder is configured.
func (h *Handler) recordError(method, path, model string, errMsg string, streaming bool) {
	if h.recorder != nil && h.recorder.RecordError != nil {
		h.recorder.RecordError(method, path, model, errMsg, streaming)
	}
}
