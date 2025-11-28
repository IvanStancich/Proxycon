# Tasks List for Proxycon MVP

This document outlines the implementation tasks for the Proxycon MVP - a local proxy server that enables Factory Droid CLI users to leverage their Anthropic Max subscription via OAuth authentication.

---

## Task Group 1: Project Setup & Infrastructure

### Task 1.1: Initialize Go Module and Project Structure [COMPLETED]

- **Description**: Set up the Go module with required dependencies and create the foundational directory structure for the project.
- **Files to Create**:
  - `/Users/ivan/Desktop/apps/Proxycon/go.mod`
  - `/Users/ivan/Desktop/apps/Proxycon/go.sum`
  - `/Users/ivan/Desktop/apps/Proxycon/cmd/proxycon/main.go` (entry point stub)
  - `/Users/ivan/Desktop/apps/Proxycon/Makefile`
- **Dependencies**: None
- **Acceptance Criteria**: DEL-01, DEL-02, DEL-03
- **Complexity**: Small

**Sub-tasks**:
1. Run `go mod init github.com/yourusername/proxycon` (or appropriate module path)
2. Add dependencies:
   - `github.com/spf13/cobra`
   - `golang.org/x/oauth2`
   - `gopkg.in/yaml.v3`
3. Create directory structure:
   ```
   cmd/proxycon/
   internal/oauth/
   internal/proxy/
   internal/token/
   internal/config/
   internal/cli/
   ```
4. Create basic `main.go` that imports and executes root command
5. Create `Makefile` with targets: `build`, `test`, `clean`, `install`

---

### Task 1.2: Create Configuration Defaults Module [COMPLETED]

- **Description**: Implement the configuration defaults and constants used throughout the application.
- **Files to Create**:
  - `/Users/ivan/Desktop/apps/Proxycon/internal/config/defaults.go`
- **Dependencies**: Task 1.1
- **Acceptance Criteria**: CLI-06, CLI-07
- **Complexity**: Small

**Sub-tasks**:
1. Define constants:
   - Default port: 8317
   - Default host: "127.0.0.1"
   - Default log level: "info"
   - OAuth authorization URL: `https://claude.ai/oauth/authorize`
   - OAuth token URL: `https://console.anthropic.com/api/oauth/token`
   - OAuth client ID: `9d1c250a-e61b-44d9-88ed-5944d1962f5e`
   - OAuth callback port: 54545
   - OAuth scopes: `user:inference user:profile`
   - Token refresh threshold: 0.8 (80%)
   - Anthropic API base URL: `https://api.anthropic.com`
2. Define config directory path: `~/.proxycon/`
3. Define token file path: `~/.proxycon/tokens/anthropic.json`
4. Define PID file path: `~/.proxycon/proxycon.pid`

---

### Task 1.3: Implement Configuration Manager [COMPLETED]

- **Description**: Create the configuration loading, parsing, and precedence handling (CLI flags > env vars > config file > defaults).
- **Files to Create**:
  - `/Users/ivan/Desktop/apps/Proxycon/internal/config/config.go`
  - `/Users/ivan/Desktop/apps/Proxycon/internal/config/config_test.go`
- **Dependencies**: Task 1.2
- **Acceptance Criteria**: Referenced by all CLI commands
- **Complexity**: Medium

**Sub-tasks**:
1. Define `Config` struct with fields:
   - Server (Port, Host)
   - Logging (Level, Format)
   - OAuth (AutoRefresh, RefreshThreshold)
2. Implement `Load()` function that:
   - Reads config file from `~/.proxycon/config.yaml` if exists
   - Applies environment variable overrides (PROXYCON_PORT, PROXYCON_HOST, PROXYCON_LOG_LEVEL)
   - Returns config with defaults for missing values
3. Implement `Save()` function to write config file
4. Implement `EnsureDir()` to create `~/.proxycon/` if not exists
5. Write unit tests for:
   - Default values applied when no config
   - Config file parsing
   - Environment variable precedence
   - Invalid config handling

---

## Task Group 2: Token Storage & Management

### Task 2.1: Implement Token Storage

