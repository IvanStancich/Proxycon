// Package token provides token storage and refresh functionality for OAuth tokens.
package token

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"golang.org/x/oauth2"
	"proxycon/internal/config"
)

// Storage errors
var (
	// ErrTokenNotFound indicates the token file does not exist.
	ErrTokenNotFound = errors.New("token not found")

	// ErrTokenInvalid indicates the token file contains invalid data.
	ErrTokenInvalid = errors.New("token data is invalid")

	// ErrTokenExpired indicates the token has expired and cannot be refreshed.
	ErrTokenExpired = errors.New("token has expired")
)

// Storage provides thread-safe token persistence operations.
type Storage struct {
	mu sync.RWMutex
}

// NewStorage creates a new Storage instance.
func NewStorage() *Storage {
	return &Storage{}
}

// storedToken is the JSON representation of an OAuth token.
// This matches the oauth2.Token structure for JSON serialization.
type storedToken struct {
	AccessToken  string    `json:"access_token"`
	TokenType    string    `json:"token_type"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	Expiry       time.Time `json:"expiry,omitempty"`
}

// SaveToken persists an OAuth token to disk with secure file permissions.
// The token is saved to ~/.proxycon/tokens/anthropic.json with 0600 permissions.
func (s *Storage) SaveToken(token *oauth2.Token) error {
	if token == nil {
		return fmt.Errorf("%w: token cannot be nil", ErrTokenInvalid)
	}

	if token.AccessToken == "" {
		return fmt.Errorf("%w: access token is empty", ErrTokenInvalid)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Ensure tokens directory exists
	if err := config.EnsureTokensDir(); err != nil {
		return fmt.Errorf("failed to create tokens directory: %w", err)
	}

	tokenPath, err := config.TokenFilePath()
	if err != nil {
		return fmt.Errorf("failed to get token file path: %w", err)
	}

	// Convert oauth2.Token to storedToken for JSON serialization
	st := storedToken{
		AccessToken:  token.AccessToken,
		TokenType:    token.TokenType,
		RefreshToken: token.RefreshToken,
		Expiry:       token.Expiry,
	}

	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal token: %w", err)
	}

	// Write with secure permissions (owner read/write only)
	if err := os.WriteFile(tokenPath, data, config.TokenFilePermissions); err != nil {
		return fmt.Errorf("failed to write token file: %w", err)
	}

	return nil
}

// LoadToken reads an OAuth token from disk.
// Returns ErrTokenNotFound if the token file does not exist.
// Returns ErrTokenInvalid if the token file contains invalid data.
func (s *Storage) LoadToken() (*oauth2.Token, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tokenPath, err := config.TokenFilePath()
	if err != nil {
		return nil, fmt.Errorf("failed to get token file path: %w", err)
	}

	data, err := os.ReadFile(tokenPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrTokenNotFound
		}
		return nil, fmt.Errorf("failed to read token file: %w", err)
	}

	var st storedToken
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrTokenInvalid, err)
	}

	if st.AccessToken == "" {
		return nil, fmt.Errorf("%w: access token is empty", ErrTokenInvalid)
	}

	// Convert storedToken back to oauth2.Token
	token := &oauth2.Token{
		AccessToken:  st.AccessToken,
		TokenType:    st.TokenType,
		RefreshToken: st.RefreshToken,
		Expiry:       st.Expiry,
	}

	return token, nil
}

// TokenExists checks if a token file exists on disk.
func (s *Storage) TokenExists() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tokenPath, err := config.TokenFilePath()
	if err != nil {
		return false
	}

	_, err = os.Stat(tokenPath)
	return err == nil
}

// DeleteToken removes the token file from disk.
// Returns nil if the token file does not exist.
func (s *Storage) DeleteToken() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tokenPath, err := config.TokenFilePath()
	if err != nil {
		return fmt.Errorf("failed to get token file path: %w", err)
	}

	if err := os.Remove(tokenPath); err != nil {
		if os.IsNotExist(err) {
			return nil // Already deleted, not an error
		}
		return fmt.Errorf("failed to delete token file: %w", err)
	}

	return nil
}

// GetTokenFilePermissions returns the current file permissions of the token file.
// This is useful for verifying secure file permissions in tests.
func (s *Storage) GetTokenFilePermissions() (os.FileMode, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tokenPath, err := config.TokenFilePath()
	if err != nil {
		return 0, fmt.Errorf("failed to get token file path: %w", err)
	}

	info, err := os.Stat(tokenPath)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, ErrTokenNotFound
		}
		return 0, fmt.Errorf("failed to stat token file: %w", err)
	}

	return info.Mode().Perm(), nil
}
