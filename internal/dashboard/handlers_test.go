package dashboard

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"proxycon/internal/activity"
	"proxycon/internal/config"
)

// testServer creates a test server with default configuration.
func testServer(t *testing.T) *Server {
	t.Helper()
	store := NewStore()
	collector := NewCollector(store)
	cfg := config.New()

	return NewServer(store, collector, WithAppConfig(cfg))
}

func TestHandleStatus(t *testing.T) {
	s := testServer(t)

	req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	w := httptest.NewRecorder()

	s.handleStatus(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	var statusResp StatusResponse
	if err := json.NewDecoder(resp.Body).Decode(&statusResp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	// Verify response fields
	if statusResp.ProxyRunning != true {
		t.Errorf("expected ProxyRunning=true, got %v", statusResp.ProxyRunning)
	}

	if statusResp.Uptime < 0 {
		t.Errorf("expected Uptime >= 0, got %d", statusResp.Uptime)
	}

	if statusResp.Version == "" {
		t.Error("expected non-empty Version")
	}
}

func TestHandleActivity(t *testing.T) {
	store := NewStore()
	collector := NewCollector(store)
	cfg := config.New()
	s := NewServer(store, collector, WithAppConfig(cfg))

	// Add some test events
	for i := 0; i < 5; i++ {
		event := activity.NewRequestEvent("POST", "/v1/messages", "claude-3-opus", false)
		store.AddEvent(event)
	}

	tests := []struct {
		name          string
		url           string
		expectedCount int
	}{
		{
			name:          "default limit",
			url:           "/api/activity",
			expectedCount: 5,
		},
		{
			name:          "with limit",
			url:           "/api/activity?limit=3",
			expectedCount: 3,
		},
		{
			name:          "limit exceeds count",
			url:           "/api/activity?limit=100",
			expectedCount: 5,
		},
		{
			name:          "invalid limit uses default",
			url:           "/api/activity?limit=invalid",
			expectedCount: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.url, nil)
			w := httptest.NewRecorder()

			s.handleActivity(w, req)

			resp := w.Result()
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				t.Errorf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
			}

			var activityResp ActivityResponse
			if err := json.NewDecoder(resp.Body).Decode(&activityResp); err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}

			if len(activityResp.Events) != tt.expectedCount {
				t.Errorf("expected %d events, got %d", tt.expectedCount, len(activityResp.Events))
			}

			if activityResp.Total != 5 {
				t.Errorf("expected total=5, got %d", activityResp.Total)
			}
		})
	}
}

