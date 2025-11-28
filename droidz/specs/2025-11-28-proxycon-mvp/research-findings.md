# Proxycon MVP - Research Findings

Based on extensive research of existing implementations (CLIProxyAPI, CCProxy-API) and industry best practices.

---

## 1. Anthropic OAuth Details

### Recommended Approach: Use Claude Code's OAuth Flow

Anthropic does **not** provide a public OAuth2 API for Max subscribers. However, Claude Code CLI uses OAuth internally, and we can leverage the same flow.

**OAuth Endpoints:**
- Authorization: `claude.ai/oauth/authorize`
- Token Exchange: `https://console.anthropic.com/api/oauth/token`
- Token Refresh: `https://console.anthropic.com/api/oauth/token`

**Client ID (from Claude Code CLI):**
```
9d1c250a-e61b-44d9-88ed-5944d1962f5e
```

**Token Structure:**
- `access_token`: Prefixed with `sk-ant-oat01-` (expires after 8 hours)
- `refresh_token`: Prefixed with `sk-ant-ort01-` (indefinite validity)
- `expires_in`: 28800 seconds (8 hours)
- `scope`: `user:inference user:profile`

**Implementation:**
1. Start local callback server on port 54545
2. Open browser to authorization URL
3. Capture OAuth callback with authorization code
4. Exchange code for tokens
5. Store tokens securely in `~/.proxycon/tokens/`

