package dashboard

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

// StatusResponse represents the response for GET /api/status.
type StatusResponse struct {
	Authenticated bool   `json:"authenticated"`
	ProxyRunning  bool   `json:"proxy_running"`
	ProxyAddress  string `json:"proxy_address,omitempty"`
	Uptime        int64  `json:"uptime_seconds"`
	Version       string `json:"version"`
}

// ActivityResponse represents the response for GET /api/activity.
type ActivityResponse struct {
	Events []*ActivityEventJSON `json:"events"`
	Total  int                  `json:"total"`
}

// ActivityEventJSON is the JSON representation of an activity event.
type ActivityEventJSON struct {
	ID        string `json:"id"`
	Timestamp string `json:"timestamp"`
	Type      string `json:"type"`
	Method    string `json:"method"`
	Path      string `json:"path"`
	Model     string `json:"model,omitempty"`
	Status    int    `json:"status,omitempty"`
	LatencyMs int64  `json:"latency_ms,omitempty"`
	Streaming bool   `json:"streaming"`
	Error     string `json:"error,omitempty"`
}

// StatsResponse represents the response for GET /api/stats.
type StatsResponse struct {
	TotalRequests      int64            `json:"total_requests"`
	SuccessfulRequests int64            `json:"successful_requests"`
	FailedRequests     int64            `json:"failed_requests"`
	StreamingRequests  int64            `json:"streaming_requests"`
	AverageLatencyMs   int64            `json:"average_latency_ms"`
	RequestsByModel    map[string]int64 `json:"requests_by_model"`
	RequestsByHour     [24]int64        `json:"requests_by_hour"`
}

// ConfigResponse represents the response for GET /api/config.
type ConfigResponse struct {
	Server  ServerConfigJSON  `json:"server"`
	Logging LoggingConfigJSON `json:"logging"`
	OAuth   OAuthConfigJSON   `json:"oauth"`
}

// ServerConfigJSON is the JSON representation of server config.
type ServerConfigJSON struct {
	Port int    `json:"port"`
	Host string `json:"host"`
}

// LoggingConfigJSON is the JSON representation of logging config.
type LoggingConfigJSON struct {
	Level  string `json:"level"`
	Format string `json:"format"`
}

// OAuthConfigJSON is the JSON representation of OAuth config.
type OAuthConfigJSON struct {
	AutoRefresh      bool    `json:"auto_refresh"`
	RefreshThreshold float64 `json:"refresh_threshold"`
}

// ConfigUpdateRequest represents the request body for POST /api/config.
type ConfigUpdateRequest struct {
	Logging *LoggingConfigJSON `json:"logging,omitempty"`
	OAuth   *OAuthConfigJSON   `json:"oauth,omitempty"`
}

// ErrorResponse represents an error response.
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    string `json:"code,omitempty"`
	Details string `json:"details,omitempty"`
}

// SuccessResponse represents a success response.
type SuccessResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
}

// LoginResponse represents the response for POST /api/login.
type LoginResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	AuthURL string `json:"auth_url,omitempty"`
}

// Version is the application version (set at build time).
var Version = "dev"

// handleStatus handles GET /api/status.
func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	authenticated := s.authenticator.IsAuthenticated()

	// Check if token is valid
	if authenticated {
		tok, err := s.tokenStorage.LoadToken()
		if err != nil || tok == nil || !tok.Valid() {
			authenticated = false
		}
	}

	resp := StatusResponse{
		Authenticated: authenticated,
		ProxyRunning:  true, // Dashboard assumes proxy is running if we're serving
		ProxyAddress:  s.appConfig.Address(),
		Uptime:        int64(time.Since(s.startTime).Seconds()),
		Version:       Version,
	}

	writeJSON(w, http.StatusOK, resp)
}

// handleActivity handles GET /api/activity.
func (s *Server) handleActivity(w http.ResponseWriter, r *http.Request) {
	// Parse limit query parameter
	limitStr := r.URL.Query().Get("limit")
	limit := 50 // default limit
	if limitStr != "" {
		if parsed, err := strconv.Atoi(limitStr); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	// Cap the limit at 1000
	if limit > 1000 {
		limit = 1000
	}

	events := s.store.GetEvents(limit)

	// Convert to JSON format
	jsonEvents := make([]*ActivityEventJSON, len(events))
	for i, event := range events {
		jsonEvents[i] = &ActivityEventJSON{
			ID:        event.ID,
			Timestamp: event.Timestamp.Format(time.RFC3339),
			Type:      string(event.Type),
			Method:    event.Method,
			Path:      event.Path,
			Model:     event.Model,
			Status:    event.Status,
			LatencyMs: event.Latency,
			Streaming: event.Streaming,
			Error:     event.Error,
		}
	}

	resp := ActivityResponse{
		Events: jsonEvents,
		Total:  s.store.EventCount(),
	}

	writeJSON(w, http.StatusOK, resp)
}

// handleStats handles GET /api/stats.
func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	stats := s.store.GetStats()

	resp := StatsResponse{
		TotalRequests:      stats.TotalRequests,
		SuccessfulRequests: stats.SuccessfulRequests,
		FailedRequests:     stats.FailedRequests,
		StreamingRequests:  stats.StreamingRequests,
		AverageLatencyMs:   stats.AverageLatencyMs(),
		RequestsByModel:    stats.RequestsByModel,
		RequestsByHour:     stats.RequestsByHour,
	}

	writeJSON(w, http.StatusOK, resp)
}

