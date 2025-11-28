package token

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

// testSetup creates a temporary directory for token storage during tests.
// It returns a cleanup function that should be deferred.
func testSetup(t *testing.T) (string, func()) {
	t.Helper()

	// Create a temporary directory
	tmpDir, err := os.MkdirTemp("", "proxycon-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}

	// Store original HOME and set to temp dir
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)

	cleanup := func() {
		os.Setenv("HOME", originalHome)
		os.RemoveAll(tmpDir)
	}

	return tmpDir, cleanup
}

// TestStorage_SaveAndLoad tests the save and load roundtrip.
func TestStorage_SaveAndLoad(t *testing.T) {
	_, cleanup := testSetup(t)
	defer cleanup()

	storage := NewStorage()

	// Create a test token
	originalToken := &oauth2.Token{
		AccessToken:  "test-access-token",
		TokenType:    "Bearer",
		RefreshToken: "test-refresh-token",
		Expiry:       time.Now().Add(8 * time.Hour).Truncate(time.Second),
	}

	// Save the token
	err := storage.SaveToken(originalToken)
	if err != nil {
		t.Fatalf("SaveToken failed: %v", err)
	}

	// Load the token
	loadedToken, err := storage.LoadToken()
	if err != nil {
		t.Fatalf("LoadToken failed: %v", err)
	}

	// Verify the loaded token matches the original
	if loadedToken.AccessToken != originalToken.AccessToken {
		t.Errorf("AccessToken mismatch: got %q, want %q", loadedToken.AccessToken, originalToken.AccessToken)
	}
	if loadedToken.TokenType != originalToken.TokenType {
		t.Errorf("TokenType mismatch: got %q, want %q", loadedToken.TokenType, originalToken.TokenType)
	}
	if loadedToken.RefreshToken != originalToken.RefreshToken {
		t.Errorf("RefreshToken mismatch: got %q, want %q", loadedToken.RefreshToken, originalToken.RefreshToken)
	}
	// Compare expiry times (truncate to second precision for JSON roundtrip)
	if !loadedToken.Expiry.Equal(originalToken.Expiry) {
		t.Errorf("Expiry mismatch: got %v, want %v", loadedToken.Expiry, originalToken.Expiry)
	}
}

// TestStorage_FilePermissions verifies that token files are created with 0600 permissions.
func TestStorage_FilePermissions(t *testing.T) {
	tmpDir, cleanup := testSetup(t)
	defer cleanup()

	storage := NewStorage()

	token := &oauth2.Token{
		AccessToken:  "test-access-token",
		TokenType:    "Bearer",
		RefreshToken: "test-refresh-token",
		Expiry:       time.Now().Add(8 * time.Hour),
	}

	err := storage.SaveToken(token)
	if err != nil {
		t.Fatalf("SaveToken failed: %v", err)
	}

	// Check file permissions
	tokenPath := filepath.Join(tmpDir, ".proxycon", "tokens", "anthropic.json")
	info, err := os.Stat(tokenPath)
	if err != nil {
		t.Fatalf("failed to stat token file: %v", err)
	}

	perm := info.Mode().Perm()
	if perm != 0600 {
		t.Errorf("incorrect file permissions: got %o, want 0600", perm)
	}
}

// TestStorage_LoadTokenNotFound tests loading a token when the file doesn't exist.
func TestStorage_LoadTokenNotFound(t *testing.T) {
	_, cleanup := testSetup(t)
	defer cleanup()

	storage := NewStorage()

	_, err := storage.LoadToken()
	if err == nil {
		t.Fatal("expected error when loading non-existent token")
	}
	if err != ErrTokenNotFound {
		t.Errorf("expected ErrTokenNotFound, got: %v", err)
	}
}

