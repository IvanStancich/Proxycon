package oauth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

func TestGenerateState(t *testing.T) {
	state1, err := generateState()
	if err != nil {
		t.Fatalf("generateState() error = %v", err)
	}

	if len(state1) == 0 {
		t.Error("generateState() returned empty string")
	}

	// Verify state is unique
	state2, err := generateState()
	if err != nil {
		t.Fatalf("generateState() second call error = %v", err)
	}

	if state1 == state2 {
		t.Error("generateState() returned identical states")
	}
}

func TestAuthenticator_BuildAuthURL(t *testing.T) {
	auth := NewAuthenticator()
	state := "test-state-value"

	url := auth.buildAuthURL(state)

	// Verify URL contains required components
	if !strings.HasPrefix(url, "https://claude.ai/oauth/authorize") {
		t.Errorf("buildAuthURL() got = %v, want prefix https://claude.ai/oauth/authorize", url)
	}

	if !strings.Contains(url, "client_id=9d1c250a-e61b-44d9-88ed-5944d1962f5e") {
		t.Error("buildAuthURL() missing client_id")
	}

	if !strings.Contains(url, "redirect_uri=http%3A%2F%2Flocalhost%3A54545%2Foauth%2Fcallback") {
		t.Error("buildAuthURL() missing or incorrect redirect_uri")
	}

	if !strings.Contains(url, "state=test-state-value") {
		t.Error("buildAuthURL() missing state parameter")
	}

	if !strings.Contains(url, "response_type=code") {
		t.Error("buildAuthURL() missing response_type")
	}

	if !strings.Contains(url, "scope=") {
		t.Error("buildAuthURL() missing scope")
	}
}

func TestAuthenticator_ExchangeCode(t *testing.T) {
	// Create mock token server
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}

		contentType := r.Header.Get("Content-Type")
		if contentType != "application/x-www-form-urlencoded" {
			t.Errorf("expected Content-Type application/x-www-form-urlencoded, got %s", contentType)
		}

		if err := r.ParseForm(); err != nil {
			t.Fatalf("failed to parse form: %v", err)
		}

		if r.Form.Get("grant_type") != "authorization_code" {
			t.Errorf("expected grant_type=authorization_code, got %s", r.Form.Get("grant_type"))
		}

		if r.Form.Get("code") != "test-auth-code" {
			t.Errorf("expected code=test-auth-code, got %s", r.Form.Get("code"))
		}

		// Return mock token response
		resp := map[string]interface{}{
			"access_token":  "mock-access-token",
			"token_type":    "Bearer",
			"expires_in":    3600,
			"refresh_token": "mock-refresh-token",
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer mockServer.Close()

	// Create authenticator with mock server
	auth := &Authenticator{
		config: &oauth2.Config{
			ClientID: "test-client-id",
			Endpoint: oauth2.Endpoint{
				AuthURL:  "https://example.com/auth",
				TokenURL: mockServer.URL,
			},
			RedirectURL: "http://localhost:54545/oauth/callback",
			Scopes:      []string{"user:inference", "user:profile"},
		},
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}

	ctx := context.Background()
	tok, err := auth.ExchangeCode(ctx, "test-auth-code")
	if err != nil {
		t.Fatalf("ExchangeCode() error = %v", err)
	}

	if tok.AccessToken != "mock-access-token" {
		t.Errorf("ExchangeCode() access_token = %v, want mock-access-token", tok.AccessToken)
	}

	if tok.RefreshToken != "mock-refresh-token" {
		t.Errorf("ExchangeCode() refresh_token = %v, want mock-refresh-token", tok.RefreshToken)
	}

	if tok.TokenType != "Bearer" {
		t.Errorf("ExchangeCode() token_type = %v, want Bearer", tok.TokenType)
	}

	if tok.Expiry.IsZero() {
		t.Error("ExchangeCode() expiry not set")
	}
}

func TestAuthenticator_ExchangeCode_Error(t *testing.T) {
	// Create mock server that returns an error
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer mockServer.Close()

	auth := &Authenticator{
		config: &oauth2.Config{
			ClientID: "test-client-id",
			Endpoint: oauth2.Endpoint{
				TokenURL: mockServer.URL,
			},
			RedirectURL: "http://localhost:54545/oauth/callback",
		},
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}

	ctx := context.Background()
	_, err := auth.ExchangeCode(ctx, "invalid-code")
	if err == nil {
		t.Fatal("ExchangeCode() expected error for bad response")
	}

	if !strings.Contains(err.Error(), "status 400") {
		t.Errorf("ExchangeCode() error = %v, want error containing 'status 400'", err)
	}
}

func TestCallbackServer_HandleCallback_Success(t *testing.T) {
	expectedState := "test-state-12345"
	server := NewCallbackServer(expectedState)

	// Create test request with valid callback parameters
	req := httptest.NewRequest(http.MethodGet, "/oauth/callback?code=auth-code-123&state="+expectedState, nil)
	w := httptest.NewRecorder()

	// Call the handler directly
	server.handleCallback(w, req)

	// Verify success response
	if w.Code != http.StatusOK {
		t.Errorf("handleCallback() status = %d, want %d", w.Code, http.StatusOK)
	}

	// Verify result was sent
	select {
	case result := <-server.resultChan:
		if result.Error != nil {
			t.Errorf("handleCallback() error = %v, want nil", result.Error)
		}
		if result.Code != "auth-code-123" {
			t.Errorf("handleCallback() code = %q, want %q", result.Code, "auth-code-123")
		}
		if result.State != expectedState {
			t.Errorf("handleCallback() state = %q, want %q", result.State, expectedState)
		}
	default:
		t.Error("handleCallback() did not send result")
	}
}

