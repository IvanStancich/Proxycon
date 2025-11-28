# Proxycon MVP - Technical Specification

**Version:** 1.0
**Date:** 2025-11-28
**Status:** Draft

---

## Table of Contents

1. [Overview](#1-overview)
2. [Technical Architecture](#2-technical-architecture)
3. [Component Specifications](#3-component-specifications)
4. [Data Flow](#4-data-flow)
5. [API and Interface Specifications](#5-api-and-interface-specifications)
6. [Error Handling](#6-error-handling)
7. [Security Considerations](#7-security-considerations)
8. [Testing Strategy](#8-testing-strategy)
9. [File Structure](#9-file-structure)
10. [Configuration Schema](#10-configuration-schema)
11. [Acceptance Criteria](#11-acceptance-criteria)

---

## 1. Overview

### 1.1 Problem Statement

Factory Droid CLI is a powerful AI coding assistant that requires Anthropic API keys with pay-per-token pricing. Users who already pay for Anthropic Max subscription ($100-$200/month) face duplicate costs:

1. **Max subscription**: For Claude web/desktop/Claude Code access
2. **API costs**: Separate pay-per-token charges for Factory Droid CLI usage

This creates unnecessary expense and friction for developers seeking to maximize value from their existing subscriptions.

### 1.2 Solution

Proxycon is a lightweight local proxy server that acts as a transparent authentication bridge:

- Intercepts API key-based requests from Factory Droid CLI
- Converts them to OAuth-authenticated requests using the Max subscription
- Forwards requests to Anthropic's API seamlessly
- Returns responses in native Anthropic format

### 1.3 Target Users

**Primary Persona: Power Developer**

- Has Anthropic Max subscription ($100-$200/month)
- Uses Factory Droid CLI for AI-assisted coding
- Comfortable with local CLI tools and basic configuration
- Values efficiency and cost optimization

### 1.4 Core Principles

| Principle | Description |
|-----------|-------------|
| Simple | Minimal configuration, just works |
| Efficient | Sub-10ms proxy overhead on requests |
| Local-first | All data stays on user's machine |
| Transparent | Native Anthropic format pass-through |

### 1.5 Success Metrics

- Zero additional API costs when using Factory Droid CLI
- Sub-10ms proxy overhead on requests
- Automatic OAuth token refresh (no manual re-authentication)
- Works with all Claude models available on Max subscription

### 1.6 MVP Scope

**In Scope:**
- OAuth authentication flow
- Proxy server with streaming support
- Basic CLI commands (start, stop, login, status)
- Factory Droid CLI integration documentation

**Out of Scope (Future Phases):**
- Multi-user support
- Cloud deployment
- Request caching/history
- Web UI dashboard
- Non-Anthropic provider support
- Auto-start on system boot (Phase 2)
- Request logging to file (Phase 2)
- Health monitoring endpoints (Phase 2)
- Multiple account support (Phase 2)

---

## 2. Technical Architecture

### 2.1 High-Level Architecture

```
+------------------+     +------------------+     +------------------+
|                  |     |                  |     |                  |
|  Factory Droid   |---->|    Proxycon      |---->|   Anthropic API  |
|      CLI         |     |   (localhost)    |     |                  |
|                  |<----|                  |<----|                  |
+------------------+     +------------------+     +------------------+
                              |
                              v
                    +------------------+
                    |  ~/.proxycon/    |
                    |  - tokens/       |
                    |  - config.yaml   |
                    +------------------+
```

### 2.2 Tech Stack

| Component | Technology | Rationale |
|-----------|------------|-----------|
| Language | Go 1.22+ | Single binary, excellent HTTP performance, cross-platform |
| HTTP Server | net/http | Zero dependencies, battle-tested, streaming support |
| CLI Framework | spf13/cobra | Industry standard, auto-generated help, subcommands |
| OAuth | golang.org/x/oauth2 | Standard OAuth2 client with auto-refresh |
| Configuration | gopkg.in/yaml.v3 | Human-readable, comments supported |
| Logging | log/slog | Standard library, structured logging |

### 2.3 Component Overview

```
+------------------------------------------------------------------+
|                          Proxycon Binary                          |
+------------------------------------------------------------------+
|                                                                   |
|  +----------------+  +----------------+  +--------------------+   |
|  |                |  |                |  |                    |   |
|  |   CLI Layer    |  |  OAuth Module  |  |   Proxy Server     |   |
|  |   (Cobra)      |  |                |  |                    |   |
|  +----------------+  +----------------+  +--------------------+   |
|         |                   |                     |               |
|         v                   v                     v               |
|  +----------------+  +----------------+  +--------------------+   |
|  |                |  |                |  |                    |   |
|  | Config Manager |  | Token Storage  |  |  Request Handler   |   |
|  |                |  |                |  |                    |   |
|  +----------------+  +----------------+  +--------------------+   |
|                                                                   |
+------------------------------------------------------------------+
```

### 2.4 Dependencies

**Required (MVP):**

| Dependency | Purpose | Version |
|------------|---------|---------|
| golang.org/x/oauth2 | OAuth2 authentication | latest |
| gopkg.in/yaml.v3 | Configuration parsing | v3 |
| github.com/spf13/cobra | CLI framework | latest |

**Total Dependencies:** 3

---

## 3. Component Specifications

### 3.1 OAuth Authentication Module

#### 3.1.1 Overview

Handles browser-based OAuth2 authentication with Anthropic using Claude Code's OAuth flow.

#### 3.1.2 OAuth Configuration

| Parameter | Value |
|-----------|-------|
| Authorization URL | `https://claude.ai/oauth/authorize` |
| Token Exchange URL | `https://console.anthropic.com/api/oauth/token` |
| Token Refresh URL | `https://console.anthropic.com/api/oauth/token` |
| Client ID | `9d1c250a-e61b-44d9-88ed-5944d1962f5e` |
| Callback Port | 54545 |
| Callback Path | `/oauth/callback` |
| Scopes | `user:inference user:profile` |

#### 3.1.3 Token Structure

```yaml
access_token: "sk-ant-oat01-..."   # Expires after 8 hours
refresh_token: "sk-ant-ort01-..."  # Indefinite validity
expires_in: 28800                  # 8 hours in seconds
token_type: "Bearer"
scope: "user:inference user:profile"
```

#### 3.1.4 Token Storage

- **Location:** `~/.proxycon/tokens/anthropic.json`
- **Permissions:** `0600` (owner read/write only)
- **Format:** JSON

```json
{
  "access_token": "sk-ant-oat01-...",
  "refresh_token": "sk-ant-ort01-...",
  "token_type": "Bearer",
  "expiry": "2025-11-28T18:00:00Z"
}
```

#### 3.1.5 Token Refresh Strategy

| Strategy | Condition | Action |
|----------|-----------|--------|
| Proactive | 80% of TTL elapsed (~6.4 hours) | Background refresh |
| Lazy | 401 response from API | Immediate refresh, retry request |
| Persist | Token refreshed | Save new tokens immediately |

#### 3.1.6 Login Flow

```
User runs: proxycon login
        |
        v
+-------------------+
| Start local       |
| callback server   |
| on port 54545     |
+-------------------+
        |
        v
+-------------------+
| Open browser to   |
| authorization URL |
+-------------------+
        |
        v
+-------------------+
| User logs in to   |
| Anthropic         |
| (browser)         |
+-------------------+
        |
        v
+-------------------+
| Receive callback  |
| with auth code    |
+-------------------+
        |
        v
+-------------------+
| Exchange code for |
| access + refresh  |
| tokens            |
+-------------------+
        |
        v
+-------------------+
| Store tokens in   |
| ~/.proxycon/      |
| tokens/           |
+-------------------+
        |
        v
+-------------------+
| Display success   |
| message           |
+-------------------+
```

### 3.2 Proxy Server Component

#### 3.2.1 Overview

HTTP proxy server that intercepts requests, transforms authentication, and forwards to Anthropic API.

#### 3.2.2 Server Configuration

| Parameter | Default | Description |
|-----------|---------|-------------|
| Port | 8317 | Listening port |
| Host | 127.0.0.1 | Bind address (localhost only) |
| Read Timeout | 30s | Max time to read request |
| Write Timeout | 0 | No timeout (streaming) |
| Idle Timeout | 120s | Keep-alive timeout |

#### 3.2.3 Supported Endpoints

The proxy forwards requests to Anthropic API endpoints:

| Local Endpoint | Upstream Endpoint |
|----------------|-------------------|
| `POST /v1/messages` | `https://api.anthropic.com/v1/messages` |
| `POST /v1/complete` | `https://api.anthropic.com/v1/complete` |
| `*` (any path) | `https://api.anthropic.com{path}` |

#### 3.2.4 Request Transformation

**Incoming Request (from Factory Droid CLI):**
```http
POST /v1/messages HTTP/1.1
Host: localhost:8317
x-api-key: sk-ant-api03-fake-key
anthropic-version: 2023-06-01
Content-Type: application/json

{"model": "claude-sonnet-4-20250514", "messages": [...]}
```

**Outgoing Request (to Anthropic API):**
```http
POST /v1/messages HTTP/1.1
Host: api.anthropic.com
Authorization: Bearer sk-ant-oat01-real-oauth-token
anthropic-version: 2023-06-01
Content-Type: application/json

{"model": "claude-sonnet-4-20250514", "messages": [...]}
```

#### 3.2.5 Header Transformation Rules

| Action | Header | Description |
|--------|--------|-------------|
| Remove | `x-api-key` | Strip API key authentication |
| Remove | `Authorization` (if API key format) | Strip any existing auth |
| Add | `Authorization: Bearer {oauth_token}` | Inject OAuth token |
| Preserve | All other headers | Pass through unchanged |

#### 3.2.6 Streaming Support

The proxy must support Server-Sent Events (SSE) for streaming responses:

1. Detect streaming request via `"stream": true` in request body
2. Set appropriate response headers for SSE
3. Forward chunks as they arrive from upstream
4. Maintain connection until upstream closes

```
Client <--[chunk]--> Proxy <--[chunk]--> Anthropic API
         (SSE)               (SSE)
```

#### 3.2.7 Lifecycle Management

**Foreground Mode (Default):**
- Logs to stdout/stderr
- Ctrl+C to stop
- Blocks terminal

**Daemon Mode (`--daemon` flag):**
- Detaches from terminal
- PID file at `~/.proxycon/proxycon.pid`
- Logs to stderr (or file if configured)

**Graceful Shutdown:**
- Handle SIGTERM, SIGINT signals
- Complete in-flight requests (5s timeout)
- Close connections cleanly
- Remove PID file (daemon mode)

### 3.3 CLI Component

#### 3.3.1 Command Structure

```
proxycon
├── start     Start the proxy server
├── stop      Stop the proxy server
├── login     Authenticate with Anthropic
├── status    Show proxy and auth status
└── version   Show version information
```

#### 3.3.2 Command: `proxycon start`

**Purpose:** Start the proxy server

**Usage:**
```bash
proxycon start [flags]
```

**Flags:**
| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--port` | `-p` | 8317 | Port to listen on |
| `--daemon` | `-d` | false | Run in background |
| `--verbose` | `-v` | false | Enable debug logging |

**Behavior:**
1. Check if logged in (tokens exist and valid)
2. If not logged in, exit with error directing to `proxycon login`
3. Check if another instance is running (port in use or PID file exists)
4. Start HTTP server on configured port
5. Log startup message with listening address

**Exit Codes:**
| Code | Meaning |
|------|---------|
| 0 | Clean shutdown |
| 1 | Not logged in |
| 2 | Port already in use |
| 3 | Configuration error |

#### 3.3.3 Command: `proxycon stop`

**Purpose:** Stop a running proxy server

**Usage:**
```bash
proxycon stop
```

**Behavior:**
1. Read PID from `~/.proxycon/proxycon.pid`
2. If PID file not found, check if server is running on default port
3. Send SIGTERM to process
4. Wait up to 5 seconds for graceful shutdown
5. If still running, send SIGKILL
6. Remove PID file

**Exit Codes:**
| Code | Meaning |
|------|---------|
| 0 | Successfully stopped |
| 1 | Server not running |

#### 3.3.4 Command: `proxycon login`

**Purpose:** Authenticate with Anthropic via OAuth

**Usage:**
```bash
proxycon login
```

**Behavior:**
1. Start local callback server on port 54545
2. Generate authorization URL with state parameter
3. Open browser to authorization URL
4. Wait for OAuth callback (timeout: 5 minutes)
5. Exchange authorization code for tokens
6. Store tokens in `~/.proxycon/tokens/anthropic.json`
7. Create config file if not exists
8. Display success message

**Output (Success):**
```
Opening browser for authentication...
Waiting for authorization...
Successfully authenticated!
Tokens saved to ~/.proxycon/tokens/anthropic.json
You can now run: proxycon start
```

**Output (Failure):**
```
Error: Authentication failed: {reason}
Please try again with: proxycon login
```

#### 3.3.5 Command: `proxycon status`

**Purpose:** Display proxy and authentication status

**Usage:**
```bash
proxycon status
```

**Output Format:**
```
Proxycon Status
===============

Authentication:
  Status: Authenticated
  Token Expires: 2025-11-28 18:00:00 (5h 32m remaining)

Proxy Server:
  Status: Running
  Address: http://127.0.0.1:8317
  PID: 12345
  Uptime: 2h 15m 30s

Configuration:
  Config File: ~/.proxycon/config.yaml
  Log Level: info
```

**Status Values:**
| Component | Possible Values |
|-----------|-----------------|
| Authentication | Authenticated, Expired, Not logged in |
| Proxy Server | Running, Stopped |

---

## 4. Data Flow

### 4.1 Request Flow Diagram

```
+------------------+
|  Factory Droid   |
|      CLI         |
+--------+---------+
         |
         | 1. POST /v1/messages
         |    x-api-key: sk-ant-...
         v
+------------------+
|                  |
|    Proxycon      |
|    Proxy Server  |
|                  |
+--------+---------+
         |
         | 2. Validate request format
         |
         | 3. Load OAuth token from storage
         |
         | 4. Check token expiry
         |    - If expired: refresh token
         |    - If near expiry: background refresh
         |
         | 5. Transform request:
         |    - Remove x-api-key header
         |    - Add Authorization: Bearer {token}
         |
         v
+------------------+
|                  |
|   Anthropic API  |
|                  |
+--------+---------+
         |
         | 6. Process request
         |
         v
+------------------+
|                  |
|    Response      |
|    (streaming    |
|    or complete)  |
|                  |
+--------+---------+
         |
         | 7. Forward response to client
         |    (preserve format, stream if applicable)
         |
         v
+------------------+
|  Factory Droid   |
|      CLI         |
+------------------+
```

### 4.2 Token Refresh Flow

```
+------------------+
| Proxy receives   |
| API request      |
+--------+---------+
         |
         v
+------------------+
| Load token from  |
| ~/.proxycon/     |
| tokens/          |
+--------+---------+
         |
         v
+------------------+     Yes    +------------------+
| Token expired    +----------->| Refresh token    |
| or near expiry?  |            | using refresh_   |
| (>80% TTL)       |            | token            |
+--------+---------+            +--------+---------+
         |                               |
         | No                            |
         |                               v
         |                      +------------------+
         |                      | Store new tokens |
         |                      | immediately      |
         |                      +--------+---------+
         |                               |
         v                               v
+------------------+            +------------------+
| Use current      |<-----------+ Use refreshed    |
| access_token     |            | access_token     |
+--------+---------+            +------------------+
         |
         v
+------------------+
| Forward request  |
| to Anthropic API |
+------------------+
```

### 4.3 Streaming Response Flow

```
Client                  Proxycon                  Anthropic API
   |                        |                           |
   |  POST /v1/messages     |                           |
   |  "stream": true        |                           |
   |----------------------->|                           |
   |                        |  POST /v1/messages        |
   |                        |  Authorization: Bearer    |
   |                        |-------------------------->|
   |                        |                           |
   |                        |  HTTP 200 OK              |
   |  HTTP 200 OK           |  Content-Type: text/      |
   |  Content-Type: text/   |    event-stream           |
   |    event-stream        |<--------------------------|
   |<-----------------------|                           |
   |                        |                           |
   |                        |  data: {"type":           |
   |  data: {"type":        |    "content_block_start"} |
   |    "content_block...   |<--------------------------|
   |<-----------------------|                           |
   |                        |                           |
   |  data: {"type":        |  data: {"type":           |
   |    "content_block...   |    "content_block_delta"} |
   |<-----------------------|<--------------------------|
   |                        |                           |
   |  ... (more chunks) ... |  ... (more chunks) ...    |
   |                        |                           |
   |  data: {"type":        |  data: {"type":           |
   |    "message_stop"}     |    "message_stop"}        |
   |<-----------------------|<--------------------------|
   |                        |                           |
```

---

## 5. API and Interface Specifications

### 5.1 Proxy API (Local)

The proxy exposes the same API as Anthropic but on localhost. Any request format accepted by Anthropic API is passed through.

#### 5.1.1 Base URL

```
http://127.0.0.1:8317
```

#### 5.1.2 Example: Messages API

**Request:**
```http
POST /v1/messages HTTP/1.1
Host: 127.0.0.1:8317
Content-Type: application/json
x-api-key: anything
anthropic-version: 2023-06-01

{
  "model": "claude-sonnet-4-20250514",
  "max_tokens": 1024,
  "messages": [
    {"role": "user", "content": "Hello, Claude!"}
  ]
}
```

**Response:**
```http
HTTP/1.1 200 OK
Content-Type: application/json

{
  "id": "msg_...",
  "type": "message",
  "role": "assistant",
  "content": [
    {
      "type": "text",
      "text": "Hello! How can I help you today?"
    }
  ],
  "model": "claude-sonnet-4-20250514",
  "stop_reason": "end_turn",
  "usage": {
    "input_tokens": 12,
    "output_tokens": 10
  }
}
```

### 5.2 Configuration File Format

**Location:** `~/.proxycon/config.yaml`

```yaml
# Proxycon Configuration
# Generated automatically on first login

# Server settings
server:
  port: 8317          # Port to listen on (1024-65535)
  host: "127.0.0.1"   # Bind address (use 127.0.0.1 for security)

# Logging settings
logging:
  level: "info"       # debug, info, warn, error
  format: "text"      # text, json

# OAuth settings (advanced)
oauth:
  auto_refresh: true  # Automatically refresh tokens before expiry
```

### 5.3 Factory Droid CLI Configuration

**Location:** `~/.factory/config.json`

```json
{
  "provider": "anthropic",
  "apiBaseUrl": "http://127.0.0.1:8317",
  "apiKey": "proxycon",
  "model": "claude-sonnet-4-20250514"
}
```

**Notes:**
- `apiKey` can be any non-empty string (Proxycon ignores it)
- `apiBaseUrl` must point to Proxycon proxy
- All Claude models available on Max subscription are supported

---

## 6. Error Handling

### 6.1 Error Handling Strategy

| Error Type | Proxy Action | Client Receives |
|------------|--------------|-----------------|
| 400 Bad Request | Pass through | Original 400 response |
| 401 Unauthorized | Auto-refresh token, retry once | Original response if retry fails |
| 403 Forbidden | Pass through | Original 403 response |
| 429 Rate Limited | Pass through | Original 429 with Retry-After |
| 500 Server Error | Retry with backoff (max 3) | 502 if all retries fail |
| 502/503/504 | Retry with backoff (max 3) | 502 if all retries fail |
| Connection Error | Retry with backoff (max 3) | 502 Bad Gateway |
| Token Refresh Failed | N/A | 401 with descriptive message |

### 6.2 Retry Configuration

| Parameter | Value |
|-----------|-------|
| Max Retries | 3 |
| Initial Delay | 1 second |
| Backoff Multiplier | 2x |
| Max Delay | 4 seconds |
| Retry Sequence | 1s, 2s, 4s |

### 6.3 Error Response Format

Proxycon-specific errors are returned in a consistent format:

```json
{
  "error": {
    "type": "proxy_error",
    "message": "Failed to connect to upstream API after 3 retries",
    "code": "upstream_unavailable"
  }
}
```

### 6.4 Error Codes

| Code | HTTP Status | Description |
|------|-------------|-------------|
| `not_authenticated` | 401 | No valid OAuth tokens found |
| `token_refresh_failed` | 401 | Failed to refresh expired token |
| `upstream_unavailable` | 502 | Cannot reach Anthropic API |
| `upstream_timeout` | 504 | Anthropic API request timed out |
| `internal_error` | 500 | Unexpected proxy error |

### 6.5 First-Run Error Handling

When user runs `proxycon start` without logging in:

```
$ proxycon start
Error: Not logged in

Run 'proxycon login' first to authenticate with your Anthropic account.

Quick start:
  1. proxycon login    # Authenticate with Anthropic
  2. proxycon start    # Start the proxy server
```

---

## 7. Security Considerations

### 7.1 Local-Only Access

| Measure | Implementation |
|---------|----------------|
| Bind Address | `127.0.0.1` only (never `0.0.0.0`) |
| Network Exposure | No external network access |
| Firewall | Not required (localhost only) |

### 7.2 Token Security

| Measure | Implementation |
|---------|----------------|
| File Permissions | `0600` (owner read/write only) |
| Storage Location | `~/.proxycon/tokens/` (user directory) |
| Memory | Tokens loaded on-demand, not cached indefinitely |
| Logging | Tokens never logged, even at debug level |

### 7.3 Request/Response Security

| Measure | Implementation |
|---------|----------------|
| Body Logging | Never log request/response bodies |
| Header Redaction | Redact Authorization header in logs |
| HTTPS Upstream | All requests to Anthropic use HTTPS |
| TLS Verification | Full TLS certificate verification |

### 7.4 Process Security

| Measure | Implementation |
|---------|----------------|
| PID File | Stored in user directory with 0600 permissions |
| No Elevated Privileges | Runs as regular user |
| Signal Handling | Graceful shutdown on SIGTERM/SIGINT |

### 7.5 OAuth Security

| Measure | Implementation |
|---------|----------------|
| State Parameter | Random state for CSRF protection |
| PKCE | Use PKCE if supported by Anthropic |
| Callback Validation | Validate callback origin |
| Short-lived Callback | Callback server closes after auth |

### 7.6 Security Threats and Mitigations

| Threat | Mitigation |
|--------|------------|
| Token theft from disk | File permissions 0600, user-only access |
| Token interception on network | Localhost only, no network exposure |
| Malicious client on same machine | Accept any API key format (no validation needed) |
| Callback hijacking | State parameter validation, short callback window |

---

## 8. Testing Strategy

### 8.1 Testing Principles

Following project standards:
- Test only core user flows
- Test behavior, not implementation
- Mock external dependencies
- Keep tests fast

### 8.2 Unit Tests

**Tool:** Go's built-in `testing` package with `httptest`

**Coverage Areas:**

| Component | Test Focus |
|-----------|------------|
| Request Handler | Header transformation, streaming |
| Token Manager | Load, save, refresh logic |
| Config Manager | Parsing, defaults, precedence |
| CLI Commands | Argument parsing, exit codes |

**Example: Mock Anthropic API**

```go
func TestProxyHandler_TransformsHeaders(t *testing.T) {
    // Create mock upstream server
    upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Verify Authorization header is set
        if r.Header.Get("Authorization") == "" {
            t.Error("Expected Authorization header")
        }
        // Verify x-api-key is removed
        if r.Header.Get("x-api-key") != "" {
            t.Error("x-api-key should be removed")
        }
        w.WriteHeader(http.StatusOK)
    }))
    defer upstream.Close()

    // Test proxy with mock upstream
    // ...
}
```

### 8.3 Integration Tests

**Trigger:** Environment variable `PROXYCON_INTEGRATION_TESTS=1`

**Requirements:**
- Valid OAuth tokens in `~/.proxycon/tokens/`
- Network access to Anthropic API

**Test Scenarios:**

| Scenario | Validation |
|----------|------------|
| Basic Request | Successful response from API |
| Streaming | Events received correctly |
| Token Refresh | Automatic refresh works |
| Error Handling | 4xx/5xx handled correctly |

### 8.4 Manual Testing Checklist

**OAuth Flow:**
- [ ] `proxycon login` opens browser
- [ ] Successful authentication stores tokens
- [ ] Failed authentication shows error message
- [ ] Re-login refreshes tokens

**Proxy Server:**
- [ ] `proxycon start` starts server on configured port
- [ ] Requests forwarded correctly to Anthropic
- [ ] Streaming responses work
- [ ] `proxycon stop` stops server cleanly

**Factory Droid CLI Integration:**
- [ ] Configure Factory Droid CLI with Proxycon
- [ ] Run a simple prompt
- [ ] Run a long streaming response
- [ ] Use different Claude models

### 8.5 Test File Structure

```
proxycon/
├── internal/
│   ├── oauth/
│   │   └── oauth_test.go
│   ├── proxy/
│   │   └── proxy_test.go
│   ├── config/
│   │   └── config_test.go
│   └── token/
│       └── token_test.go
├── cmd/
│   └── proxycon/
│       └── main_test.go
└── test/
    └── integration/
        └── integration_test.go
```

---

## 9. File Structure

### 9.1 Project Structure

```
proxycon/
├── cmd/
│   └── proxycon/
│       └── main.go              # Entry point
├── internal/
│   ├── oauth/
│   │   ├── oauth.go             # OAuth flow implementation
│   │   ├── callback.go          # Callback server
│   │   └── oauth_test.go
│   ├── proxy/
│   │   ├── server.go            # HTTP proxy server
│   │   ├── handler.go           # Request handler
│   │   ├── transform.go         # Header transformation
│   │   ├── streaming.go         # SSE streaming support
│   │   └── proxy_test.go
│   ├── token/
│   │   ├── storage.go           # Token persistence
│   │   ├── refresh.go           # Token refresh logic
│   │   └── token_test.go
│   ├── config/
│   │   ├── config.go            # Configuration management
│   │   ├── defaults.go          # Default values
│   │   └── config_test.go
│   └── cli/
│       ├── root.go              # Root command
│       ├── start.go             # Start command
│       ├── stop.go              # Stop command
│       ├── login.go             # Login command
│       └── status.go            # Status command
├── go.mod
├── go.sum
├── Makefile                     # Build automation
├── README.md                    # Setup documentation
└── .goreleaser.yml              # Release automation
```

### 9.2 User Directory Structure

```
~/.proxycon/
├── config.yaml                  # User configuration
├── tokens/
│   └── anthropic.json           # OAuth tokens (0600 permissions)
├── proxycon.pid                 # PID file (daemon mode only)
└── logs/                        # Future: log files
    └── proxy.log
```

---

## 10. Configuration Schema

### 10.1 Configuration File

**Location:** `~/.proxycon/config.yaml`

```yaml
# Proxycon Configuration
# All settings are optional with sensible defaults

# Server settings
server:
  # Port to listen on
  # Type: integer
  # Range: 1024-65535
  # Default: 8317
  port: 8317

  # Address to bind to
  # Type: string
  # Default: "127.0.0.1"
  # WARNING: Do not change unless you understand security implications
  host: "127.0.0.1"

# Logging settings
logging:
  # Log level
  # Type: string
  # Values: debug, info, warn, error
  # Default: info
  level: "info"

  # Log format
  # Type: string
  # Values: text, json
  # Default: text
  format: "text"

# OAuth settings
oauth:
  # Automatically refresh tokens before expiry
  # Type: boolean
  # Default: true
  auto_refresh: true

  # Token refresh threshold (percentage of TTL)
  # Type: float
  # Range: 0.5-0.95
  # Default: 0.8
  refresh_threshold: 0.8
```

### 10.2 Environment Variables

| Variable | Config Equivalent | Default |
|----------|-------------------|---------|
| `PROXYCON_PORT` | `server.port` | 8317 |
| `PROXYCON_HOST` | `server.host` | 127.0.0.1 |
| `PROXYCON_LOG_LEVEL` | `logging.level` | info |
| `PROXYCON_LOG_FORMAT` | `logging.format` | text |

### 10.3 Configuration Precedence

From highest to lowest priority:

1. **Command-line flags:** `--port 8080`
2. **Environment variables:** `PROXYCON_PORT=8080`
3. **Config file:** `~/.proxycon/config.yaml`
4. **Built-in defaults**

### 10.4 Default Values

| Setting | Default Value |
|---------|---------------|
| Port | 8317 |
| Host | 127.0.0.1 |
| Log Level | info |
| Log Format | text |
| Auto Refresh | true |
| Refresh Threshold | 0.8 (80%) |

---

## 11. Acceptance Criteria

### 11.1 OAuth Authentication

| ID | Criterion | Priority |
|----|-----------|----------|
| AUTH-01 | `proxycon login` opens browser to Anthropic authorization page | Must |
| AUTH-02 | Successful authentication stores tokens in `~/.proxycon/tokens/` | Must |
| AUTH-03 | Tokens are stored with 0600 permissions | Must |
| AUTH-04 | Failed authentication displays clear error message | Must |
| AUTH-05 | Login can be repeated to refresh tokens | Must |
| AUTH-06 | Callback server times out after 5 minutes | Should |

### 11.2 Proxy Server

| ID | Criterion | Priority |
|----|-----------|----------|
| PROXY-01 | Server starts on configured port (default 8317) | Must |
| PROXY-02 | Requests to any path are forwarded to Anthropic API | Must |
| PROXY-03 | `x-api-key` header is stripped from requests | Must |
| PROXY-04 | `Authorization: Bearer` header is added with OAuth token | Must |
| PROXY-05 | All other headers are preserved | Must |
| PROXY-06 | Streaming responses (SSE) work correctly | Must |
| PROXY-07 | Proxy overhead is less than 10ms per request | Should |
| PROXY-08 | Server binds only to localhost (127.0.0.1) | Must |
| PROXY-09 | Graceful shutdown on SIGTERM/SIGINT | Must |

### 11.3 Token Management

| ID | Criterion | Priority |
|----|-----------|----------|
| TOKEN-01 | Tokens are automatically refreshed before expiry | Must |
| TOKEN-02 | 401 responses trigger token refresh and retry | Must |
| TOKEN-03 | Refreshed tokens are persisted immediately | Must |
| TOKEN-04 | Token refresh failure shows clear error | Must |
| TOKEN-05 | Proactive refresh at 80% of TTL | Should |

### 11.4 CLI Commands

| ID | Criterion | Priority |
|----|-----------|----------|
| CLI-01 | `proxycon start` starts proxy server | Must |
| CLI-02 | `proxycon stop` stops running proxy server | Must |
| CLI-03 | `proxycon login` initiates OAuth flow | Must |
| CLI-04 | `proxycon status` shows auth and proxy status | Must |
| CLI-05 | `--daemon` flag runs server in background | Should |
| CLI-06 | `--port` flag overrides configured port | Should |
| CLI-07 | `--verbose` flag enables debug logging | Should |
| CLI-08 | Starting without login shows helpful error | Must |

### 11.5 Error Handling

| ID | Criterion | Priority |
|----|-----------|----------|
| ERR-01 | 4xx errors are passed through to client | Must |
| ERR-02 | 5xx errors trigger retry with backoff | Must |
| ERR-03 | Connection errors trigger retry with backoff | Must |
| ERR-04 | Proxy errors use consistent JSON format | Should |
| ERR-05 | Max 3 retries before giving up | Must |

### 11.6 Security

| ID | Criterion | Priority |
|----|-----------|----------|
| SEC-01 | Tokens are never logged | Must |
| SEC-02 | Request/response bodies are never logged | Must |
| SEC-03 | Token files have 0600 permissions | Must |
| SEC-04 | Server binds to localhost only | Must |
| SEC-05 | All upstream requests use HTTPS | Must |

### 11.7 Factory Droid CLI Integration

| ID | Criterion | Priority |
|----|-----------|----------|
| FD-01 | Factory Droid CLI can be configured to use Proxycon | Must |
| FD-02 | Basic prompts work correctly | Must |
| FD-03 | Streaming responses work correctly | Must |
| FD-04 | All Max subscription models are accessible | Must |

### 11.8 Deliverables

| ID | Criterion | Priority |
|----|-----------|----------|
| DEL-01 | Single binary executable for macOS (arm64, amd64) | Must |
| DEL-02 | Single binary executable for Linux (amd64, arm64) | Must |
| DEL-03 | Single binary executable for Windows (amd64) | Should |
| DEL-04 | README with setup instructions | Must |
| DEL-05 | Example Factory Droid CLI configuration | Must |

---

## Appendix A: Glossary

| Term | Definition |
|------|------------|
| Factory Droid CLI | AI coding assistant CLI that requires Anthropic API access |
| Max Subscription | Anthropic's premium subscription ($100-$200/month) |
| OAuth | Open Authorization protocol for delegated access |
| Proxy | Intermediary server that forwards requests |
| SSE | Server-Sent Events for streaming responses |
| TTL | Time-To-Live, duration until expiry |

## Appendix B: References

- [Anthropic API Documentation](https://docs.anthropic.com/)
- [OAuth 2.0 Specification](https://oauth.net/2/)
- [Go net/http Package](https://pkg.go.dev/net/http)
- [spf13/cobra CLI Framework](https://github.com/spf13/cobra)
- [golang.org/x/oauth2](https://pkg.go.dev/golang.org/x/oauth2)

## Appendix C: Version History

| Version | Date | Author | Changes |
|---------|------|--------|---------|
| 1.0 | 2025-11-28 | Proxycon Team | Initial specification |