// TestStorage_TokenExists tests the TokenExists function.
func TestStorage_TokenExists(t *testing.T) {
	_, cleanup := testSetup(t)
	defer cleanup()

	storage := NewStorage()

	// Token should not exist initially
	if storage.TokenExists() {
		t.Error("TokenExists returned true for non-existent token")
	}

	// Save a token
	token := &oauth2.Token{
		AccessToken: "test-access-token",
		TokenType:   "Bearer",
	}
	if err := storage.SaveToken(token); err != nil {
		t.Fatalf("SaveToken failed: %v", err)
	}

	// Token should now exist
	if !storage.TokenExists() {
		t.Error("TokenExists returned false after saving token")
	}
}

// TestStorage_DeleteToken tests the DeleteToken function.
func TestStorage_DeleteToken(t *testing.T) {
	_, cleanup := testSetup(t)
	defer cleanup()

	storage := NewStorage()

	// Save a token first
	token := &oauth2.Token{
		AccessToken: "test-access-token",
		TokenType:   "Bearer",
	}
	if err := storage.SaveToken(token); err != nil {
		t.Fatalf("SaveToken failed: %v", err)
	}

	// Verify token exists
	if !storage.TokenExists() {
		t.Fatal("token should exist after save")
	}

	// Delete the token
	if err := storage.DeleteToken(); err != nil {
		t.Fatalf("DeleteToken failed: %v", err)
	}

	// Token should no longer exist
	if storage.TokenExists() {
		t.Error("token still exists after delete")
	}
}

// TestStorage_DeleteNonExistentToken tests deleting a token that doesn't exist.
func TestStorage_DeleteNonExistentToken(t *testing.T) {
	_, cleanup := testSetup(t)
	defer cleanup()

	storage := NewStorage()

	// Deleting non-existent token should not error
	if err := storage.DeleteToken(); err != nil {
		t.Errorf("DeleteToken failed for non-existent token: %v", err)
	}
}

// TestStorage_SaveInvalidToken tests saving invalid tokens.
func TestStorage_SaveInvalidToken(t *testing.T) {
	_, cleanup := testSetup(t)
	defer cleanup()

	storage := NewStorage()

	// Nil token
	err := storage.SaveToken(nil)
	if err == nil {
		t.Error("expected error when saving nil token")
	}

	// Empty access token
	err = storage.SaveToken(&oauth2.Token{AccessToken: ""})
	if err == nil {
		t.Error("expected error when saving token with empty access token")
	}
}

// TestStorage_LoadInvalidJSON tests loading a file with invalid JSON.
func TestStorage_LoadInvalidJSON(t *testing.T) {
	tmpDir, cleanup := testSetup(t)
	defer cleanup()

	// Create the tokens directory
	tokensDir := filepath.Join(tmpDir, ".proxycon", "tokens")
	if err := os.MkdirAll(tokensDir, 0700); err != nil {
		t.Fatalf("failed to create tokens dir: %v", err)
	}

	// Write invalid JSON
	tokenPath := filepath.Join(tokensDir, "anthropic.json")
	if err := os.WriteFile(tokenPath, []byte("invalid json"), 0600); err != nil {
		t.Fatalf("failed to write invalid token file: %v", err)
	}

	storage := NewStorage()
	_, err := storage.LoadToken()
	if err == nil {
		t.Fatal("expected error when loading invalid JSON")
	}
}

// TestRefresher_NeedsRefresh tests the proactive refresh threshold calculation.
func TestRefresher_NeedsRefresh(t *testing.T) {
	_, cleanup := testSetup(t)
	defer cleanup()

	storage := NewStorage()
	// Use 80% threshold and 1 hour TTL for easier testing
	refresher := NewRefresher(storage,
		WithRefreshThreshold(0.8),
		WithTokenTTL(1*time.Hour),
	)

	tests := []struct {
		name        string
		token       *oauth2.Token
		wantRefresh bool
	}{
		{
			name:        "nil token needs refresh",
			token:       nil,
			wantRefresh: true,
		},
		{
			name: "expired token needs refresh",
			token: &oauth2.Token{
				AccessToken: "test",
				Expiry:      time.Now().Add(-1 * time.Hour),
			},
			wantRefresh: true,
		},
		{
			name: "fresh token does not need refresh",
			token: &oauth2.Token{
				AccessToken: "test",
				Expiry:      time.Now().Add(50 * time.Minute), // 50 min remaining > 20% of 1hr
			},
			wantRefresh: false,
		},
		{
			name: "token near expiry needs refresh",
			token: &oauth2.Token{
				AccessToken: "test",
				Expiry:      time.Now().Add(10 * time.Minute), // 10 min remaining < 20% of 1hr (12 min)
			},
			wantRefresh: true,
		},
		{
			name: "token without expiry does not need refresh",
			token: &oauth2.Token{
				AccessToken: "test",
				// Expiry is zero
			},
			wantRefresh: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := refresher.NeedsRefresh(tt.token)
			if got != tt.wantRefresh {
				t.Errorf("NeedsRefresh() = %v, want %v", got, tt.wantRefresh)
			}
		})
	}
}

