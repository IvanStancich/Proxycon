# Proxycon

A lightweight local proxy server that enables Factory Droid CLI users to leverage their Anthropic Max subscription via OAuth authentication.

## Overview

### What Proxycon Does

Proxycon acts as a transparent authentication bridge between Factory Droid CLI and the Anthropic API:

- Intercepts API key-based requests from Factory Droid CLI
- Converts them to OAuth-authenticated requests using your Max subscription
- Forwards requests to Anthropic's API seamlessly
- Returns responses in native Anthropic format (including streaming)

### Why It's Useful

**Cost Savings:** If you already pay for an Anthropic Max subscription ($100-$200/month), you face duplicate costs when using Factory Droid CLI:

1. **Max subscription** - For Claude web/desktop/Claude Code access
2. **API costs** - Separate pay-per-token charges for Factory Droid CLI

Proxycon eliminates the second cost by using your existing Max subscription for Factory Droid CLI requests.

### Prerequisites

- **Anthropic Max subscription** ($100-$200/month)
- **Go 1.22+** (only if building from source)
- **Factory Droid CLI** installed and configured

## Installation

### Option 1: Download Binary (Recommended)

Download the latest release for your platform from the [Releases](https://github.com/your-repo/proxycon/releases) page:

| Platform | Architecture | Binary |
|----------|--------------|--------|
| macOS | Apple Silicon (M1/M2/M3) | `proxycon-darwin-arm64` |
| macOS | Intel | `proxycon-darwin-amd64` |
| Linux | x86_64 | `proxycon-linux-amd64` |
| Linux | ARM64 | `proxycon-linux-arm64` |
| Windows | x86_64 | `proxycon-windows-amd64.exe` |

After downloading, make the binary executable (macOS/Linux):

```bash
chmod +x proxycon-darwin-arm64
sudo mv proxycon-darwin-arm64 /usr/local/bin/proxycon
```

### Option 2: Build from Source

```bash
# Clone the repository
git clone https://github.com/your-repo/proxycon.git
cd proxycon

# Build for current platform
make build

# The binary will be in ./build/proxycon
```

### Option 3: Install to System

```bash
# Install to GOPATH/bin
make install

# Or install to /usr/local/bin (requires sudo)
make install-local
```

## Quick Start

### 1. Authenticate with Anthropic

```bash
proxycon login
```

This opens your browser to complete OAuth authentication with your Anthropic Max account. After successful login, your tokens are securely stored in `~/.proxycon/tokens/anthropic.json`.

### 2. Start the Proxy Server

```bash
proxycon start
```

The proxy server starts on `http://127.0.0.1:8317` by default.

The web dashboard is automatically available at `http://127.0.0.1:8318`.

### 3. Configure Factory Droid CLI

Edit your Factory Droid CLI configuration file (`~/.factory/config.json`):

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
- `apiBaseUrl` must point to the Proxycon proxy
- All Claude models available on your Max subscription are supported

### 4. Use Factory Droid CLI

Your Factory Droid CLI requests now go through Proxycon and use your Max subscription!

## CLI Commands Reference

### `proxycon login`

Authenticate with your Anthropic Max account using OAuth.

```bash
proxycon login
```

This command:
1. Opens your default browser to Anthropic's authorization page
2. Waits for you to complete authentication (5-minute timeout)
3. Stores tokens securely in `~/.proxycon/tokens/anthropic.json`

### `proxycon start`

Start the proxy server.

```bash
proxycon start [flags]
```

**Flags:**

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--port` | `-p` | 8317 | Port to listen on |
| `--daemon` | `-d` | false | Run as background daemon |
| `--verbose` | `-v` | false | Enable debug logging |
| `--config` | | `~/.proxycon/config.yaml` | Config file path |
| `--no-dashboard` | | false | Disable web dashboard |
| `--dashboard-port` | | 8318 | Dashboard port |

**Examples:**

```bash
# Start in foreground (default)
proxycon start

# Start on a different port
proxycon start --port 8080

# Start as background daemon
proxycon start --daemon

# Start with debug logging
proxycon start --verbose

# Start without the web dashboard
proxycon start --no-dashboard

# Start with custom dashboard port
proxycon start --dashboard-port 9000
```

**Exit Codes:**

| Code | Meaning |
|------|---------|
| 0 | Clean shutdown |
| 1 | Not logged in |
| 2 | Port already in use |
| 3 | Configuration error |
| 4 | Daemon already running |

### `proxycon stop`

Stop a running proxy server daemon.

```bash
proxycon stop
```

This command:
1. Sends a graceful shutdown signal to the daemon
2. Waits up to 5 seconds for in-flight requests to complete
3. Force kills the process if it doesn't stop gracefully
4. Removes the PID file

### `proxycon status`

Show authentication and proxy server status.

```bash
proxycon status
```

**Example Output:**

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
```

## Web Dashboard

Proxycon includes a built-in web dashboard for monitoring and management.

### Accessing the Dashboard

When you run `proxycon start`, the dashboard is automatically available at:

```
http://127.0.0.1:8318
```

### Dashboard Features

| Feature | Description |
|---------|-------------|
| **Status Cards** | View authentication status with token expiry countdown and proxy server status |
| **Activity Log** | Real-time view of all proxy requests with method, path, model, status, and latency |
| **Usage Analytics** | Charts showing requests by model and requests per hour |
| **Statistics** | Total requests, success/failure breakdown, average latency |
| **Actions** | Login, logout, refresh token directly from the dashboard |

### Dashboard Controls

- **Pause/Resume**: Stop real-time updates to examine the log
- **Clear**: Clear the activity log
- **Login**: Initiate OAuth authentication
- **Logout**: Clear stored tokens
- **Refresh Token**: Force token refresh

### Disabling the Dashboard

If you don't need the dashboard, disable it:

```bash
proxycon start --no-dashboard
```

### Changing the Dashboard Port

```bash
proxycon start --dashboard-port 9000
```

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `PROXYCON_DASHBOARD_PORT` | Dashboard port | 8318 |
| `PROXYCON_DASHBOARD_ENABLED` | Enable dashboard | true |

## Configuration

### Config File Location

`~/.proxycon/config.yaml`

### Config File Format

```yaml
# Proxycon Configuration
# All settings are optional with sensible defaults

# Server settings
server:
  # Port to listen on (1024-65535)
  port: 8317

  # Address to bind to (use 127.0.0.1 for security)
  host: "127.0.0.1"

# Logging settings
logging:
  # Log level: debug, info, warn, error
  level: "info"

  # Log format: text, json
  format: "text"

# OAuth settings
oauth:
  # Automatically refresh tokens before expiry
  auto_refresh: true

  # Token refresh threshold (percentage of TTL, 0.5-0.95)
  refresh_threshold: 0.8
```

### Environment Variables

| Variable | Config Equivalent | Default |
|----------|-------------------|---------|
| `PROXYCON_PORT` | `server.port` | 8317 |
| `PROXYCON_HOST` | `server.host` | 127.0.0.1 |
| `PROXYCON_LOG_LEVEL` | `logging.level` | info |
| `PROXYCON_LOG_FORMAT` | `logging.format` | text |
| `PROXYCON_DASHBOARD_PORT` | `dashboard.port` | 8318 |
| `PROXYCON_DASHBOARD_ENABLED` | `dashboard.enabled` | true |

### Configuration Precedence

From highest to lowest priority:

1. **Command-line flags** - `--port 8080`
2. **Environment variables** - `PROXYCON_PORT=8080`
3. **Config file** - `~/.proxycon/config.yaml`
4. **Built-in defaults**

## File Locations

| File | Location | Purpose |
|------|----------|---------|
| Config directory | `~/.proxycon/` | All Proxycon data |
| Config file | `~/.proxycon/config.yaml` | User configuration |
| Token file | `~/.proxycon/tokens/anthropic.json` | OAuth tokens |
| PID file | `~/.proxycon/proxycon.pid` | Daemon process ID |

## Troubleshooting

### "Not logged in" error

```
Error: Not logged in. Please run 'proxycon login' first.
```

**Solution:** Run `proxycon login` to authenticate with your Anthropic account.

### Port already in use

```
Error: Port 8317 is already in use.
```

**Solutions:**

1. Use a different port: `proxycon start --port 8080`
2. Stop the existing process using the port
3. If a Proxycon daemon is running, stop it: `proxycon stop`

### Token expired

If you see "Token expired" in `proxycon status`, the token will be automatically refreshed on the next request. If automatic refresh fails:

**Solution:** Run `proxycon login` again to re-authenticate.

### Authentication timeout

```
Error: Authentication timed out. Please try again and complete the login within 5 minutes.
```

**Solution:** Run `proxycon login` again and complete the browser authentication within 5 minutes.

### Browser doesn't open

If the browser doesn't open automatically during login:

1. Check the terminal output for a URL
2. Copy and paste the URL into your browser manually
3. Complete the authentication

### Connection refused from Factory Droid CLI

Ensure:

1. Proxycon is running: `proxycon status`
2. The port matches your Factory Droid CLI config
3. Factory Droid CLI is configured to use `http://127.0.0.1:8317` (or your custom port)

## Security Considerations

### Localhost-Only Binding

Proxycon binds only to `127.0.0.1` (localhost) by default. This means:

- Only applications on your local machine can access the proxy
- No network exposure to other devices
- No firewall configuration required

**Warning:** Do not change the `host` setting to `0.0.0.0` unless you understand the security implications.

### Token Storage Permissions

Token files are created with `0600` permissions (owner read/write only):

```bash
ls -la ~/.proxycon/tokens/
# -rw------- 1 user user 256 Nov 28 12:00 anthropic.json
```

### Security Practices

- Tokens are never logged, even at debug level
- Request and response bodies are never logged
- All requests to Anthropic API use HTTPS with full TLS verification
- PID files are stored in user directory with restricted permissions

## Development

### Building from Source

```bash
# Clone the repository
git clone https://github.com/your-repo/proxycon.git
cd proxycon

# Download dependencies
make deps

# Build for current platform
make build

# Build for all platforms
make build-all
```

### Running Tests

```bash
# Run unit tests
make test

# Run tests with coverage
make test-coverage

# Run short tests only
make test-short
```

### Running Integration Tests

Integration tests require valid OAuth tokens and network access:

```bash
# First, login to get tokens
./build/proxycon login

# Run integration tests
make test-integration
```

### Code Quality

```bash
# Format code
make fmt

# Run go vet
make vet

# Run linter (requires golangci-lint)
make lint

# Run all checks
make check
```

### Available Make Targets

```bash
make help
```

**Build Targets:**
- `make build` - Build for current platform
- `make build-all` - Cross-compile for all platforms
- `make build-darwin-arm64` - Build for macOS Apple Silicon
- `make build-darwin-amd64` - Build for macOS Intel
- `make build-linux-amd64` - Build for Linux x86_64
- `make build-linux-arm64` - Build for Linux ARM64
- `make build-windows-amd64` - Build for Windows x86_64

**Test Targets:**
- `make test` - Run unit tests
- `make test-unit` - Run unit tests
- `make test-short` - Run tests in short mode
- `make test-integration` - Run integration tests
- `make test-coverage` - Run tests with coverage report

**Other Targets:**
- `make clean` - Remove build artifacts
- `make install` - Install to GOPATH/bin
- `make install-local` - Install to /usr/local/bin
- `make deps` - Download dependencies
- `make version` - Show version information

## Architecture

```
+------------------+     +------------------+     +------------------+
|                  |     |                  |     |                  |
|  Factory Droid   |---->|    Proxycon      |---->|   Anthropic API  |
|      CLI         |     |  Proxy (8317)    |     |                  |
|                  |<----|                  |<----|                  |
+------------------+     +--------+---------+     +------------------+
                                 |
+------------------+             |
|                  |             |
|   Web Browser    |<---> Dashboard (8318)
|                  |             |
+------------------+             v
                    +------------------+
                    |  ~/.proxycon/    |
                    |  - tokens/       |
                    |  - config.yaml   |
                    +------------------+
```

### Request Flow

1. Factory Droid CLI sends request to Proxycon with `x-api-key` header
2. Proxycon removes `x-api-key` header
3. Proxycon adds `Authorization: Bearer {oauth_token}` header
4. Proxycon forwards request to Anthropic API
5. Anthropic API responds
6. Proxycon forwards response to Factory Droid CLI

### Token Refresh

- Tokens are automatically refreshed when 80% of TTL has elapsed
- If a 401 response is received, tokens are refreshed and the request is retried
- Refreshed tokens are persisted immediately

## License

[Add your license here]

## Contributing

[Add contribution guidelines here]
