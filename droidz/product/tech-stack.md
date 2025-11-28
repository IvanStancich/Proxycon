# Proxycon - Tech Stack

## Overview

Proxycon is a local-only proxy server designed for simplicity, efficiency, and minimal dependencies. The tech stack prioritizes:

1. **Single binary distribution** - No runtime dependencies
2. **Low resource usage** - Minimal memory and CPU overhead
3. **Fast startup** - Sub-second launch time
4. **Cross-platform** - macOS, Linux, Windows support

---

## Core Technology

### Language: Go

**Why Go:**
- Compiles to single static binary (no runtime needed)
- Excellent HTTP server performance
- Built-in concurrency with goroutines
- Cross-compilation for all platforms
- Strong standard library for networking
- Low memory footprint

**Version:** Go 1.22+

### Alternative Considered: Rust
- Pros: Even better performance, memory safety
- Cons: Longer development time, steeper learning curve
- Decision: Go is sufficient for this use case and faster to develop

---

## HTTP Server

### Standard Library: `net/http`

**Why built-in:**
- Zero external dependencies
- Battle-tested in production
- Streaming response support
- HTTP/1.1 and HTTP/2 support
- Connection pooling built-in

**No framework needed** - The proxy is simple enough that a framework would add unnecessary complexity.

---

## OAuth Implementation

### OAuth 2.0 Flow

**Components:**
- Local callback server on port 54545
- Browser-based authentication
- Token storage in user directory

**Libraries:**
- `golang.org/x/oauth2` - Standard OAuth2 client

**Token Storage:**
- Location: `~/.proxycon/tokens/`
- Format: JSON files with encrypted refresh tokens
- Permissions: `0600` (user-only read/write)

---

## Configuration

### Format: YAML

**Why YAML:**
- Human-readable and editable
- Comments supported
- Standard for CLI tool configuration

**Library:** `gopkg.in/yaml.v3`

**Config Location:** `~/.proxycon/config.yaml`

```yaml
# Example configuration
port: 8317
log_level: info
log_file: ~/.proxycon/logs/proxy.log
auto_refresh: true
```

---

## CLI Framework

### Library: `spf13/cobra`

**Why Cobra:**
- Industry standard for Go CLIs
- Automatic help generation
- Subcommand support
- Flag parsing
- Shell completions

**Commands:**
```
proxycon
├── start     # Start proxy server
├── stop      # Stop proxy server
├── login     # OAuth authentication
├── logout    # Clear stored tokens
├── status    # Show proxy status
└── config    # Manage configuration
```

---

## Logging

### Library: `log/slog` (Go 1.21+ standard library)

**Why slog:**
- Built into Go standard library
- Structured logging
- Multiple output formats (text, JSON)
- Level-based filtering

**Log Levels:**
- `debug` - Verbose request/response logging
- `info` - Standard operation logs
- `warn` - Token expiration warnings
- `error` - Failures and errors

---

## Future: Web UI (Phase 3)

### Frontend
- **No framework** - Vanilla HTML/CSS/JS
- **Embedded** - Go `embed` directive for single binary
- **Minimal** - Simple status dashboard, no SPA complexity

### Local Storage (Optional)
- **SQLite** via `modernc.org/sqlite` (pure Go, no CGO)
- Purpose: Request history, usage analytics
- Location: `~/.proxycon/data.db`

---

## Build & Distribution

### Build Tool: Go Modules

```bash
go build -o proxycon ./cmd/proxycon
```

### Cross-Compilation Targets

| OS | Architecture | Binary |
|----|--------------|--------|
| macOS | arm64 (Apple Silicon) | `proxycon-darwin-arm64` |
| macOS | amd64 (Intel) | `proxycon-darwin-amd64` |
| Linux | amd64 | `proxycon-linux-amd64` |
| Linux | arm64 | `proxycon-linux-arm64` |
| Windows | amd64 | `proxycon-windows-amd64.exe` |

### Release Automation
- GitHub Actions for CI/CD
- GoReleaser for multi-platform builds
- Homebrew formula for macOS installation

---

## Dependencies Summary

### Required (MVP)
| Dependency | Purpose |
|------------|---------|
| `golang.org/x/oauth2` | OAuth2 authentication |
| `gopkg.in/yaml.v3` | Configuration parsing |
| `github.com/spf13/cobra` | CLI framework |

### Optional (Future Phases)
| Dependency | Purpose | Phase |
|------------|---------|-------|
| `modernc.org/sqlite` | Local data storage | Phase 3 |

### Total Dependencies: 3 (MVP)

---

## Development Environment

### Required Tools
- Go 1.22+
- Git

### Recommended Tools
- GoReleaser (for releases)
- golangci-lint (for code quality)

### Testing
- Go standard `testing` package
- `httptest` for HTTP testing
- No external test frameworks needed

---

## Security Considerations

1. **Token Storage**: Tokens stored with `0600` permissions
2. **No Network Exposure**: Proxy binds to `localhost` only by default
3. **HTTPS Only**: All requests to Anthropic use HTTPS
4. **No Logging of Secrets**: Tokens redacted from logs
5. **Memory Safety**: Go's memory management prevents common vulnerabilities
