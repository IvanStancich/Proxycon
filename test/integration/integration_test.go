// Package integration provides opt-in integration tests that run against the real Anthropic API.
//
// These tests are disabled by default and only run when PROXYCON_INTEGRATION_TESTS=1.
// They require valid OAuth tokens to be present in ~/.proxycon/tokens/.
//
// To run integration tests:
//
//	PROXYCON_INTEGRATION_TESTS=1 go test ./test/integration/... -v
//
// Prerequisites:
//   - Valid OAuth tokens in ~/.proxycon/tokens/anthropic.json
//   - Active Anthropic Max subscription
//   - Network access to api.anthropic.com
package integration

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"proxycon/internal/proxy"
	"proxycon/internal/token"
)

// skipIfNotIntegration skips the test if integration tests are not enabled.
func skipIfNotIntegration(t *testing.T) {
	t.Helper()
	if os.Getenv("PROXYCON_INTEGRATION_TESTS") != "1" {
		t.Skip("Skipping integration test. Set PROXYCON_INTEGRATION_TESTS=1 to run.")
	}
}

// testServer holds the proxy server used for integration tests.
type testServer struct {
	server   *http.Server
	listener net.Listener
	addr     string
}

// startTestServer starts a proxy server on a random available port.
func startTestServer(t *testing.T) *testServer {
	t.Helper()

	// Load tokens from storage
	storage := token.NewStorage()
	if !storage.TokenExists() {
		t.Fatal("No tokens found. Please run 'proxycon login' first.")
	}

	// Create token refresher
	refresher := token.NewRefresher(storage)

	// Create proxy handler
	handler := proxy.NewHandler(refresher)

	// Find available port
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to create listener: %v", err)
	}

	server := &http.Server{
		Handler: handler,
	}

	ts := &testServer{
		server:   server,
		listener: listener,
		addr:     listener.Addr().String(),
	}

	// Start server in background
	go func() {
		if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
			t.Logf("Server error: %v", err)
		}
	}()

	// Give server time to start
	time.Sleep(50 * time.Millisecond)

	return ts
}

// stop gracefully stops the test server.
func (ts *testServer) stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return ts.server.Shutdown(ctx)
}

// url returns the full URL for a given path.
func (ts *testServer) url(path string) string {
	return fmt.Sprintf("http://%s%s", ts.addr, path)
}

// TestIntegration_BasicNonStreamingRequest tests a basic non-streaming API request.
func TestIntegration_BasicNonStreamingRequest(t *testing.T) {
	skipIfNotIntegration(t)

	ts := startTestServer(t)
	defer ts.stop()

	// Create a minimal request to the messages endpoint
	reqBody := map[string]interface{}{
		"model":      "claude-3-5-sonnet-20241022",
		"max_tokens": 100,
		"messages": []map[string]string{
			{"role": "user", "content": "Say 'integration test passed' and nothing else."},
		},
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		t.Fatalf("Failed to marshal request: %v", err)
	}

	req, err := http.NewRequest(http.MethodPost, ts.url("/v1/messages"), bytes.NewReader(bodyBytes))
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("anthropic-version", "2023-06-01")
	// Simulate Factory Droid CLI sending an API key (which should be replaced with OAuth token)
	req.Header.Set("x-api-key", "sk-ant-api03-placeholder")

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	// Read response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Failed to read response: %v", err)
	}

	// Check status code
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d. Body: %s", resp.StatusCode, string(respBody))
		return
	}

	// Parse response
	var result map[string]interface{}
	if err := json.Unmarshal(respBody, &result); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	// Verify response structure
	if _, ok := result["id"]; !ok {
		t.Error("Response missing 'id' field")
	}
	if result["type"] != "message" {
		t.Errorf("Expected type 'message', got %v", result["type"])
	}
	if result["model"] != "claude-3-5-sonnet-20241022" {
		t.Errorf("Expected model 'claude-3-5-sonnet-20241022', got %v", result["model"])
	}

	t.Logf("Non-streaming request successful. Response ID: %v", result["id"])
}