func TestCallbackServer_HandleCallback_InvalidState(t *testing.T) {
	expectedState := "expected-state"
	server := NewCallbackServer(expectedState)

	// Create test request with wrong state (CSRF protection test)
	req := httptest.NewRequest(http.MethodGet, "/oauth/callback?code=auth-code&state=wrong-state", nil)
	w := httptest.NewRecorder()

	server.handleCallback(w, req)

	// Verify error response
	if w.Code != http.StatusBadRequest {
		t.Errorf("handleCallback() status = %d, want %d", w.Code, http.StatusBadRequest)
	}

	// Verify error result was sent
	select {
	case result := <-server.resultChan:
		if result.Error == nil {
			t.Error("handleCallback() expected error for invalid state")
		}
		if result.Error != ErrInvalidState {
			t.Errorf("handleCallback() error = %v, want %v", result.Error, ErrInvalidState)
		}
	default:
		t.Error("handleCallback() did not send result")
	}
}

func TestCallbackServer_HandleCallback_MissingCode(t *testing.T) {
	server := NewCallbackServer("test-state")

	// Create test request without code parameter
	req := httptest.NewRequest(http.MethodGet, "/oauth/callback?state=test-state", nil)
	w := httptest.NewRecorder()

	server.handleCallback(w, req)

	// Verify error response
	if w.Code != http.StatusBadRequest {
		t.Errorf("handleCallback() status = %d, want %d", w.Code, http.StatusBadRequest)
	}

	// Verify error result was sent
	select {
	case result := <-server.resultChan:
		if result.Error == nil {
			t.Error("handleCallback() expected error for missing code")
		}
		if result.Error != ErrMissingCode {
			t.Errorf("handleCallback() error = %v, want %v", result.Error, ErrMissingCode)
		}
	default:
		t.Error("handleCallback() did not send result")
	}
}

func TestCallbackServer_HandleCallback_OAuthError(t *testing.T) {
	server := NewCallbackServer("test-state")

	// Create test request with OAuth error response
	req := httptest.NewRequest(http.MethodGet, "/oauth/callback?error=access_denied&error_description=User+denied+access", nil)
	w := httptest.NewRecorder()

	server.handleCallback(w, req)

	// Verify error response
	if w.Code != http.StatusBadRequest {
		t.Errorf("handleCallback() status = %d, want %d", w.Code, http.StatusBadRequest)
	}

	// Verify error result was sent
	select {
	case result := <-server.resultChan:
		if result.Error == nil {
			t.Error("handleCallback() expected error for OAuth error response")
		}
		if !strings.Contains(result.Error.Error(), "User denied access") {
			t.Errorf("handleCallback() error = %v, should contain 'User denied access'", result.Error)
		}
	default:
		t.Error("handleCallback() did not send result")
	}
}

func TestCallbackServer_HandleCallback_MethodNotAllowed(t *testing.T) {
	server := NewCallbackServer("test-state")

	// Create test request with POST method (only GET is allowed)
	req := httptest.NewRequest(http.MethodPost, "/oauth/callback", nil)
	w := httptest.NewRecorder()

	server.handleCallback(w, req)

	// Verify method not allowed response
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("handleCallback() status = %d, want %d", w.Code, http.StatusMethodNotAllowed)
	}
}

func TestCallbackServer_Address(t *testing.T) {
	server := NewCallbackServer("test-state")
	expected := "http://127.0.0.1:54545/oauth/callback"

	if got := server.Address(); got != expected {
		t.Errorf("Address() = %q, want %q", got, expected)
	}
}

func TestAuthenticator_GetAuthURL(t *testing.T) {
	auth := NewAuthenticator()

	url, state, err := auth.GetAuthURL()
	if err != nil {
		t.Fatalf("GetAuthURL() error = %v", err)
	}

	// Verify URL contains required components
	if !strings.HasPrefix(url, "https://claude.ai/oauth/authorize") {
		t.Errorf("GetAuthURL() url = %v, want prefix https://claude.ai/oauth/authorize", url)
	}

	// Verify state is not empty
	if state == "" {
		t.Error("GetAuthURL() returned empty state")
	}

	// Verify state is in the URL
	if !strings.Contains(url, "state="+state) {
		t.Errorf("GetAuthURL() url should contain state parameter")
	}
}

func TestAuthenticator_ExchangeCode_EmptyAccessToken(t *testing.T) {
	// Create mock server that returns empty access token
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]interface{}{
			"access_token":  "",
			"token_type":    "Bearer",
			"refresh_token": "refresh-token",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer mockServer.Close()

	auth := &Authenticator{
		config: &oauth2.Config{
			ClientID: "test-client-id",
			Endpoint: oauth2.Endpoint{
				TokenURL: mockServer.URL,
			},
			RedirectURL: "http://localhost:54545/oauth/callback",
		},
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}

	ctx := context.Background()
	_, err := auth.ExchangeCode(ctx, "valid-code")
	if err == nil {
		t.Fatal("ExchangeCode() expected error for empty access token")
	}

	if !strings.Contains(err.Error(), "no access token") {
		t.Errorf("ExchangeCode() error = %v, want error containing 'no access token'", err)
	}
}