- **Description**: Create secure token persistence with proper file permissions (0600).
- **Files to Create**:
  - `/Users/ivan/Desktop/apps/Proxycon/internal/token/storage.go`
  - `/Users/ivan/Desktop/apps/Proxycon/internal/token/token_test.go`
- **Dependencies**: Task 1.2, Task 1.3
- **Acceptance Criteria**: AUTH-02, AUTH-03, SEC-03
- **Complexity**: Medium

**Sub-tasks**:
1. Define `Token` struct matching oauth2.Token:
   - AccessToken
   - RefreshToken
   - TokenType
   - Expiry (time.Time)
2. Implement `SaveToken(token *oauth2.Token) error`:
   - Create tokens directory if not exists
   - Marshal token to JSON
   - Write to `~/.proxycon/tokens/anthropic.json` with 0600 permissions
3. Implement `LoadToken() (*oauth2.Token, error)`:
   - Read from token file
   - Unmarshal JSON to oauth2.Token
   - Return error if file not found or invalid
4. Implement `TokenExists() bool`
5. Implement `DeleteToken() error`
6. Write unit tests for:
   - Save and load roundtrip
   - File permissions verification
   - Missing file handling

---

### Task 2.2: Implement Token Refresh Logic

- **Description**: Create token refresh functionality with proactive refresh at 80% TTL and lazy refresh on 401.
- **Files to Create**:
  - `/Users/ivan/Desktop/apps/Proxycon/internal/token/refresh.go`
- **Dependencies**: Task 2.1
- **Acceptance Criteria**: TOKEN-01, TOKEN-02, TOKEN-03, TOKEN-04, TOKEN-05
- **Complexity**: Medium

**Sub-tasks**:
1. Implement `TokenSource` that wraps oauth2.TokenSource:
   - Checks if token needs proactive refresh (80% of TTL elapsed)
   - Triggers refresh and persists new token
2. Implement `NeedsRefresh(token *oauth2.Token) bool`:
   - Calculate elapsed time vs TTL
   - Return true if > 80% elapsed or already expired
3. Implement `RefreshToken(ctx context.Context, refreshToken string) (*oauth2.Token, error)`:
   - Call token endpoint with refresh_token grant
   - Return new token
   - Handle refresh failure gracefully
4. Implement `GetValidToken(ctx context.Context) (*oauth2.Token, error)`:
   - Load token from storage
   - Check if refresh needed
   - Refresh if needed and save
   - Return valid token
5. Write unit tests for:
   - Proactive refresh threshold calculation
   - Token source behavior
   - Refresh error handling

---

## Task Group 3: OAuth Authentication Flow

### Task 3.1: Implement OAuth Callback Server

- **Description**: Create the local HTTP server that handles OAuth callbacks on port 54545.
- **Files to Create**:
  - `/Users/ivan/Desktop/apps/Proxycon/internal/oauth/callback.go`
- **Dependencies**: Task 1.2
- **Acceptance Criteria**: AUTH-01, AUTH-06
- **Complexity**: Medium

**Sub-tasks**:
1. Implement `CallbackServer` struct:
   - Port: 54545
   - Path: `/oauth/callback`
   - Timeout: 5 minutes
   - Channel for auth code result
2. Implement `Start(ctx context.Context) error`:
   - Start HTTP server on localhost:54545
   - Register callback handler
   - Wait for callback or timeout
3. Implement callback handler:
   - Extract `code` and `state` from query params
   - Validate state parameter
   - Send code via channel
   - Render success HTML page to browser
4. Implement `Stop()` for graceful shutdown
5. Handle error cases:
   - Port already in use
   - Timeout waiting for callback
   - Invalid state parameter

---

### Task 3.2: Implement OAuth Flow Orchestration

- **Description**: Create the main OAuth flow that coordinates browser opening, callback handling, and token exchange.
- **Files to Create**:
  - `/Users/ivan/Desktop/apps/Proxycon/internal/oauth/oauth.go`
  - `/Users/ivan/Desktop/apps/Proxycon/internal/oauth/oauth_test.go`