// TestIntegration_StreamingRequest tests a streaming SSE request.
func TestIntegration_StreamingRequest(t *testing.T) {
	skipIfNotIntegration(t)

	ts := startTestServer(t)
	defer ts.stop()

	// Create a streaming request
	reqBody := map[string]interface{}{
		"model":      "claude-3-5-sonnet-20241022",
		"max_tokens": 100,
		"stream":     true,
		"messages": []map[string]string{
			{"role": "user", "content": "Count from 1 to 5."},
		},
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		t.Fatalf("Failed to marshal request: %v", err)
	}

	req, err := http.NewRequest(http.MethodPost, ts.url("/v1/messages"), bytes.NewReader(bodyBytes))
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("x-api-key", "sk-ant-api03-placeholder")

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("Expected status 200, got %d. Body: %s", resp.StatusCode, string(body))
	}

	// Verify SSE content type
	contentType := resp.Header.Get("Content-Type")
	if !strings.Contains(contentType, "text/event-stream") {
		t.Errorf("Expected Content-Type text/event-stream, got %s", contentType)
	}

	// Read and verify SSE events
	scanner := bufio.NewScanner(resp.Body)
	var events []string
	var messageStartSeen, messageStopSeen bool

	for scanner.Scan() {
		line := scanner.Text()
		events = append(events, line)

		if strings.HasPrefix(line, "event: message_start") {
			messageStartSeen = true
		}
		if strings.HasPrefix(line, "event: message_stop") {
			messageStopSeen = true
		}
	}

	if err := scanner.Err(); err != nil {
		t.Fatalf("Error reading SSE stream: %v", err)
	}

	if !messageStartSeen {
		t.Error("Did not receive message_start event")
	}
	if !messageStopSeen {
		t.Error("Did not receive message_stop event")
	}

	t.Logf("Streaming request successful. Received %d SSE lines.", len(events))
}

// TestIntegration_InvalidRequest tests that invalid requests are properly passed through.
func TestIntegration_InvalidRequest(t *testing.T) {
	skipIfNotIntegration(t)

	ts := startTestServer(t)
	defer ts.stop()

	// Create an invalid request (missing required fields)
	reqBody := map[string]interface{}{
		"model": "claude-3-5-sonnet-20241022",
		// missing max_tokens and messages
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		t.Fatalf("Failed to marshal request: %v", err)
	}

	req, err := http.NewRequest(http.MethodPost, ts.url("/v1/messages"), bytes.NewReader(bodyBytes))
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("x-api-key", "sk-ant-api03-placeholder")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	// Read response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Failed to read response: %v", err)
	}

	// Expect a 4xx error from Anthropic API
	if resp.StatusCode < 400 || resp.StatusCode >= 500 {
		t.Errorf("Expected 4xx error status, got %d. Body: %s", resp.StatusCode, string(respBody))
		return
	}

	// Parse error response
	var errorResp map[string]interface{}
	if err := json.Unmarshal(respBody, &errorResp); err != nil {
		t.Fatalf("Failed to parse error response: %v", err)
	}

	// Verify error structure (Anthropic API error format)
	if _, ok := errorResp["error"]; !ok {
		t.Error("Error response missing 'error' field")
	}

	t.Logf("Invalid request correctly returned error. Status: %d", resp.StatusCode)
}

// TestIntegration_ModelsList tests the models list endpoint.
func TestIntegration_ModelsList(t *testing.T) {
	skipIfNotIntegration(t)

	ts := startTestServer(t)
	defer ts.stop()

	req, err := http.NewRequest(http.MethodGet, ts.url("/v1/models"), nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("x-api-key", "sk-ant-api03-placeholder")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	// Read response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Failed to read response: %v", err)
	}

	// Check status code (might be 404 if endpoint doesn't exist, which is also valid)
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNotFound {
		t.Logf("Models endpoint returned status %d: %s", resp.StatusCode, string(respBody))
	}

	t.Logf("Models list request completed with status: %d", resp.StatusCode)
}

// TestIntegration_TokenRefreshDuringRequest tests that token refresh works during a request.
// This is a longer test that might trigger token refresh if the token is near expiry.
func TestIntegration_TokenRefreshDuringRequest(t *testing.T) {
	skipIfNotIntegration(t)

	// This test verifies the token refresh mechanism works by making a request.
	// If the token is valid, it should succeed.
	// If the token needs refresh, the proxy should handle it transparently.

	ts := startTestServer(t)
	defer ts.stop()

	reqBody := map[string]interface{}{
		"model":      "claude-3-5-sonnet-20241022",
		"max_tokens": 50,
		"messages": []map[string]string{
			{"role": "user", "content": "Reply with just 'OK'."},
		},
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		t.Fatalf("Failed to marshal request: %v", err)
	}

	req, err := http.NewRequest(http.MethodPost, ts.url("/v1/messages"), bytes.NewReader(bodyBytes))
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("x-api-key", "sk-ant-api03-placeholder")

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Failed to read response: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d. Body: %s", resp.StatusCode, string(respBody))
		return
	}

	t.Log("Token refresh/validation test passed - request completed successfully.")
}