// handleConfigGet handles GET /api/config.
func (s *Server) handleConfigGet(w http.ResponseWriter, r *http.Request) {
	resp := ConfigResponse{
		Server: ServerConfigJSON{
			Port: s.appConfig.Server.Port,
			Host: s.appConfig.Server.Host,
		},
		Logging: LoggingConfigJSON{
			Level:  s.appConfig.Logging.Level,
			Format: s.appConfig.Logging.Format,
		},
		OAuth: OAuthConfigJSON{
			AutoRefresh:      s.appConfig.OAuth.AutoRefresh,
			RefreshThreshold: s.appConfig.OAuth.RefreshThreshold,
		},
	}

	writeJSON(w, http.StatusOK, resp)
}

// handleConfigPost handles POST /api/config.
func (s *Server) handleConfigPost(w http.ResponseWriter, r *http.Request) {
	var req ConfigUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Invalid JSON in request body", err.Error())
		return
	}

	// Update allowed fields
	if req.Logging != nil {
		if req.Logging.Level != "" {
			validLevels := map[string]bool{"debug": true, "info": true, "warn": true, "error": true}
			if !validLevels[req.Logging.Level] {
				writeError(w, http.StatusBadRequest, "invalid_level", "Invalid log level", "Must be debug, info, warn, or error")
				return
			}
			s.appConfig.Logging.Level = req.Logging.Level
		}
		if req.Logging.Format != "" {
			validFormats := map[string]bool{"text": true, "json": true}
			if !validFormats[req.Logging.Format] {
				writeError(w, http.StatusBadRequest, "invalid_format", "Invalid log format", "Must be text or json")
				return
			}
			s.appConfig.Logging.Format = req.Logging.Format
		}
	}

	if req.OAuth != nil {
		s.appConfig.OAuth.AutoRefresh = req.OAuth.AutoRefresh
		if req.OAuth.RefreshThreshold >= 0.5 && req.OAuth.RefreshThreshold <= 0.95 {
			s.appConfig.OAuth.RefreshThreshold = req.OAuth.RefreshThreshold
		}
	}

	// Save updated config
	if err := s.appConfig.Save(); err != nil {
		s.logger.Error("failed to save config", "error", err)
		writeError(w, http.StatusInternalServerError, "save_failed", "Failed to save configuration", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, SuccessResponse{
		Success: true,
		Message: "Configuration updated successfully",
	})
}

// handleLogin handles POST /api/login.
func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	// Check if already authenticated
	if s.authenticator.IsAuthenticated() {
		writeJSON(w, http.StatusOK, LoginResponse{
			Success: true,
			Message: "Already authenticated",
		})
		return
	}

	// Get auth URL for manual authentication
	authURL, _, err := s.authenticator.GetAuthURL()
	if err != nil {
		s.logger.Error("failed to get auth URL", "error", err)
		writeError(w, http.StatusInternalServerError, "auth_failed", "Failed to initiate authentication", err.Error())
		return
	}

	// Return the auth URL - the frontend will open it
	writeJSON(w, http.StatusOK, LoginResponse{
		Success: true,
		Message: "Please complete authentication in your browser",
		AuthURL: authURL,
	})
}

// handleLogout handles POST /api/logout.
func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if err := s.tokenStorage.DeleteToken(); err != nil {
		s.logger.Error("failed to delete token", "error", err)
		writeError(w, http.StatusInternalServerError, "logout_failed", "Failed to logout", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, SuccessResponse{
		Success: true,
		Message: "Logged out successfully",
	})
}

// handleRefresh handles POST /api/refresh.
func (s *Server) handleRefresh(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	_, err := s.tokenRefresh.ForceRefresh(ctx)
	if err != nil {
		s.logger.Error("failed to refresh token", "error", err)
		writeError(w, http.StatusInternalServerError, "refresh_failed", "Failed to refresh token", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, SuccessResponse{
		Success: true,
		Message: "Token refreshed successfully",
	})
}

// writeJSON writes a JSON response.
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		// Log error but can't do much about it at this point
		return
	}
}

// writeError writes an error response.
func writeError(w http.ResponseWriter, status int, code, message, details string) {
	resp := ErrorResponse{
		Error:   message,
		Code:    code,
		Details: details,
	}
	writeJSON(w, status, resp)
}
