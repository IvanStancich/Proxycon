// Package proxy provides the HTTP proxy server for forwarding requests to the Anthropic API.
package proxy

import (
	"net/http"
	"strings"

	"proxycon/internal/config"
)

// TransformRequest clones the incoming request and transforms headers for upstream.
// It removes API key authentication headers and adds OAuth Bearer token authentication.
//
// Transformations performed:
//   - Removes x-api-key header
//   - Removes Authorization header if it contains an API key format
//   - Adds Authorization: Bearer {token} header
//   - Updates Host header for upstream
//   - Preserves all other headers
func TransformRequest(req *http.Request, token string) *http.Request {
	// Clone the request to avoid modifying the original
	clone := req.Clone(req.Context())

	// Remove API key authentication headers
	clone.Header.Del("x-api-key")
	clone.Header.Del("X-Api-Key")

	// Remove Authorization header if it contains API key format
	// API keys typically start with "sk-" prefix
	if authHeader := clone.Header.Get("Authorization"); authHeader != "" {
		if isAPIKeyAuth(authHeader) {
			clone.Header.Del("Authorization")
		}
	}

	// Add OAuth Bearer token
	clone.Header.Set("Authorization", "Bearer "+token)

	// Update Host header for upstream
	clone.Host = getUpstreamHost()
	clone.Header.Set("Host", clone.Host)

	return clone
}

// TransformResponse passes through the response as-is for MVP.
// No transformations are applied to responses.
func TransformResponse(resp *http.Response) *http.Response {
	return resp
}

// isAPIKeyAuth checks if the Authorization header contains an API key format.
// Anthropic API keys start with "sk-ant-" prefix.
// Also handles bare API keys (without Bearer prefix).
func isAPIKeyAuth(authHeader string) bool {
	// Check for bare API key
	if strings.HasPrefix(authHeader, "sk-") {
		return true
	}

	// Check for Bearer token with API key
	if strings.HasPrefix(authHeader, "Bearer ") {
		tokenValue := strings.TrimPrefix(authHeader, "Bearer ")
		if strings.HasPrefix(tokenValue, "sk-") {
			return true
		}
	}

	return false
}

// getUpstreamHost extracts the host from the Anthropic API base URL.
func getUpstreamHost() string {
	// Parse host from the base URL (https://api.anthropic.com -> api.anthropic.com)
	baseURL := config.AnthropicAPIBaseURL
	if strings.HasPrefix(baseURL, "https://") {
		return strings.TrimPrefix(baseURL, "https://")
	}
	if strings.HasPrefix(baseURL, "http://") {
		return strings.TrimPrefix(baseURL, "http://")
	}
	return baseURL
}
