We're continuing our implementation of Proxycon MVP by implementing task group number 1:

## Implement this task and its sub-tasks:

## Task Group 1: Project Setup & Infrastructure

### Task 1.1: Initialize Go Module and Project Structure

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

### Task 1.2: Create Configuration Defaults Module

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

### Task 1.3: Implement Configuration Manager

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

## Understand the context

Read @droidz/specs/2025-11-28-proxycon-mvp/spec.md to understand the context for this spec and where the current task fits into it.

## Perform the implementation

After reading the spec, implement all tasks in this group. Mark each task and sub-task as complete in @droidz/specs/2025-11-28-proxycon-mvp/tasks.md when done.

## User Standards & Preferences Compliance

IMPORTANT: Ensure that your implementation work is ALIGNED and DOES NOT CONFLICT with the user's preferences and standards as detailed in the following files:

- @droidz/standards/global/coding-style.md
- @droidz/standards/global/conventions.md
- @droidz/standards/global/validation.md
- @droidz/standards/global/commenting.md
- @droidz/standards/global/tech-stack.md
- @droidz/standards/global/error-handling.md
