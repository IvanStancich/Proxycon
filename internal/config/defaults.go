// Package config provides configuration management for Proxycon.
package config

import (
	"fmt"
	"os"
	"path/filepath"
)

// Server defaults
const (
	// DefaultPort is the default port for the proxy server
	DefaultPort = 8317

	// DefaultHost is the default host for the proxy server (localhost only for security)
	DefaultHost = "127.0.0.1"
)

// Logging defaults
const (
	// DefaultLogLevel is the default logging level
	DefaultLogLevel = "info"

	// DefaultLogFormat is the default logging format
	DefaultLogFormat = "text"
)

// OAuth configuration
const (
	// OAuthAuthorizationURL is the Anthropic OAuth authorization endpoint
	OAuthAuthorizationURL = "https://claude.ai/oauth/authorize"

	// OAuthTokenURL is the Anthropic OAuth token endpoint
	OAuthTokenURL = "https://console.anthropic.com/api/oauth/token"

	// OAuthClientID is the OAuth client ID for Proxycon (Claude Code's client ID)
	OAuthClientID = "9d1c250a-e61b-44d9-88ed-5944d1962f5e"

	// OAuthCallbackPort is the port for the OAuth callback server
	OAuthCallbackPort = 54545

	// OAuthCallbackPath is the path for the OAuth callback endpoint
	OAuthCallbackPath = "/oauth/callback"

	// OAuthScopes are the OAuth scopes required for API access
	OAuthScopes = "user:inference user:profile"
)

// Token management
const (
	// TokenRefreshThreshold is the percentage of TTL elapsed before proactive refresh (80%)
	TokenRefreshThreshold = 0.8

	// TokenAccessTTL is the default access token TTL in seconds (8 hours)
	TokenAccessTTL = 28800
)

// Anthropic API
const (
	// AnthropicAPIBaseURL is the base URL for the Anthropic API
	AnthropicAPIBaseURL = "https://api.anthropic.com"
)

// HTTP timeouts
const (
	// DefaultReadTimeout is the default HTTP read timeout in seconds
	DefaultReadTimeout = 30

	// DefaultWriteTimeout is the default HTTP write timeout (0 for streaming)
	DefaultWriteTimeout = 0

	// DefaultIdleTimeout is the default HTTP idle timeout in seconds
	DefaultIdleTimeout = 120

	// OAuthCallbackTimeout is the timeout for OAuth callback in minutes
	OAuthCallbackTimeout = 5

	// GracefulShutdownTimeout is the timeout for graceful shutdown in seconds
	GracefulShutdownTimeout = 5
)

// Retry configuration
const (
	// MaxRetries is the maximum number of retry attempts
	MaxRetries = 3

	// InitialRetryDelay is the initial retry delay in seconds
	InitialRetryDelay = 1

	// RetryBackoffMultiplier is the backoff multiplier for retries
	RetryBackoffMultiplier = 2

	// MaxRetryDelay is the maximum retry delay in seconds
	MaxRetryDelay = 4
)

// OAuth auto-refresh
const (
	// DefaultAutoRefresh indicates whether tokens should be auto-refreshed
	DefaultAutoRefresh = true
)

// Dashboard defaults
const (
	// DefaultDashboardPort is the default port for the dashboard server
	DefaultDashboardPort = 8318

	// DefaultDashboardEnabled indicates whether the dashboard is enabled by default
	DefaultDashboardEnabled = true
)

// Directory and file names
const (
	// ConfigDirName is the name of the configuration directory
	ConfigDirName = ".proxycon"

	// ConfigFileName is the name of the configuration file
	ConfigFileName = "config.yaml"

	// TokensDirName is the name of the tokens subdirectory
	TokensDirName = "tokens"

	// TokenFileName is the name of the token file
	TokenFileName = "anthropic.json"

	// PIDFileName is the name of the PID file
	PIDFileName = "proxycon.pid"
)

// File permissions
const (
	// DirPermissions is the permission mode for directories
	DirPermissions = 0700

	// FilePermissions is the permission mode for regular files
	FilePermissions = 0600

	// TokenFilePermissions is the permission mode for token files (owner read/write only)
	TokenFilePermissions = 0600
)

// ConfigDir returns the path to the configuration directory (~/.proxycon/)
func ConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ConfigDirName), nil
}

// ConfigFilePath returns the path to the configuration file (~/.proxycon/config.yaml)
func ConfigFilePath() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, ConfigFileName), nil
}

// TokensDir returns the path to the tokens directory (~/.proxycon/tokens/)
func TokensDir() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, TokensDirName), nil
}

// TokenFilePath returns the path to the token file (~/.proxycon/tokens/anthropic.json)
func TokenFilePath() (string, error) {
	dir, err := TokensDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, TokenFileName), nil
}

// PIDFilePath returns the path to the PID file (~/.proxycon/proxycon.pid)
func PIDFilePath() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, PIDFileName), nil
}

// OAuthRedirectURL returns the full OAuth redirect URL
func OAuthRedirectURL() string {
	return fmt.Sprintf("http://localhost:%d%s", OAuthCallbackPort, OAuthCallbackPath)
}
