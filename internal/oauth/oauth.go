package oauth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"proxycon/internal/config"
	"proxycon/internal/token"
)

// Authentication errors
var (
	// ErrBrowserOpenFailed indicates the browser could not be opened.
	ErrBrowserOpenFailed = errors.New("failed to open browser for authentication")

	// ErrTokenExchangeFailed indicates the token exchange request failed.
	ErrTokenExchangeFailed = errors.New("failed to exchange authorization code for tokens")

	// ErrStateGeneration indicates the state parameter could not be generated.
	ErrStateGeneration = errors.New("failed to generate secure state parameter")
)

// Authenticator handles the OAuth authentication flow.
type Authenticator struct {
	config     *oauth2.Config
	storage    *token.Storage
	httpClient *http.Client
}

// AuthenticatorOption is a functional option for configuring an Authenticator.
type AuthenticatorOption func(*Authenticator)

// WithHTTPClient sets a custom HTTP client for token exchange requests.
func WithHTTPClient(client *http.Client) AuthenticatorOption {
	return func(a *Authenticator) {
		a.httpClient = client
	}
}

// WithStorage sets a custom token storage.
func WithStorage(storage *token.Storage) AuthenticatorOption {
	return func(a *Authenticator) {
		a.storage = storage
	}
}

// NewAuthenticator creates a new OAuth authenticator.
func NewAuthenticator(opts ...AuthenticatorOption) *Authenticator {
	scopes := strings.Split(config.OAuthScopes, " ")

	a := &Authenticator{
		config: &oauth2.Config{
			ClientID: config.OAuthClientID,
			Endpoint: oauth2.Endpoint{
				AuthURL:  config.OAuthAuthorizationURL,
				TokenURL: config.OAuthTokenURL,
			},
			RedirectURL: config.OAuthRedirectURL(),
			Scopes:      scopes,
		},
		storage:    token.NewStorage(),
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}

	for _, opt := range opts {
		opt(a)
	}

	return a
}

// Login performs the complete OAuth login flow.
// It opens the browser for user authorization, waits for the callback,
// exchanges the authorization code for tokens, and saves them to storage.
func (a *Authenticator) Login(ctx context.Context) error {
	// Generate cryptographically secure state parameter for CSRF protection
	state, err := generateState()
	if err != nil {
		return fmt.Errorf("%w: %v", ErrStateGeneration, err)
	}

	// Build authorization URL
	authURL := a.buildAuthURL(state)

	// Start callback server
	callbackServer := NewCallbackServer(state)

	// Open browser to authorization URL
	if err := openBrowser(authURL); err != nil {
		return fmt.Errorf("%w: %v", ErrBrowserOpenFailed, err)
	}

	// Wait for callback with authorization code
	code, err := callbackServer.Start(ctx)
	if err != nil {
		return err
	}

	// Exchange authorization code for tokens
	tok, err := a.ExchangeCode(ctx, code)
	if err != nil {
		return err
	}

	// Save tokens to storage
	if err := a.storage.SaveToken(tok); err != nil {
		return fmt.Errorf("failed to save tokens: %w", err)
	}

	return nil
}

// buildAuthURL constructs the OAuth authorization URL with required parameters.
func (a *Authenticator) buildAuthURL(state string) string {
	return a.config.AuthCodeURL(state, oauth2.AccessTypeOffline)
}

// ExchangeCode exchanges an authorization code for OAuth tokens.
func (a *Authenticator) ExchangeCode(ctx context.Context, code string) (*oauth2.Token, error) {
	// Prepare the token exchange request
	data := url.Values{
		"grant_type":   {"authorization_code"},
		"code":         {code},
		"redirect_uri": {a.config.RedirectURL},
		"client_id":    {a.config.ClientID},
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		a.config.Endpoint.TokenURL,
		strings.NewReader(data.Encode()),
	)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %v", ErrTokenExchangeFailed, err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %v", ErrTokenExchangeFailed, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: server returned status %d", ErrTokenExchangeFailed, resp.StatusCode)
	}

	// Parse the token response
	var tokenResp struct {
		AccessToken  string `json:"access_token"`
		TokenType    string `json:"token_type"`
		ExpiresIn    int64  `json:"expires_in"`
		RefreshToken string `json:"refresh_token"`
		Scope        string `json:"scope"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return nil, fmt.Errorf("%w: failed to parse response: %v", ErrTokenExchangeFailed, err)
	}

	if tokenResp.AccessToken == "" {
		return nil, fmt.Errorf("%w: no access token in response", ErrTokenExchangeFailed)
	}

	// Build the OAuth token
	tok := &oauth2.Token{
		AccessToken:  tokenResp.AccessToken,
		TokenType:    tokenResp.TokenType,
		RefreshToken: tokenResp.RefreshToken,
	}

	// Set expiry if provided
	if tokenResp.ExpiresIn > 0 {
		tok.Expiry = time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second)
	}

	return tok, nil
}

// GetAuthURL returns the authorization URL for manual authentication.
// This is useful when automatic browser opening is not possible.
func (a *Authenticator) GetAuthURL() (string, string, error) {
	state, err := generateState()
	if err != nil {
		return "", "", fmt.Errorf("%w: %v", ErrStateGeneration, err)
	}

	authURL := a.buildAuthURL(state)
	return authURL, state, nil
}

// IsAuthenticated checks if valid tokens exist in storage.
func (a *Authenticator) IsAuthenticated() bool {
	tok, err := a.storage.LoadToken()
	if err != nil {
		return false
	}
	return tok.Valid()
}

// Logout removes stored tokens.
func (a *Authenticator) Logout() error {
	return a.storage.DeleteToken()
}

// generateState generates a cryptographically secure random state parameter.
// The state parameter is used for CSRF protection in the OAuth flow.
func generateState() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

// openBrowser opens the specified URL in the default browser.
// It supports macOS (darwin), Linux, and Windows.
func openBrowser(url string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", url)
	default:
		return fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}

	return cmd.Start()
}

// OpenBrowser is an exported wrapper for testing and CLI usage.
func OpenBrowser(url string) error {
	return openBrowser(url)
}