// TestRefresher_NeedsRefreshWithTTL tests refresh calculation with explicit TTL.
func TestRefresher_NeedsRefreshWithTTL(t *testing.T) {
	_, cleanup := testSetup(t)
	defer cleanup()

	storage := NewStorage()
	refresher := NewRefresher(storage, WithRefreshThreshold(0.8))

	token := &oauth2.Token{
		AccessToken: "test",
	}

	ttl := 1 * time.Hour

	// Token issued just now - should not need refresh
	if refresher.NeedsRefreshWithTTL(token, time.Now(), ttl) {
		t.Error("fresh token should not need refresh")
	}

	// Token issued 50 minutes ago (>80% of 1 hour) - should need refresh
	if !refresher.NeedsRefreshWithTTL(token, time.Now().Add(-50*time.Minute), ttl) {
		t.Error("old token should need refresh")
	}

	// Token issued 30 minutes ago (<80% of 1 hour) - should not need refresh
	if refresher.NeedsRefreshWithTTL(token, time.Now().Add(-30*time.Minute), ttl) {
		t.Error("token at 50% TTL should not need refresh yet")
	}
}

// TestRefresher_RefreshToken tests the token refresh HTTP request.
func TestRefresher_RefreshToken(t *testing.T) {
	_, cleanup := testSetup(t)
	defer cleanup()

	// Create a mock server that returns a token response
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" {
			t.Errorf("unexpected Content-Type: %s", r.Header.Get("Content-Type"))
		}

		// Return a token response
		resp := map[string]interface{}{
			"access_token":  "new-access-token",
			"token_type":    "Bearer",
			"expires_in":    3600,
			"refresh_token": "new-refresh-token",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	// Create a custom HTTP client that redirects to our test server
	client := &http.Client{
		Transport: &testTransport{server.URL},
	}

	storage := NewStorage()
	refresher := NewRefresher(storage, WithHTTPClient(client))

	token, err := refresher.RefreshToken(context.Background(), "test-refresh-token")
	if err != nil {
		t.Fatalf("RefreshToken failed: %v", err)
	}

	if token.AccessToken != "new-access-token" {
		t.Errorf("unexpected access token: %s", token.AccessToken)
	}
	if token.TokenType != "Bearer" {
		t.Errorf("unexpected token type: %s", token.TokenType)
	}
	if token.RefreshToken != "new-refresh-token" {
		t.Errorf("unexpected refresh token: %s", token.RefreshToken)
	}
	if token.Expiry.IsZero() {
		t.Error("expiry should be set")
	}
}

