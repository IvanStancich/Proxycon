We're continuing our implementation of Proxycon MVP by implementing task group number 5:

## Implement this task and its sub-tasks:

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