func TestHandleActivityEventFormat(t *testing.T) {
	store := NewStore()
	collector := NewCollector(store)
	cfg := config.New()
	s := NewServer(store, collector, WithAppConfig(cfg))

	// Add a test event with all fields
	event := activity.NewResponseEvent("POST", "/v1/messages", "claude-3-sonnet", 200, 150, true)
	store.AddEvent(event)

	req := httptest.NewRequest(http.MethodGet, "/api/activity?limit=1", nil)
	w := httptest.NewRecorder()

	s.handleActivity(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	var activityResp ActivityResponse
	if err := json.NewDecoder(resp.Body).Decode(&activityResp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(activityResp.Events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(activityResp.Events))
	}

	e := activityResp.Events[0]
	if e.Method != "POST" {
		t.Errorf("expected Method=POST, got %s", e.Method)
	}
	if e.Path != "/v1/messages" {
		t.Errorf("expected Path=/v1/messages, got %s", e.Path)
	}
	if e.Model != "claude-3-sonnet" {
		t.Errorf("expected Model=claude-3-sonnet, got %s", e.Model)
	}
	if e.Status != 200 {
		t.Errorf("expected Status=200, got %d", e.Status)
	}
	if e.LatencyMs != 150 {
		t.Errorf("expected LatencyMs=150, got %d", e.LatencyMs)
	}
	if !e.Streaming {
		t.Error("expected Streaming=true")
	}

	// Verify timestamp is RFC3339 format
	_, err := time.Parse(time.RFC3339, e.Timestamp)
	if err != nil {
		t.Errorf("timestamp not in RFC3339 format: %v", err)
	}
}

func TestHandleStats(t *testing.T) {
	store := NewStore()
	collector := NewCollector(store)
	cfg := config.New()
	s := NewServer(store, collector, WithAppConfig(cfg))

	// Add some test events to generate stats
	store.AddEvent(activity.NewResponseEvent("POST", "/v1/messages", "claude-3-opus", 200, 100, false))
	store.AddEvent(activity.NewResponseEvent("POST", "/v1/messages", "claude-3-opus", 200, 200, true))
	store.AddEvent(activity.NewResponseEvent("POST", "/v1/messages", "claude-3-sonnet", 500, 50, false))

	req := httptest.NewRequest(http.MethodGet, "/api/stats", nil)
	w := httptest.NewRecorder()

	s.handleStats(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	var statsResp StatsResponse
	if err := json.NewDecoder(resp.Body).Decode(&statsResp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if statsResp.TotalRequests != 3 {
		t.Errorf("expected TotalRequests=3, got %d", statsResp.TotalRequests)
	}

	if statsResp.SuccessfulRequests != 2 {
		t.Errorf("expected SuccessfulRequests=2, got %d", statsResp.SuccessfulRequests)
	}

	if statsResp.FailedRequests != 1 {
		t.Errorf("expected FailedRequests=1, got %d", statsResp.FailedRequests)
	}

	if statsResp.StreamingRequests != 1 {
		t.Errorf("expected StreamingRequests=1, got %d", statsResp.StreamingRequests)
	}

	// Average latency: (100 + 200 + 50) / 3 = 116
	expectedAvg := int64(116)
	if statsResp.AverageLatencyMs != expectedAvg {
		t.Errorf("expected AverageLatencyMs=%d, got %d", expectedAvg, statsResp.AverageLatencyMs)
	}

	// Check requests by model
	if statsResp.RequestsByModel["claude-3-opus"] != 2 {
		t.Errorf("expected RequestsByModel[claude-3-opus]=2, got %d", statsResp.RequestsByModel["claude-3-opus"])
	}
	if statsResp.RequestsByModel["claude-3-sonnet"] != 1 {
		t.Errorf("expected RequestsByModel[claude-3-sonnet]=1, got %d", statsResp.RequestsByModel["claude-3-sonnet"])
	}
}

func TestHandleConfigGet(t *testing.T) {
	s := testServer(t)

	req := httptest.NewRequest(http.MethodGet, "/api/config", nil)
	w := httptest.NewRecorder()

	s.handleConfigGet(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	var configResp ConfigResponse
	if err := json.NewDecoder(resp.Body).Decode(&configResp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	// Verify default config values
	if configResp.Server.Port != config.DefaultPort {
		t.Errorf("expected Server.Port=%d, got %d", config.DefaultPort, configResp.Server.Port)
	}

	if configResp.Logging.Level != config.DefaultLogLevel {
		t.Errorf("expected Logging.Level=%s, got %s", config.DefaultLogLevel, configResp.Logging.Level)
	}

	if configResp.Logging.Format != config.DefaultLogFormat {
		t.Errorf("expected Logging.Format=%s, got %s", config.DefaultLogFormat, configResp.Logging.Format)
	}
}

func TestHandleConfigPost(t *testing.T) {
	tests := []struct {
		name           string
		body           string
		expectedStatus int
		checkResponse  func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name:           "valid logging update",
			body:           `{"logging": {"level": "debug"}}`,
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp SuccessResponse
				if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}
				if !resp.Success {
					t.Error("expected success=true")
				}
			},
		},
		{
			name:           "invalid log level",
			body:           `{"logging": {"level": "invalid"}}`,
			expectedStatus: http.StatusBadRequest,
			checkResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp ErrorResponse
				if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}
				if resp.Code != "invalid_level" {
					t.Errorf("expected code=invalid_level, got %s", resp.Code)
				}
			},
		},
		{
			name:           "invalid log format",
			body:           `{"logging": {"format": "invalid"}}`,
			expectedStatus: http.StatusBadRequest,
			checkResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp ErrorResponse
				if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}
				if resp.Code != "invalid_format" {
					t.Errorf("expected code=invalid_format, got %s", resp.Code)
				}
			},
		},
		{
			name:           "invalid JSON",
			body:           `{invalid json}`,
			expectedStatus: http.StatusBadRequest,
			checkResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp ErrorResponse
				if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}
				if resp.Code != "invalid_json" {
					t.Errorf("expected code=invalid_json, got %s", resp.Code)
				}
			},
		},
		{
			name:           "oauth auto_refresh update",
			body:           `{"oauth": {"auto_refresh": false}}`,
			expectedStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := testServer(t)

			req := httptest.NewRequest(http.MethodPost, "/api/config", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			s.handleConfigPost(w, req)

			resp := w.Result()
			defer resp.Body.Close()

			if resp.StatusCode != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, resp.StatusCode)
			}

			if tt.checkResponse != nil {
				tt.checkResponse(t, w)
			}
		})
	}
}