- **Dependencies**: Task 3.1, Task 2.1
- **Acceptance Criteria**: AUTH-01, AUTH-02, AUTH-04, AUTH-05
- **Complexity**: Medium

**Sub-tasks**:
1. Implement `Authenticator` struct with oauth2.Config:
   - ClientID: `9d1c250a-e61b-44d9-88ed-5944d1962f5e`
   - AuthURL: `https://claude.ai/oauth/authorize`
   - TokenURL: `https://console.anthropic.com/api/oauth/token`
   - RedirectURL: `http://localhost:54545/oauth/callback`
   - Scopes: `user:inference`, `user:profile`
2. Implement `Login(ctx context.Context) error`:
   - Generate random state parameter (CSRF protection)
   - Build authorization URL
   - Start callback server
   - Open browser to authorization URL
   - Wait for callback with auth code
   - Exchange code for tokens
   - Save tokens to storage
3. Implement `OpenBrowser(url string) error`:
   - Cross-platform browser opening (darwin: open, linux: xdg-open, windows: start)
4. Implement `ExchangeCode(ctx context.Context, code string) (*oauth2.Token, error)`
5. Write unit tests for:
   - Authorization URL generation
   - State validation
   - Code exchange (mock HTTP)

---

## Task Group 4: Proxy Server Core

### Task 4.1: Implement Header Transformation

- **Description**: Create request header transformation logic to swap API key auth for OAuth Bearer token.
- **Files to Create**:
  - `/Users/ivan/Desktop/apps/Proxycon/internal/proxy/transform.go`
- **Dependencies**: Task 2.2
- **Acceptance Criteria**: PROXY-03, PROXY-04, PROXY-05
- **Complexity**: Small

**Sub-tasks**:
1. Implement `TransformRequest(req *http.Request, token string) *http.Request`:
   - Clone the request
   - Remove `x-api-key` header
   - Remove `Authorization` header if contains API key format
   - Add `Authorization: Bearer {token}` header
   - Update Host header for upstream
   - Preserve all other headers
2. Implement `TransformResponse(resp *http.Response) *http.Response`:
   - Pass through response as-is (no transformation needed for MVP)
3. Write unit tests for:
   - API key removal
   - Bearer token injection
   - Header preservation

---

### Task 4.2: Implement Streaming Support

- **Description**: Create SSE (Server-Sent Events) streaming support for proxying streaming responses.
- **Files to Create**:
  - `/Users/ivan/Desktop/apps/Proxycon/internal/proxy/streaming.go`
- **Dependencies**: None
- **Acceptance Criteria**: PROXY-06
- **Complexity**: Medium

**Sub-tasks**:
1. Implement `IsStreamingRequest(req *http.Request) bool`:
   - Parse request body for `"stream": true`
   - Use a TeeReader to avoid consuming the body
2. Implement `StreamResponse(w http.ResponseWriter, resp *http.Response) error`:
   - Set SSE headers: `Content-Type: text/event-stream`, `Cache-Control: no-cache`
   - Flush headers immediately
   - Copy chunks from upstream to client using io.Copy with Flusher
   - Handle connection closure from either end
3. Implement `copyWithFlush(dst http.ResponseWriter, src io.Reader) error`:
   - Read chunks
   - Write to response
   - Flush after each chunk
4. Write unit tests for:
   - Streaming detection
   - Chunk forwarding

---

### Task 4.3: Implement Request Handler

- **Description**: Create the main HTTP handler that processes incoming requests, transforms them, and forwards to Anthropic API.
- **Files to Create**:
  - `/Users/ivan/Desktop/apps/Proxycon/internal/proxy/handler.go`
- **Dependencies**: Task 4.1, Task 4.2, Task 2.2
- **Acceptance Criteria**: PROXY-02, PROXY-07, ERR-01, ERR-02, ERR-03, ERR-04, ERR-05, SEC-01, SEC-02, SEC-05
- **Complexity**: Large

