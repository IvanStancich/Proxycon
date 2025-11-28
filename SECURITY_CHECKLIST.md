# Proxycon Security Checklist

This document outlines all security measures implemented in Proxycon and provides instructions for verifying each measure.

## Security Requirements Overview

| ID | Requirement | Status | Test File |
|----|-------------|--------|-----------|
| SEC-01 | Tokens never logged | Implemented | `test/security/security_test.go` |
| SEC-02 | Request/response bodies never logged | Implemented | `test/security/security_test.go` |
| SEC-03 | Token files have 0600 permissions | Implemented | `test/security/security_test.go` |
| SEC-04 | Server binds to localhost only | Implemented | `test/security/security_test.go` |
| SEC-05 | All upstream requests use HTTPS | Implemented | `test/security/security_test.go` |

---

## SEC-01: Tokens Never Logged

### Implementation

**Files:**
- `internal/proxy/handler.go` - Request handler logging
- `internal/token/refresh.go` - Token refresh operations
- `internal/oauth/oauth.go` - OAuth authentication flow

**Measures:**
1. All logging statements use structured logging with explicit field names
2. Token values are never passed to logging functions
3. Error messages use generic descriptions without token content
4. Verbose/debug mode logs metadata only, not token values

### Verification

**Automated:**
```bash
go test ./test/security/... -run TestSEC01 -v
```

**Manual:**
1. Enable verbose mode: `proxycon start -v`
2. Make several API requests through the proxy
3. Search logs for token patterns:
   ```bash
   # Check for OAuth access tokens
   grep -E "sk-ant-oat01-" ~/.proxycon/logs/* 2>/dev/null || echo "No logs found"

   # Check for refresh tokens
   grep -E "sk-ant-ort01-" ~/.proxycon/logs/* 2>/dev/null || echo "No logs found"

   # Check for API keys
   grep -E "sk-ant-api" ~/.proxycon/logs/* 2>/dev/null || echo "No logs found"
   ```
4. Verify no token patterns appear in output

---

## SEC-02: Request/Response Bodies Never Logged

### Implementation

**Files:**
- `internal/proxy/handler.go` - ServeHTTP method
- `internal/proxy/streaming.go` - SSE streaming handler

**Measures:**
1. Request bodies are read for processing only, never logged
2. Response bodies are streamed/copied without logging content
3. Only metadata (content-length, content-type) is logged
4. Authorization headers are redacted in debug logs

### Verification

**Automated:**
```bash
go test ./test/security/... -run TestSEC02 -v
```

**Manual:**
1. Enable verbose logging
2. Send a request with sensitive content:
   ```bash
   curl -X POST http://localhost:8317/v1/messages \
     -H "Content-Type: application/json" \
     -H "x-api-key: test" \
     -d '{"model":"claude-sonnet-4-20250514","messages":[{"role":"user","content":"SECRET: my-password-123"}]}'
   ```
3. Check logs do not contain "SECRET" or "my-password-123"
4. Verify Authorization header shows as "[REDACTED]" in logs

---

## SEC-03: Token Files Have 0600 Permissions

### Implementation

**Files:**
- `internal/config/defaults.go` - `TokenFilePermissions = 0600`
- `internal/token/storage.go` - `SaveToken()` method

**Measures:**
1. Token files are created with 0600 permissions (owner read/write only)
2. Config directory is created with 0700 permissions
3. Permissions are set atomically with file creation
4. Token refreshes preserve secure permissions

### Verification

**Automated:**
```bash
go test ./test/security/... -run TestSEC03 -v
```

**Manual:**
```bash
# Check token file permissions
ls -la ~/.proxycon/tokens/anthropic.json

# Expected output:
# -rw-------  1 user  group  xxx  date  anthropic.json

# Verify permissions numerically
stat -f '%A' ~/.proxycon/tokens/anthropic.json  # macOS
stat -c '%a' ~/.proxycon/tokens/anthropic.json  # Linux

# Expected: 600

# Check directory permissions
ls -la ~/.proxycon/

# Expected: drwx------ (700) for .proxycon directory
```

---

## SEC-04: Server Binds to Localhost Only

### Implementation

**Files:**
- `internal/config/defaults.go` - `DefaultHost = "127.0.0.1"`
- `internal/proxy/server.go` - Server binding logic

**Measures:**
1. Default host is hardcoded to "127.0.0.1"
2. Server warns if configured to bind to non-localhost
3. No external network exposure possible with defaults

### Verification

**Automated:**
```bash
go test ./test/security/... -run TestSEC04 -v
```