func TestHandleLogout(t *testing.T) {
	s := testServer(t)

	req := httptest.NewRequest(http.MethodPost, "/api/logout", nil)
	w := httptest.NewRecorder()

	s.handleLogout(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	var successResp SuccessResponse
	if err := json.NewDecoder(resp.Body).Decode(&successResp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if !successResp.Success {
		t.Error("expected success=true")
	}
}

func TestHandleLogin(t *testing.T) {
	s := testServer(t)

	req := httptest.NewRequest(http.MethodPost, "/api/login", nil)
	w := httptest.NewRecorder()

	s.handleLogin(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	var loginResp LoginResponse
	if err := json.NewDecoder(resp.Body).Decode(&loginResp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if !loginResp.Success {
		t.Error("expected success=true")
	}

	if loginResp.AuthURL == "" {
		t.Error("expected non-empty AuthURL")
	}
}

func TestWriteJSON(t *testing.T) {
	w := httptest.NewRecorder()

	data := map[string]string{"key": "value"}
	writeJSON(w, http.StatusOK, data)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	contentType := resp.Header.Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("expected Content-Type=application/json, got %s", contentType)
	}

	var result map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if result["key"] != "value" {
		t.Errorf("expected key=value, got %s", result["key"])
	}
}

func TestWriteError(t *testing.T) {
	w := httptest.NewRecorder()

	writeError(w, http.StatusBadRequest, "test_code", "Test error", "Test details")

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
	}

	var errResp ErrorResponse
	if err := json.NewDecoder(resp.Body).Decode(&errResp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if errResp.Error != "Test error" {
		t.Errorf("expected Error='Test error', got %s", errResp.Error)
	}
	if errResp.Code != "test_code" {
		t.Errorf("expected Code='test_code', got %s", errResp.Code)
	}
	if errResp.Details != "Test details" {
		t.Errorf("expected Details='Test details', got %s", errResp.Details)
	}
}

func TestActivityLimitCap(t *testing.T) {
	store := NewStore()
	collector := NewCollector(store)
	cfg := config.New()
	s := NewServer(store, collector, WithAppConfig(cfg))

	// Add more than 1000 events (if possible with buffer)
	for i := 0; i < 100; i++ {
		store.AddEvent(activity.NewRequestEvent("GET", "/test", "", false))
	}

	// Request with limit > 1000 should be capped at 1000
	req := httptest.NewRequest(http.MethodGet, "/api/activity?limit=2000", nil)
	w := httptest.NewRecorder()

	s.handleActivity(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	var activityResp ActivityResponse
	if err := json.NewDecoder(resp.Body).Decode(&activityResp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	// Should get all 100 events (capped at 1000, but we only have 100)
	if len(activityResp.Events) != 100 {
		t.Errorf("expected 100 events, got %d", len(activityResp.Events))
	}
}

func TestServerRoutes(t *testing.T) {
	store := NewStore()
	collector := NewCollector(store)
	cfg := config.New()
	s := NewServer(store, collector, WithAppConfig(cfg))

	mux := http.NewServeMux()
	s.registerRoutes(mux)

	// Test API routes exist
	routes := []struct {
		method string
		path   string
	}{
		{"GET", "/api/status"},
		{"GET", "/api/activity"},
		{"GET", "/api/stats"},
		{"GET", "/api/config"},
		{"POST", "/api/config"},
		{"POST", "/api/login"},
		{"POST", "/api/logout"},
		{"POST", "/api/refresh"},
		{"GET", "/api/events"},
	}

	for _, route := range routes {
		t.Run(route.method+" "+route.path, func(t *testing.T) {
			req := httptest.NewRequest(route.method, route.path, nil)
			w := httptest.NewRecorder()

			mux.ServeHTTP(w, req)

			// Should not return 404
			if w.Code == http.StatusNotFound {
				t.Errorf("route %s %s not found", route.method, route.path)
			}
		})
	}
}

func TestServerAddress(t *testing.T) {
	cfg := ServerConfig{
		Host: "127.0.0.1",
		Port: 8318,
	}

	store := NewStore()
	collector := NewCollector(store)
	s := NewServer(store, collector, WithServerConfig(cfg))

	expected := "127.0.0.1:8318"
	if s.Address() != expected {
		t.Errorf("expected address %s, got %s", expected, s.Address())
	}
}

func TestServerShutdownWithoutStart(t *testing.T) {
	s := testServer(t)

	// Shutdown without starting should not panic or error
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	err := s.Shutdown(ctx)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestDefaultServerConfig(t *testing.T) {
	cfg := DefaultServerConfig()

	if cfg.Port != 8318 {
		t.Errorf("expected default port 8318, got %d", cfg.Port)
	}

	if cfg.Host != "127.0.0.1" {
		t.Errorf("expected default host 127.0.0.1, got %s", cfg.Host)
	}

	if cfg.ReadTimeout != 30*time.Second {
		t.Errorf("expected default read timeout 30s, got %v", cfg.ReadTimeout)
	}

	if cfg.WriteTimeout != 0 {
		t.Errorf("expected default write timeout 0, got %v", cfg.WriteTimeout)
	}

	if cfg.IdleTimeout != 120*time.Second {
		t.Errorf("expected default idle timeout 120s, got %v", cfg.IdleTimeout)
	}
}