**Sub-tasks**:
1. Implement `ProxyHandler` struct:
   - TokenManager (from token package)
   - HttpClient with appropriate timeouts
   - Logger (slog)
   - Upstream URL (https://api.anthropic.com)
2. Implement `ServeHTTP(w http.ResponseWriter, r *http.Request)`:
   - Get valid token (triggers refresh if needed)
   - Transform request headers
   - Build upstream URL (preserve path and query)
   - Forward request to upstream
   - Handle response based on streaming or not
3. Implement retry logic for 5xx and connection errors:
   - Max 3 retries
   - Exponential backoff: 1s, 2s, 4s
   - Do not retry 4xx errors
4. Implement 401 handling:
   - Auto-refresh token
   - Retry request once
   - Pass through if still fails
5. Implement error response format:
   ```json
   {"error": {"type": "proxy_error", "message": "...", "code": "..."}}
   ```
6. Ensure logging:
   - Never log tokens (SEC-01)
   - Never log request/response bodies (SEC-02)
   - Log at appropriate levels
7. Write unit tests with httptest:
   - Successful request forwarding
   - Header transformation
   - Retry behavior
   - 401 token refresh
   - Error response format

---

### Task 4.4: Implement Proxy Server

- **Description**: Create the HTTP server wrapper with graceful shutdown support.
- **Files to Create**:
  - `/Users/ivan/Desktop/apps/Proxycon/internal/proxy/server.go`
  - `/Users/ivan/Desktop/apps/Proxycon/internal/proxy/proxy_test.go`
- **Dependencies**: Task 4.3
- **Acceptance Criteria**: PROXY-01, PROXY-08, PROXY-09
- **Complexity**: Medium

**Sub-tasks**:
1. Implement `Server` struct:
   - http.Server with configured timeouts
   - Handler (ProxyHandler)
   - Config (port, host)
   - Logger
2. Implement `New(config *config.Config, tokenManager *token.Manager) *Server`
3. Implement `Start(ctx context.Context) error`:
   - Configure server: `127.0.0.1:{port}` (PROXY-08)
   - Set timeouts: Read=30s, Write=0 (streaming), Idle=120s
   - Start listening
   - Log startup message with address
4. Implement `Shutdown(ctx context.Context) error`:
   - Graceful shutdown with 5s timeout
   - Complete in-flight requests
5. Implement signal handling wrapper:
   - Listen for SIGTERM, SIGINT
   - Trigger shutdown
6. Write integration-style unit tests:
   - Server starts on configured port
   - Graceful shutdown completes
   - Localhost-only binding verification

---

## Task Group 5: CLI Commands

### Task 5.1: Implement Root Command

- **Description**: Create the root Cobra command with global flags and version info.
- **Files to Create**:
  - `/Users/ivan/Desktop/apps/Proxycon/internal/cli/root.go`
- **Dependencies**: Task 1.3
- **Acceptance Criteria**: CLI foundation
- **Complexity**: Small

**Sub-tasks**:
1. Create root command with:
   - Use: "proxycon"
   - Short description
   - Long description
   - Version flag
2. Add global persistent flags:
   - `--config` for config file path
   - `--verbose` / `-v` for debug logging
3. Initialize slog logger based on flags
4. Wire up config loading in PersistentPreRun
5. Add subcommands (will be implemented in subsequent tasks)

---

### Task 5.2: Implement Login Command

- **Description**: Create the `proxycon login` command that initiates OAuth flow.
- **Files to Create**:
  - `/Users/ivan/Desktop/apps/Proxycon/internal/cli/login.go`
- **Dependencies**: Task 5.1, Task 3.2
- **Acceptance Criteria**: CLI-03, AUTH-01, AUTH-02, AUTH-04, AUTH-05
- **Complexity**: Small

**Sub-tasks**:
1. Create `login` command:
   - Use: "login"
   - Short: "Authenticate with Anthropic"
2. Implement Run function:
   - Print "Opening browser for authentication..."
   - Call oauth.Authenticator.Login()
   - Handle success: print tokens saved message
   - Handle error: print clear error message
3. Create config directory on first login if not exists
4. Output messages:
   - Success: "Successfully authenticated! Tokens saved to ~/.proxycon/tokens/anthropic.json"
   - Failure: "Error: Authentication failed: {reason}"

---

### Task 5.3: Implement Start Command

- **Description**: Create the `proxycon start` command with foreground/daemon modes.
- **Files to Create**:
  - `/Users/ivan/Desktop/apps/Proxycon/internal/cli/start.go`
- **Dependencies**: Task 5.1, Task 4.4, Task 2.2
- **Acceptance Criteria**: CLI-01, CLI-05, CLI-06, CLI-07, CLI-08
- **Complexity**: Medium

**Sub-tasks**:
1. Create `start` command:
   - Use: "start"
   - Short: "Start the proxy server"
2. Add flags:
   - `--port` / `-p` (default from config)
   - `--daemon` / `-d` (default false)
   - `--verbose` / `-v` (enable debug logging)
3. Implement pre-run checks:
   - Verify tokens exist (TOKEN_EXISTS)
   - If not logged in: exit with code 1 and message directing to `proxycon login`
   - Check if port is available
   - Check if PID file exists (daemon already running)
4. Implement foreground mode:
   - Start server
   - Block until signal
   - Log to stdout
5. Implement daemon mode:
   - Fork process (or use exec with proper flags)
   - Write PID to `~/.proxycon/proxycon.pid`
   - Exit parent process
6. Exit codes:
   - 0: Clean shutdown
   - 1: Not logged in
   - 2: Port already in use
   - 3: Configuration error

---

### Task 5.4: Implement Stop Command

- **Description**: Create the `proxycon stop` command to stop a running daemon.
- **Files to Create**:
  - `/Users/ivan/Desktop/apps/Proxycon/internal/cli/stop.go`
- **Dependencies**: Task 5.1
- **Acceptance Criteria**: CLI-02
- **Complexity**: Small

**Sub-tasks**:
1. Create `stop` command:
   - Use: "stop"
   - Short: "Stop the proxy server"
2. Implement Run function:
   - Read PID from `~/.proxycon/proxycon.pid`
   - If PID file not found, check if process on default port
   - Send SIGTERM to process
   - Wait up to 5 seconds
   - If still running, send SIGKILL
   - Remove PID file
3. Output messages:
   - Success: "Proxy server stopped"
   - Not running: "Proxy server is not running"
4. Exit codes:
   - 0: Successfully stopped
   - 1: Server not running

---

### Task 5.5: Implement Status Command

- **Description**: Create the `proxycon status` command to display auth and proxy status.
- **Files to Create**:
  - `/Users/ivan/Desktop/apps/Proxycon/internal/cli/status.go`
- **Dependencies**: Task 5.1, Task 2.1
- **Acceptance Criteria**: CLI-04
- **Complexity**: Small

**Sub-tasks**:
1. Create `status` command:
   - Use: "status"
   - Short: "Show proxy and auth status"
2. Implement authentication status:
   - Load token from storage
   - Check if valid/expired/not present
   - Calculate time remaining until expiry
3. Implement proxy status:
   - Check if PID file exists
   - Verify process is actually running
   - Read port from PID file or config
   - Calculate uptime if available
4. Output format:
   ```
   Proxycon Status
   ===============

   Authentication:
     Status: Authenticated / Expired / Not logged in
     Token Expires: 2025-11-28 18:00:00 (5h 32m remaining)

   Proxy Server:
     Status: Running / Stopped
     Address: http://127.0.0.1:8317
     PID: 12345
   ```

---

### Task 5.6: Wire Up CLI Entry Point

- **Description**: Connect all CLI commands in main.go and ensure proper initialization order.
- **Files to Modify**:
  - `/Users/ivan/Desktop/apps/Proxycon/cmd/proxycon/main.go`
- **Dependencies**: Task 5.1, Task 5.2, Task 5.3, Task 5.4, Task 5.5
- **Acceptance Criteria**: All CLI commands functional
- **Complexity**: Small

**Sub-tasks**:
1. Import cli package
2. Call cli.Execute() from main
3. Handle top-level errors
4. Set exit codes appropriately
5. Verify all commands are registered

---

## Task Group 6: Testing & Quality

### Task 6.1: Create Unit Test Suite

- **Description**: Ensure all core packages have comprehensive unit tests using mocks.
- **Files to Verify/Complete**:
  - `/Users/ivan/Desktop/apps/Proxycon/internal/config/config_test.go`
  - `/Users/ivan/Desktop/apps/Proxycon/internal/token/token_test.go`
  - `/Users/ivan/Desktop/apps/Proxycon/internal/oauth/oauth_test.go`
  - `/Users/ivan/Desktop/apps/Proxycon/internal/proxy/proxy_test.go`
- **Dependencies**: All implementation tasks
- **Acceptance Criteria**: Testing principles from project standards
- **Complexity**: Medium

**Sub-tasks**:
1. Review and complete config tests:
   - Test default value loading
   - Test YAML parsing
   - Test environment variable override
   - Test config precedence
2. Review and complete token tests:
   - Test token save/load roundtrip
   - Test file permissions (0600)
   - Test refresh threshold calculation
3. Review and complete oauth tests:
   - Test authorization URL building
   - Test state parameter validation
   - Mock code exchange
4. Review and complete proxy tests:
   - Test header transformation
   - Test streaming detection
   - Test retry logic with mock server
   - Test error response format
5. Ensure all tests:
   - Test behavior, not implementation
   - Mock external dependencies
   - Run fast (< 1 second each)

---

### Task 6.2: Create Integration Test Framework

- **Description**: Set up opt-in integration tests that run against real Anthropic API.
- **Files to Create**:
  - `/Users/ivan/Desktop/apps/Proxycon/test/integration/integration_test.go`
- **Dependencies**: All implementation tasks
- **Acceptance Criteria**: Integration test capability
- **Complexity**: Medium

**Sub-tasks**:
1. Create test file with build tag or env check:
   - Skip if `PROXYCON_INTEGRATION_TESTS != 1`
2. Implement test setup:
   - Load real tokens from `~/.proxycon/tokens/`
   - Start proxy server
3. Test scenarios:
   - Basic non-streaming request
   - Streaming request
   - Invalid request (verify error passthrough)
4. Test cleanup:
   - Stop proxy server
   - Don't modify token storage
5. Document how to run in README

---

## Task Group 7: Build & Release

### Task 7.1: Complete Makefile

- **Description**: Finalize Makefile with all build, test, and release targets.
- **Files to Modify**:
  - `/Users/ivan/Desktop/apps/Proxycon/Makefile`
- **Dependencies**: Task 1.1
- **Acceptance Criteria**: DEL-01, DEL-02, DEL-03
- **Complexity**: Small

**Sub-tasks**:
1. Add targets:
   - `build`: Build for current platform
   - `build-all`: Cross-compile for all platforms
   - `test`: Run unit tests
   - `test-integration`: Run integration tests
   - `clean`: Remove build artifacts
   - `install`: Install to GOPATH/bin
   - `lint`: Run golangci-lint
2. Cross-compilation targets:
   - `darwin/arm64` (macOS Apple Silicon)
   - `darwin/amd64` (macOS Intel)
   - `linux/amd64`
   - `linux/arm64`
   - `windows/amd64`
3. Set version from git tag or default

---

### Task 7.2: Create Release Configuration

- **Description**: Set up GoReleaser for automated cross-platform builds and releases.
- **Files to Create**:
  - `/Users/ivan/Desktop/apps/Proxycon/.goreleaser.yml`
- **Dependencies**: Task 7.1
- **Acceptance Criteria**: DEL-01, DEL-02, DEL-03
- **Complexity**: Small

**Sub-tasks**:
1. Configure builds:
   - Binary name: proxycon
   - Entry point: ./cmd/proxycon
   - Target platforms: darwin/arm64, darwin/amd64, linux/amd64, linux/arm64, windows/amd64
2. Configure archives:
   - Format: tar.gz (unix), zip (windows)
   - Include README and LICENSE
3. Configure checksum generation
4. Optional: Configure homebrew tap formula

---

## Task Group 8: Documentation

### Task 8.1: Create README

- **Description**: Write comprehensive setup and usage documentation.
- **Files to Create**:
  - `/Users/ivan/Desktop/apps/Proxycon/README.md`
- **Dependencies**: All implementation tasks
- **Acceptance Criteria**: DEL-04, DEL-05
- **Complexity**: Medium

**Sub-tasks**:
1. Overview section:
   - What Proxycon does
   - Why it's useful (cost savings)
   - Prerequisites (Max subscription)
2. Installation section:
   - Download binary
   - Build from source
   - Homebrew (if applicable)
3. Quick Start section:
   - `proxycon login`
   - `proxycon start`
   - Configure Factory Droid CLI
4. Factory Droid CLI Configuration:
   ```json
   {
     "provider": "anthropic",
     "apiBaseUrl": "http://127.0.0.1:8317",
     "apiKey": "proxycon",
     "model": "claude-sonnet-4-20250514"
   }
   ```
5. Configuration reference:
   - Config file location and format
   - Environment variables
   - CLI flags
6. Troubleshooting section:
   - Common errors and solutions
   - How to re-authenticate
7. Security considerations:
   - Localhost-only binding
   - Token storage permissions

---

## Task Group 9: Final Integration & Verification

### Task 9.1: End-to-End Verification

- **Description**: Manually test the complete user flow from installation to Factory Droid CLI usage.
- **Dependencies**: All previous tasks
- **Acceptance Criteria**: All FD-* criteria (FD-01, FD-02, FD-03, FD-04)
- **Complexity**: Medium

**Sub-tasks**:
1. Build release binary
2. Fresh install test:
   - Clear any existing `~/.proxycon/`
   - Run `proxycon start` (verify helpful error)
   - Run `proxycon login` (complete OAuth flow)
   - Verify tokens saved with correct permissions
3. Proxy operation test:
   - Run `proxycon start`
   - Verify listening on correct port
   - Run `proxycon status`
   - Configure Factory Droid CLI
   - Run simple prompt
   - Run streaming prompt
4. Daemon mode test:
   - Run `proxycon start --daemon`
   - Verify PID file created
   - Run `proxycon status` (verify running)
   - Run `proxycon stop`
   - Verify clean shutdown
5. Error handling test:
   - Test with expired tokens (if possible)
   - Test network disconnection recovery
6. Document any issues found

---

### Task 9.2: Security Audit

- **Description**: Verify all security requirements are met.
- **Dependencies**: All implementation tasks
- **Acceptance Criteria**: All SEC-* criteria (SEC-01 through SEC-05)
- **Complexity**: Small

**Sub-tasks**:
1. Token security:
   - Verify token file has 0600 permissions
   - Verify tokens not in any log output at any level
   - Test verbose mode doesn't leak tokens
2. Request/response security:
   - Verify bodies never logged
   - Verify Authorization header redacted in logs
3. Network security:
   - Verify server binds only to 127.0.0.1
   - Attempt connection from external IP (should fail)
   - Verify HTTPS for all upstream requests
4. OAuth security:
   - Verify state parameter used
   - Verify callback validates state
5. Document security posture

---

## Summary: Task Dependency Graph

```
Group 1: Setup
  1.1 (Project Init)
   |
   v
  1.2 (Defaults) --> 1.3 (Config Manager)

Group 2: Token
  1.2, 1.3 --> 2.1 (Token Storage) --> 2.2 (Token Refresh)

Group 3: OAuth
  1.2 --> 3.1 (Callback Server)
  3.1, 2.1 --> 3.2 (OAuth Flow)

Group 4: Proxy
  2.2 --> 4.1 (Transform)
  (none) --> 4.2 (Streaming)
  4.1, 4.2, 2.2 --> 4.3 (Handler)
  4.3 --> 4.4 (Server)

Group 5: CLI
  1.3 --> 5.1 (Root)
  5.1, 3.2 --> 5.2 (Login)
  5.1, 4.4, 2.2 --> 5.3 (Start)
  5.1 --> 5.4 (Stop)
  5.1, 2.1 --> 5.5 (Status)
  5.1-5.5 --> 5.6 (Wire Up)

Group 6: Testing
  All impl --> 6.1 (Unit Tests)
  All impl --> 6.2 (Integration Tests)

Group 7: Build
  1.1 --> 7.1 (Makefile)
  7.1 --> 7.2 (GoReleaser)

Group 8: Documentation
  All impl --> 8.1 (README)

Group 9: Verification
  All --> 9.1 (E2E Verification)
  All impl --> 9.2 (Security Audit)
```

## Recommended Implementation Order

1. **Phase 1 - Foundation** (Tasks 1.1, 1.2, 1.3)
2. **Phase 2 - Token Management** (Tasks 2.1, 2.2)
3. **Phase 3 - OAuth** (Tasks 3.1, 3.2)
4. **Phase 4 - Proxy Core** (Tasks 4.1, 4.2, 4.3, 4.4)
5. **Phase 5 - CLI** (Tasks 5.1, 5.2, 5.3, 5.4, 5.5, 5.6)
6. **Phase 6 - Quality** (Tasks 6.1, 6.2)
7. **Phase 7 - Release** (Tasks 7.1, 7.2)
8. **Phase 8 - Documentation** (Task 8.1)
9. **Phase 9 - Verification** (Tasks 9.1, 9.2)

---

## Acceptance Criteria Reference

| ID | Description | Related Tasks |
|----|-------------|---------------|
| AUTH-01 | Login opens browser | 3.2, 5.2 |
| AUTH-02 | Tokens stored in ~/.proxycon/tokens/ | 2.1, 3.2, 5.2 |
| AUTH-03 | Tokens have 0600 permissions | 2.1 |
| AUTH-04 | Failed auth shows clear error | 3.2, 5.2 |
| AUTH-05 | Re-login refreshes tokens | 3.2, 5.2 |
| AUTH-06 | Callback times out after 5 min | 3.1 |
| PROXY-01 | Server starts on port 8317 | 4.4 |
| PROXY-02 | Requests forwarded to Anthropic | 4.3 |
| PROXY-03 | x-api-key header stripped | 4.1 |
| PROXY-04 | Bearer token injected | 4.1 |
| PROXY-05 | Other headers preserved | 4.1 |
| PROXY-06 | Streaming works | 4.2 |
| PROXY-07 | Sub-10ms overhead | 4.3, 4.4 |
| PROXY-08 | Localhost only | 4.4 |
| PROXY-09 | Graceful shutdown | 4.4 |
| TOKEN-01 | Auto refresh before expiry | 2.2 |
| TOKEN-02 | 401 triggers refresh | 4.3 |
| TOKEN-03 | Refreshed tokens persisted | 2.2 |
| TOKEN-04 | Refresh failure shows error | 2.2 |
| TOKEN-05 | Proactive 80% TTL refresh | 2.2 |
| CLI-01 | start command works | 5.3 |
| CLI-02 | stop command works | 5.4 |
| CLI-03 | login command works | 5.2 |
| CLI-04 | status command works | 5.5 |
| CLI-05 | --daemon flag works | 5.3 |
| CLI-06 | --port flag works | 5.3 |
| CLI-07 | --verbose flag works | 5.3 |
| CLI-08 | Not logged in shows error | 5.3 |
| ERR-01 | 4xx passed through | 4.3 |
| ERR-02 | 5xx triggers retry | 4.3 |
| ERR-03 | Connection error triggers retry | 4.3 |
| ERR-04 | Consistent error format | 4.3 |
| ERR-05 | Max 3 retries | 4.3 |
| SEC-01 | Tokens never logged | 4.3 |
| SEC-02 | Bodies never logged | 4.3 |
| SEC-03 | Token files 0600 | 2.1 |
| SEC-04 | Localhost only | 4.4 |
| SEC-05 | HTTPS upstream | 4.3 |
| FD-01 | Factory CLI configurable | 8.1, 9.1 |
| FD-02 | Basic prompts work | 9.1 |
| FD-03 | Streaming works | 9.1 |
| FD-04 | All Max models accessible | 9.1 |
| DEL-01 | macOS binaries | 7.1, 7.2 |
| DEL-02 | Linux binaries | 7.1, 7.2 |
| DEL-03 | Windows binary | 7.1, 7.2 |
| DEL-04 | README with setup | 8.1 |
| DEL-05 | Example Factory config | 8.1 |