**Manual:**
```bash
# Start the server
proxycon start

# Check listening address
lsof -i :8317 | grep LISTEN

# Expected: Shows binding to 127.0.0.1:8317 only

# Alternative using netstat
netstat -an | grep 8317

# Expected: tcp4  0  0  127.0.0.1.8317  *.*  LISTEN

# Attempt external connection (should fail)
# From another machine:
curl http://<your-ip>:8317/health

# Expected: Connection refused or timeout
```

---

## SEC-05: All Upstream Requests Use HTTPS

### Implementation

**Files:**
- `internal/config/defaults.go` - `AnthropicAPIBaseURL = "https://api.anthropic.com"`
- `internal/config/defaults.go` - OAuth URLs use HTTPS
- `internal/proxy/handler.go` - Request forwarding

**Measures:**
1. Anthropic API base URL uses HTTPS
2. OAuth authorization URL uses HTTPS
3. OAuth token URL uses HTTPS
4. TLS certificate verification is enabled (default Go behavior)

### Verification

**Automated:**
```bash
go test ./test/security/... -run TestSEC05 -v
```

**Manual:**
```bash
# Verify constants in source code
grep -E "https://" internal/config/defaults.go

# Expected output:
# AnthropicAPIBaseURL = "https://api.anthropic.com"
# OAuthAuthorizationURL = "https://claude.ai/oauth/authorize"
# OAuthTokenURL = "https://console.anthropic.com/api/oauth/token"

# Verify no HTTP URLs (should be empty)
grep -E "http://" internal/config/defaults.go | grep -v "localhost" | grep -v "//"

# Monitor network traffic (requires root)
sudo tcpdump -i any port 80 and host api.anthropic.com

# Expected: No traffic on port 80
```

---

## OAuth Security Measures

### State Parameter (CSRF Protection)

**Implementation:**
- `internal/oauth/oauth.go` - `generateState()` function
- `internal/oauth/callback.go` - State validation

**Measures:**
1. State parameter is 32 bytes of cryptographic random data
2. State is encoded as URL-safe base64
3. Callback validates state before accepting code

**Verification:**
```bash
go test ./test/security/... -run TestOAuthSecurity -v
```

### Callback Validation

**Implementation:**
- `internal/oauth/callback.go` - `handleCallback()` method

**Measures:**
1. Only accepts GET requests
2. Validates state parameter matches expected value
3. Returns error for missing or mismatched state
4. Callback server shuts down after receiving response

---

## Process Security

### PID File Security

**Implementation:**
- `internal/cli/start.go` - PID file creation

**Measures:**
1. PID file created with 0600 permissions
2. Stored in user's config directory
3. Cleaned up on graceful shutdown

### Signal Handling

**Implementation:**
- `internal/proxy/server.go` - `RunWithSignals()` method

**Measures:**
1. Handles SIGTERM and SIGINT for graceful shutdown
2. Completes in-flight requests before shutdown
3. 5-second timeout for graceful shutdown

---

## Running All Security Tests

```bash
# Run all security tests
go test ./test/security/... -v

# Run with race detection
go test ./test/security/... -v -race

# Run specific security requirement
go test ./test/security/... -v -run SEC01  # Token logging
go test ./test/security/... -v -run SEC02  # Body logging
go test ./test/security/... -v -run SEC03  # File permissions
go test ./test/security/... -v -run SEC04  # Localhost binding
go test ./test/security/... -v -run SEC05  # HTTPS upstream
```

---

## Security Audit Checklist

Before release, verify:

- [ ] All SEC-* tests pass
- [ ] Token file permissions are 0600
- [ ] Config directory permissions are 0700
- [ ] No tokens appear in any log output
- [ ] Server binds only to 127.0.0.1
- [ ] All upstream URLs use HTTPS
- [ ] OAuth state parameter is validated
- [ ] No hardcoded secrets in source code
- [ ] TLS verification is enabled

---

## Reporting Security Issues

If you discover a security vulnerability in Proxycon, please report it responsibly:

1. **Do not** create a public GitHub issue
2. Email the security concern to the maintainers
3. Include steps to reproduce the vulnerability
4. Allow reasonable time for a fix before disclosure

---

## Security Design Principles

Proxycon follows these security principles:

1. **Defense in Depth**: Multiple layers of protection
2. **Least Privilege**: Minimal permissions required
3. **Fail Secure**: Errors result in denied access
4. **Local-First**: All data stays on user's machine
5. **Transparency**: Open source for security review

---

## Version History

| Version | Date | Changes |
|---------|------|---------|
| 1.0.0 | 2025-11-28 | Initial security documentation |
