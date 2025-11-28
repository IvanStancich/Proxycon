We're continuing our implementation of Proxycon MVP by implementing task group number 4:

## Implement this task and its sub-tasks:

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