// TestRefresher_RefreshTokenError tests error handling in token refresh.
func TestRefresher_RefreshTokenError(t *testing.T) {
	_, cleanup := testSetup(t)
	defer cleanup()

	tests := []struct {
		name         string
		refreshToken string
		serverStatus int
		serverBody   string
		wantErr      bool
	}{
		{
			name:         "empty refresh token",
			refreshToken: "",
			wantErr:      true,
		},
		{
			name:         "server error",
			refreshToken: "test-token",
			serverStatus: http.StatusInternalServerError,
			wantErr:      true,
		},
		{
			name:         "invalid response",
			refreshToken: "test-token",
			serverStatus: http.StatusOK,
			serverBody:   "invalid json",
			wantErr:      true,
		},
		{
			name:         "empty access token in response",
			refreshToken: "test-token",
			serverStatus: http.StatusOK,
			serverBody:   `{"access_token":"","token_type":"Bearer"}`,
			wantErr:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tt.serverStatus != 0 {
					w.WriteHeader(tt.serverStatus)
				}
				if tt.serverBody != "" {
					w.Write([]byte(tt.serverBody))
				}
			}))
			defer server.Close()

			client := &http.Client{
				Transport: &testTransport{server.URL},
			}

			storage := NewStorage()
			refresher := NewRefresher(storage, WithHTTPClient(client))

			_, err := refresher.RefreshToken(context.Background(), tt.refreshToken)
			if (err != nil) != tt.wantErr {
				t.Errorf("RefreshToken() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// TestRefresher_GetValidToken tests the GetValidToken function.
func TestRefresher_GetValidToken(t *testing.T) {
	_, cleanup := testSetup(t)
	defer cleanup()

	storage := NewStorage()

	// Save a fresh token
	freshToken := &oauth2.Token{
		AccessToken:  "fresh-access-token",
		TokenType:    "Bearer",
		RefreshToken: "refresh-token",
		Expiry:       time.Now().Add(8 * time.Hour),
	}
	if err := storage.SaveToken(freshToken); err != nil {
		t.Fatalf("failed to save token: %v", err)
	}

	refresher := NewRefresher(storage)

	// Get valid token - should return the stored token without refresh
	token, err := refresher.GetValidToken(context.Background())
	if err != nil {
		t.Fatalf("GetValidToken failed: %v", err)
	}

	if token.AccessToken != freshToken.AccessToken {
		t.Errorf("expected fresh token, got: %s", token.AccessToken)
	}
}

// TestRefresher_GetValidTokenNoToken tests GetValidToken when no token exists.
func TestRefresher_GetValidTokenNoToken(t *testing.T) {
	_, cleanup := testSetup(t)
	defer cleanup()

	storage := NewStorage()
	refresher := NewRefresher(storage)

	_, err := refresher.GetValidToken(context.Background())
	if err == nil {
		t.Fatal("expected error when no token exists")
	}
}

// TestRefresher_ForceRefresh tests forced token refresh.
func TestRefresher_ForceRefresh(t *testing.T) {
	_, cleanup := testSetup(t)
	defer cleanup()

	// Create mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]interface{}{
			"access_token":  "forced-refresh-token",
			"token_type":    "Bearer",
			"expires_in":    3600,
			"refresh_token": "new-refresh-token",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := &http.Client{
		Transport: &testTransport{server.URL},
	}

	storage := NewStorage()

	// Save a token that doesn't need refresh
	existingToken := &oauth2.Token{
		AccessToken:  "existing-access-token",
		TokenType:    "Bearer",
		RefreshToken: "existing-refresh-token",
		Expiry:       time.Now().Add(8 * time.Hour),
	}
	if err := storage.SaveToken(existingToken); err != nil {
		t.Fatalf("failed to save token: %v", err)
	}

	refresher := NewRefresher(storage, WithHTTPClient(client))

	// Force refresh should get new token even though old one is valid
	token, err := refresher.ForceRefresh(context.Background())
	if err != nil {
		t.Fatalf("ForceRefresh failed: %v", err)
	}

	if token.AccessToken != "forced-refresh-token" {
		t.Errorf("expected forced refresh token, got: %s", token.AccessToken)
	}

	// Verify new token was saved
	savedToken, err := storage.LoadToken()
	if err != nil {
		t.Fatalf("failed to load saved token: %v", err)
	}
	if savedToken.AccessToken != "forced-refresh-token" {
		t.Errorf("saved token should be updated: %s", savedToken.AccessToken)
	}
}

// testTransport redirects all requests to a test server URL.
type testTransport struct {
	URL string
}

func (t *testTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	// Redirect request to test server
	newReq := req.Clone(req.Context())
	newReq.URL.Scheme = "http"
	newReq.URL.Host = t.URL[7:] // Remove "http://"
	return http.DefaultTransport.RoundTrip(newReq)
}