**Sources:**
- [CLIProxyAPI Gist](https://gist.github.com/chandika/c4b64c5b8f5e29f6112021d46c159fdd)
- [Claude OAuth API Key Guide](https://www.alif.web.id/posts/claude-oauth-api-key)
- [CCProxy-API](https://github.com/CaddyGlow/ccproxy-api)

---

## 2. Token Refresh Strategy

### Recommended Approach: Proactive with Lazy Fallback

**Best Practice:** Use Go's `golang.org/x/oauth2` package which handles token refresh automatically, but implement proactive refresh as a safety measure.

**Strategy:**
1. **Proactive Refresh**: Refresh when 80% of TTL has elapsed (~6.4 hours for 8-hour tokens)
2. **Lazy Fallback**: Auto-refresh on 401 response from Anthropic
3. **Persist New Tokens**: Always save refreshed tokens immediately (refresh tokens may rotate)

**Implementation:**
```go
tokenSource := conf.TokenSource(ctx, token)
// Go's oauth2 library auto-refreshes when token is used
newToken, err := tokenSource.Token()
if newToken.AccessToken != token.AccessToken {
    SaveToken(newToken) // Persist immediately
}
```

**Key Points:**
- Access tokens expire after 8 hours
- Refresh tokens have indefinite validity but may rotate
- Always persist the new refresh token after use
- Add a grace/buffer period (5-10 minutes before expiry)

**Sources:**
- [Go OAuth2 Package](https://pkg.go.dev/golang.org/x/oauth2)
- [OAuth2 Refresh Token Best Practices](https://stateful.com/blog/oauth-refresh-token-best-practices)
- [Azure SDK Token Refresh Discussion](https://github.com/Azure/azure-sdk/issues/579)

---

## 3. Server Lifecycle (Foreground vs Daemon)

### Recommended Approach: Foreground by Default with Optional Background

**Best Practice:** Run in foreground by default (simpler debugging, logs to stdout), with optional daemon mode.

**Implementation:**
- `proxycon start` - Run in foreground (default)
- `proxycon start --daemon` or `proxycon start -d` - Run in background with PID file
- Use systemd/launchd for production daemon management (Phase 2)

**Rationale:**
- Foreground is simpler for development and debugging
- Modern deployment (Docker, systemd) handles daemonization externally
- PID file at `~/.proxycon/proxycon.pid` for background mode
- Signal handling (SIGTERM, SIGINT) for graceful shutdown

**Sources:**
- [Cobra CLI Framework](https://github.com/spf13/cobra)
- [Go CLI Best Practices](https://medium.com/swlh/how-to-structure-a-go-command-line-project-788c318a1d8c)

---

## 4. Error Handling for Upstream Failures

### Recommended Approach: Pass-Through with Automatic Recovery for Specific Cases

**Best Practice:** Transparent pass-through for most errors, with automatic recovery for transient failures.

**Strategy:**

| Error Type | Handling |
|------------|----------|
| 400 Bad Request | Pass through as-is (client error) |
| 401 Unauthorized | Auto-refresh token, retry once, then pass through |
| 403 Forbidden | Pass through as-is |
| 429 Rate Limited | Pass through (let client handle backoff) |
| 500 Server Error | Retry with exponential backoff (max 3 attempts) |
| 502/503/504 | Retry with exponential backoff (max 3 attempts) |
| Connection Error | Retry with exponential backoff (max 3 attempts) |

**Implementation:**
- Use exponential backoff: 1s, 2s, 4s delays
- Add `X-Proxycon-Retry-Count` header for debugging
- Log retry attempts at debug level
- Never retry POST requests with non-idempotent semantics (but Anthropic's API is idempotent)

**Sources:**
- [HAProxy Retry Configuration](https://www.haproxy.com/documentation/haproxy-configuration-tutorials/reliability/retries/)
- [Google Cloud Error Handling Best Practices](https://docs.google.com/healthcare-api/docs/best-practices-latency-error-handling)

---

## 5. First-Run Experience

### Recommended Approach: Fail with Clear Instructions

**Best Practice:** Fail fast with a helpful error message rather than auto-initiating flows.

**Behavior:**
```
$ proxycon start
Error: Not logged in. Run 'proxycon login' first to authenticate with your Anthropic account.

Quick start:
  1. proxycon login    # Authenticate with Anthropic
  2. proxycon start    # Start the proxy server
```

**Rationale:**
- Explicit is better than implicit
- Users should understand each step
- Avoids confusion about what's happening
- Browser opening unexpectedly can be jarring

**Alternative Considered:** Auto-login could be added as `proxycon start --login` for convenience.

**Sources:**
- [Go CLI Config Best Practices](https://dev.to/ilyakaznacheev/a-clean-way-to-pass-configs-in-a-go-application-1g64)

---

## 6. Config File Behavior

### Recommended Approach: Optional with Sensible Defaults

**Best Practice:** Config file is optional; use sensible defaults if not present.

**Strategy:**
1. Use defaults if no config file exists
2. Auto-create config file on first `proxycon login` with defaults + comments
3. Support `proxycon config` command to view/edit settings

**Default Config Location:** `~/.proxycon/config.yaml`

**Default Values:**
```yaml
# Proxycon configuration
port: 8317
log_level: info  # debug, info, warn, error
log_format: text # text, json
auto_refresh: true
```

**Precedence (highest to lowest):**
1. Command-line flags (`--port 8080`)
2. Environment variables (`PROXYCON_PORT=8080`)
3. Config file (`~/.proxycon/config.yaml`)
4. Built-in defaults

**Sources:**
- [Ultimate Config for Go Apps](https://benchkram.de/blog/dev/ultimate-config-for-golang-apps)
- [12-Factor App Config](https://12factor.net/config)

---

## 7. Testing Approach

### Recommended Approach: Mock + Integration Tests (Opt-In)

**Best Practice:** Use Go's `httptest` package for unit tests, with opt-in integration tests.

**Strategy:**

**Unit Tests (Default):**
- Use `httptest.NewServer()` to mock Anthropic API
- Test all handler logic, token refresh, error handling
- No external dependencies
- Run on every commit

**Integration Tests (Opt-In):**
- Test against real Anthropic API
- Gated by environment variable: `PROXYCON_INTEGRATION_TESTS=1`
- Requires valid tokens
- Run manually or in CI with secrets

**Implementation:**
```go
// Unit test with mock
func TestProxyHandler(t *testing.T) {
    mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Verify headers, return mock response
    }))
    defer mockServer.Close()

    // Point proxy at mock server for testing
}
```

**Test Mode Flag:**
- `proxycon start --test` could point to a local mock server
- Useful for Factory CLI integration testing without hitting Anthropic

**Sources:**
- [Testing Go with httptest](https://speedscale.com/blog/testing-golang-with-httptest/)
- [Learn Go with Tests - HTTP Server](https://quii.gitbook.io/learn-go-with-tests/build-an-application/http-server)

---

## 8. Logging Configuration

### Recommended Approach: Info Level Default, Structured JSON Optional

**Best Practice:** Use Go's `log/slog` with appropriate defaults for CLI tools.

**Defaults:**
- **Log Level:** `info` (shows startup, connections, errors)
- **Log Format:** `text` (human-readable for CLI)
- **Log Output:** `stderr` (stdout reserved for structured output)

**Log Levels:**
| Level | Use Case |
|-------|----------|
| `debug` | Request/response details (headers only, not bodies) |
| `info` | Startup, shutdown, token refresh, connections |
| `warn` | Token expiring soon, retry attempts |
| `error` | Failed requests, auth failures, crashes |

**Security Considerations:**
- **Never log request/response bodies** (may contain sensitive data)
- **Never log tokens** (even at debug level)
- Log headers selectively (redact Authorization header)
- Add `--verbose` flag for debug level

**Production (Phase 2):**
- JSON format for log aggregation: `--log-format json`
- File output: `--log-file ~/.proxycon/logs/proxy.log`
- Log rotation (handled by logrotate or built-in)

**Sources:**
- [Go slog Guide](https://betterstack.com/community/guides/logging/logging-in-go/)
- [Go Blog: Structured Logging with slog](https://go.dev/blog/slog)
- [slog Best Practices](https://www.dash0.com/guides/logging-in-go-with-slog)

---

## Summary of Recommendations

| Question | Recommendation |
|----------|----------------|
| 1. OAuth Details | Use Claude Code's OAuth flow (client ID, endpoints documented) |
| 2. Token Refresh | Proactive (80% TTL) + lazy (on 401) fallback |
| 3. Server Lifecycle | Foreground default, `--daemon` flag for background |
| 4. Error Handling | Pass-through with auto-retry for 5xx and auto-refresh for 401 |
| 5. First-Run | Fail with clear error message directing to `proxycon login` |
| 6. Config File | Optional with sensible defaults, auto-created on first login |
| 7. Testing | httptest mocks for unit tests, opt-in integration tests |
| 8. Logging | Info level, text format, never log bodies or tokens |
