We're continuing our implementation of Proxycon MVP by implementing task group number 2:

## Implement this task and its sub-tasks:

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
