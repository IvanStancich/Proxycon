package token

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"golang.org/x/oauth2"
	"proxycon/internal/config"
)

// Refresh errors
var (
	// ErrRefreshFailed indicates the token refresh request failed.
	ErrRefreshFailed = errors.New("token refresh failed")

	// ErrNoRefreshToken indicates no refresh token is available.
	ErrNoRefreshToken = errors.New("no refresh token available")
)

// Refresher handles token refresh operations with proactive refresh support.
type Refresher struct {
	storage          *Storage
	httpClient       *http.Client
	refreshThreshold float64
	tokenTTL         time.Duration
	mu               sync.Mutex
}

// RefresherOption is a functional option for configuring a Refresher.
type RefresherOption func(*Refresher)

// WithHTTPClient sets a custom HTTP client for token refresh requests.
func WithHTTPClient(client *http.Client) RefresherOption {
	return func(r *Refresher) {
		r.httpClient = client
	}
}

// WithRefreshThreshold sets the refresh threshold (0.0 to 1.0).
// Default is 0.8 (80% of TTL elapsed).
func WithRefreshThreshold(threshold float64) RefresherOption {
	return func(r *Refresher) {
		if threshold >= 0.5 && threshold <= 0.95 {
			r.refreshThreshold = threshold
		}
	}
}

// WithTokenTTL sets the expected token TTL duration.
// Default is 8 hours (28800 seconds).
func WithTokenTTL(ttl time.Duration) RefresherOption {
	return func(r *Refresher) {
		r.tokenTTL = ttl
	}
}

// NewRefresher creates a new Refresher with the given options.
func NewRefresher(storage *Storage, opts ...RefresherOption) *Refresher {
	r := &Refresher{
		storage:          storage,
		httpClient:       http.DefaultClient,
		refreshThreshold: config.TokenRefreshThreshold,
		tokenTTL:         time.Duration(config.TokenAccessTTL) * time.Second,
	}

	for _, opt := range opts {
		opt(r)
	}

	return r
}

// NeedsRefresh determines if a token should be refreshed.
// Returns true if:
// - The token is nil
// - The token is already expired
// - More than 80% of the TTL has elapsed (proactive refresh)
//
// For tokens without expiry set, returns false as we cannot determine
// refresh necessity. Let the API call determine validity in such cases.
func (r *Refresher) NeedsRefresh(token *oauth2.Token) bool {
	if token == nil {
		return true
	}

	// If no expiry is set, we cannot determine if refresh is needed
	if token.Expiry.IsZero() {
		return false
	}

	now := time.Now()

	// Token is already expired
	if now.After(token.Expiry) {
		return true
	}

	// Calculate when proactive refresh should occur
	// refreshThreshold of 0.8 means refresh when 80% of TTL has elapsed
	// which is equivalent to when only 20% of time remains
	remainingTime := token.Expiry.Sub(now)
	refreshPoint := time.Duration(float64(r.tokenTTL) * (1 - r.refreshThreshold))

	return remainingTime <= refreshPoint
}

// NeedsRefreshWithTTL determines if a token should be refreshed using explicit TTL.
// This is useful when the exact token issuance time is known.
func (r *Refresher) NeedsRefreshWithTTL(token *oauth2.Token, issuedAt time.Time, ttl time.Duration) bool {
	if token == nil {
		return true
	}

	now := time.Now()
	elapsed := now.Sub(issuedAt)
	threshold := time.Duration(float64(ttl) * r.refreshThreshold)

	return elapsed >= threshold
}

// RefreshToken exchanges a refresh token for a new access token.
// This makes a request to the OAuth token endpoint with the refresh_token grant type.
func (r *Refresher) RefreshToken(ctx context.Context, refreshToken string) (*oauth2.Token, error) {
	if refreshToken == "" {
		return nil, ErrNoRefreshToken
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// Prepare the token refresh request body
	data := url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {refreshToken},
		"client_id":     {config.OAuthClientID},
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		config.OAuthTokenURL,
		strings.NewReader(data.Encode()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create refresh request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrRefreshFailed, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: server returned status %d", ErrRefreshFailed, resp.StatusCode)
	}

	// Parse the token response
	var tokenResp struct {
		AccessToken  string `json:"access_token"`
		TokenType    string `json:"token_type"`
		ExpiresIn    int64  `json:"expires_in"`
		RefreshToken string `json:"refresh_token"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return nil, fmt.Errorf("%w: failed to parse response: %v", ErrRefreshFailed, err)
	}

	if tokenResp.AccessToken == "" {
		return nil, fmt.Errorf("%w: no access token in response", ErrRefreshFailed)
	}

	// Build the new token
	token := &oauth2.Token{
		AccessToken:  tokenResp.AccessToken,
		TokenType:    tokenResp.TokenType,
		RefreshToken: tokenResp.RefreshToken,
	}

	// Set expiry if provided
	if tokenResp.ExpiresIn > 0 {
		token.Expiry = time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second)
	}

	// Preserve the original refresh token if a new one wasn't provided
	if token.RefreshToken == "" {
		token.RefreshToken = refreshToken
	}

	return token, nil
}

// GetValidToken retrieves a valid token, refreshing if necessary.
// This is the main entry point for obtaining an access token.
//
// The function:
// 1. Loads the token from storage
// 2. Checks if refresh is needed (proactive or expired)
// 3. Refreshes the token if needed
// 4. Saves the new token to storage
// 5. Returns the valid token
func (r *Refresher) GetValidToken(ctx context.Context) (*oauth2.Token, error) {
	token, err := r.storage.LoadToken()
	if err != nil {
		return nil, fmt.Errorf("failed to load token: %w", err)
	}

	// Check if token needs refresh
	if !r.NeedsRefresh(token) {
		return token, nil
	}

	// Token needs refresh
	if token.RefreshToken == "" {
		return nil, ErrNoRefreshToken
	}

	newToken, err := r.RefreshToken(ctx, token.RefreshToken)
	if err != nil {
		// If refresh fails but token hasn't expired yet, return the old token
		// This allows for graceful degradation
		if token.Valid() {
			return token, nil
		}
		return nil, fmt.Errorf("failed to refresh token: %w", err)
	}

	// Save the new token
	if err := r.storage.SaveToken(newToken); err != nil {
		// Log the error but return the token anyway
		// The token is valid, we just couldn't persist it
		return newToken, nil
	}

	return newToken, nil
}

// ForceRefresh forces a token refresh regardless of expiry.
// This is useful when receiving a 401 response from the API.
func (r *Refresher) ForceRefresh(ctx context.Context) (*oauth2.Token, error) {
	token, err := r.storage.LoadToken()
	if err != nil {
		return nil, fmt.Errorf("failed to load token: %w", err)
	}

	if token.RefreshToken == "" {
		return nil, ErrNoRefreshToken
	}

	newToken, err := r.RefreshToken(ctx, token.RefreshToken)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh token: %w", err)
	}

	if err := r.storage.SaveToken(newToken); err != nil {
		// Return the token even if save fails
		return newToken, nil
	}

	return newToken, nil
}
