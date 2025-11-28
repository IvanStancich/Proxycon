We're continuing our implementation of Proxycon MVP by implementing task group number 3:

## Implement this task and its sub-tasks:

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
- @droidz/standards/backend/queries.md
- @droidz/standards/backend/migrations.md
- @droidz/standards/backend/api.md
- @droidz/standards/backend/models.md
