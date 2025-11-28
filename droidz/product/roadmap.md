# Proxycon - Product Roadmap

## Phase 1: MVP (Core Proxy)

**Goal**: Working proxy that enables Factory Droid CLI to use Anthropic Max subscription

### Features

- [ ] **OAuth Authentication Flow**
  - Browser-based login to Anthropic
  - OAuth token storage in secure local directory
  - Automatic token refresh before expiration

- [ ] **Proxy Server**
  - HTTP server on configurable port (default: 8317)
  - Accept requests in Anthropic API format
  - Strip API key headers, inject OAuth Bearer token
  - Forward to Anthropic API endpoints
  - Stream responses back to client

- [ ] **Factory Droid CLI Integration**
  - Configuration guide for `~/.factory/config.json`
  - Support for Claude Opus 4.5, Sonnet 4, and other Max-available models
  - Native Anthropic format pass-through (no translation)

- [ ] **Basic CLI**
  - `proxycon start` - Start the proxy server
  - `proxycon login` - Initiate OAuth flow
  - `proxycon status` - Check proxy and auth status
  - `proxycon stop` - Stop the proxy server

### Deliverables
- Single binary executable
- README with setup instructions
- Example Factory CLI configuration

---

## Phase 2: Enhanced Experience (v1.0)

**Goal**: Improved reliability, observability, and ease of use

### Features

- [ ] **Auto-start on System Boot**
  - LaunchAgent (macOS) / systemd (Linux) configuration
  - Automatic startup with user login
  - Graceful shutdown handling

- [ ] **Request Logging** (Optional)
  - Log requests to local file
  - Configurable log levels (off/minimal/verbose)
  - Log rotation to prevent disk bloat

- [ ] **Health Monitoring**
  - `/health` endpoint for status checks
  - Token expiration warnings
  - Connection status to Anthropic API

- [ ] **Configuration File**
  - YAML/JSON config file support
  - Port configuration
  - Log settings
  - Model allowlist/blocklist

- [ ] **Multiple Account Support**
  - Store tokens for multiple Anthropic accounts
  - Switch between accounts via CLI flag

### Deliverables
- Updated binary with new features
- Config file templates
- Service installation scripts

---

## Phase 3: Optional UI & Analytics (Future)

**Goal**: Visual interface and usage insights for power users

### Features

- [ ] **Simple Web UI**
  - Local web dashboard (localhost only)
  - View proxy status and connection health
  - See recent request history
  - Manual token refresh button

- [ ] **Usage Analytics**
  - Track requests per model
  - Estimate token usage
  - Daily/weekly usage summaries
  - Export usage data

- [ ] **Request History**
  - Store recent requests locally
  - Search/filter by model, timestamp
  - Replay requests for debugging

- [ ] **Notifications**
  - Desktop notifications for auth issues
  - Warning when approaching usage limits
  - Token refresh reminders

### Deliverables
- Web UI bundle (served by proxy)
- SQLite for local storage
- Notification integrations

---

## Future Considerations

These items are not planned but could be explored based on user demand:

- **Claude Code Integration**: Direct integration with Claude Code CLI
- **Request Caching**: Cache identical requests to reduce API calls
- **Rate Limiting**: Local rate limiting to stay within subscription limits
- **Multi-provider Support**: Extend to other AI providers (OpenAI, etc.)
- **Team Features**: Shared proxy for small teams (with proper auth)

---

## Release Timeline

| Phase | Status | Description |
|-------|--------|-------------|
| MVP | Planned | Core proxy functionality |
| v1.0 | Future | Enhanced experience |
| v2.0 | Future | Optional UI & analytics |

*Note: No specific dates - development is feature-driven, not deadline-driven.*
