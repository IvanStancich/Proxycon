# Tasks List for Proxycon Web UI Dashboard

This document outlines the implementation tasks for the Proxycon Web UI Dashboard - a browser-based dashboard for monitoring and managing the Proxycon proxy server.

---

## Task Group 1: Infrastructure & Data Layer [COMPLETED]

### Task 1.1: Create Activity Event Types [COMPLETED]

- **Description**: Define the activity event data structures for capturing proxy request/response metadata.
- **Files to Create**:
  - `/Users/ivan/Desktop/apps/Proxycon/internal/activity/event.go`
- **Dependencies**: None
- **Acceptance Criteria**: Event types match spec definition
- **Complexity**: Small

**Sub-tasks**:
1. Define `ActivityEvent` struct with fields:
   - ID (string, unique)
   - Timestamp (time.Time)
   - Type (string: "request", "response", "error")
   - Method (string)
   - Path (string)
   - Model (string, optional)
   - Status (int, optional)
   - Latency (int64 in ms, optional)
   - Streaming (bool)
   - Error (string, optional)
2. Add JSON tags for serialization
3. Create `NewActivityEvent()` constructor with auto-generated ID
4. Create helper functions for event creation

---

### Task 1.2: Implement Ring Buffer [COMPLETED]

- **Description**: Create a thread-safe ring buffer for storing activity events with a max capacity of 1000.
- **Files to Create**:
  - `/Users/ivan/Desktop/apps/Proxycon/internal/activity/ringbuffer.go`
  - `/Users/ivan/Desktop/apps/Proxycon/internal/activity/ringbuffer_test.go`
- **Dependencies**: Task 1.1
- **Acceptance Criteria**: LOG-06 (limits to 1000 events)
- **Complexity**: Medium

**Sub-tasks**:
1. Implement generic `RingBuffer[T]` struct:
   - Fixed-size slice
   - Head/tail indices
   - Count tracking
2. Implement methods:
   - `Push(item T)` - add item, overwrite oldest if full
   - `GetAll() []T` - return all items in order
   - `GetLast(n int) []T` - return last n items
   - `Clear()` - reset buffer
   - `Len() int` - return current count
3. Add `sync.RWMutex` for thread safety
4. Write unit tests for:
   - Basic push/get operations
   - Overflow behavior
   - Concurrent access

---

### Task 1.3: Create In-Memory Store [COMPLETED]

- **Description**: Implement the central store for activity events and statistics.
- **Files to Create**:
  - `/Users/ivan/Desktop/apps/Proxycon/internal/dashboard/store.go`
  - `/Users/ivan/Desktop/apps/Proxycon/internal/dashboard/store_test.go`
- **Dependencies**: Task 1.1, Task 1.2
- **Acceptance Criteria**: STATS-01, STATS-02, STATS-05
- **Complexity**: Medium

**Sub-tasks**:
1. Define `Stats` struct:
   - TotalRequests (int64)
   - SuccessfulRequests (int64)
   - FailedRequests (int64)
   - StreamingRequests (int64)
   - TotalLatencyMs (int64)
   - RequestsByModel (map[string]int64)
   - RequestsByHour ([24]int64)
2. Define `Store` struct:
   - events (*RingBuffer[ActivityEvent])
   - stats (*Stats)
   - startTime (time.Time)
   - mu (sync.RWMutex)
3. Implement methods:
   - `NewStore() *Store`
   - `AddEvent(event ActivityEvent)`
   - `GetEvents(limit int) []ActivityEvent`
   - `GetStats() Stats`
   - `GetUptime() time.Duration`
   - `Clear()`
4. Write unit tests for thread safety and stats calculation

---

### Task 1.4: Implement Activity Collector [COMPLETED]

- **Description**: Create the collector that receives events from the proxy handler and stores them.
- **Files to Create**:
  - `/Users/ivan/Desktop/apps/Proxycon/internal/dashboard/collector.go`
- **Dependencies**: Task 1.3
- **Acceptance Criteria**: LOG-01, LOG-02, LOG-03
- **Complexity**: Small

**Sub-tasks**:
1. Define `Collector` struct:
   - store (*Store)
   - subscribers ([]chan ActivityEvent)
   - mu (sync.RWMutex)
2. Implement methods:
   - `NewCollector(store *Store) *Collector`
   - `RecordRequest(method, path, model string, streaming bool) string` - returns event ID
   - `RecordResponse(eventID string, status int, latencyMs int64)`
   - `RecordError(eventID string, errorMsg string)`
   - `Subscribe() chan ActivityEvent` - for SSE
   - `Unsubscribe(ch chan ActivityEvent)`
3. Emit events to subscribers when recording

---

## Task Group 2: Dashboard Server [COMPLETED]

### Task 2.1: Create Dashboard Server [COMPLETED]

- **Description**: Implement the HTTP server for the dashboard on port 8318.
- **Files to Create**:
  - `/Users/ivan/Desktop/apps/Proxycon/internal/dashboard/server.go`
- **Dependencies**: Task 1.3
- **Acceptance Criteria**: DASH-01, DASH-02
- **Complexity**: Medium

**Sub-tasks**:
1. Define `Server` struct:
   - httpServer (*http.Server)
   - store (*Store)
   - collector (*Collector)
   - config (port, host)
   - logger (*slog.Logger)
2. Implement `NewServer(store, collector, config) *Server`
3. Implement `Start(ctx context.Context) error`:
   - Bind to 127.0.0.1:{port}
   - Register routes
   - Start listening
4. Implement `Shutdown(ctx context.Context) error`
5. Implement route registration (delegates to handlers)

---

### Task 2.2: Implement API Handlers [COMPLETED]

- **Description**: Create HTTP handlers for all dashboard API endpoints.
- **Files to Create**:
  - `/Users/ivan/Desktop/apps/Proxycon/internal/dashboard/handlers.go`
  - `/Users/ivan/Desktop/apps/Proxycon/internal/dashboard/handlers_test.go`
- **Dependencies**: Task 2.1, Task 1.3
- **Acceptance Criteria**: STATUS-01, STATUS-02, STATUS-03, STATUS-04
- **Complexity**: Medium

**Sub-tasks**:
1. Implement `handleStatus(w, r)`:
   - Load token from storage
   - Check expiry
   - Get proxy status
   - Return JSON response
2. Implement `handleActivity(w, r)`:
   - Parse limit query param
   - Get events from store
   - Return JSON response
3. Implement `handleStats(w, r)`:
   - Get stats from store
   - Calculate averages
   - Return JSON response
4. Implement `handleConfig(w, r)`:
   - GET: return current config
   - POST: update allowed fields
5. Implement `handleLogin(w, r)`:
   - Trigger OAuth flow
   - Return success/error
6. Implement `handleLogout(w, r)`:
   - Delete tokens
   - Return success/error
7. Implement `handleRefresh(w, r)`:
   - Force token refresh
   - Return new expiry
8. Write unit tests with httptest

---

### Task 2.3: Implement SSE Broadcasting [COMPLETED]

- **Description**: Create Server-Sent Events endpoint for real-time dashboard updates.
- **Files to Create**:
  - `/Users/ivan/Desktop/apps/Proxycon/internal/dashboard/sse.go`
- **Dependencies**: Task 2.1, Task 1.4
- **Acceptance Criteria**: LOG-01
- **Complexity**: Medium

**Sub-tasks**:
1. Implement `handleEvents(w, r)`:
   - Set SSE headers (Content-Type: text/event-stream)
   - Subscribe to collector
   - Send initial data
   - Loop sending events as they arrive
   - Send heartbeat every 30s
   - Clean up on disconnect
2. Define SSE message format:
   - `event: {type}\ndata: {json}\n\n`
3. Implement `Broadcaster` struct for managing connections:
   - Track active connections
   - Broadcast to all
   - Handle disconnections
4. Add stats broadcasting every 10 seconds

---

## Task Group 3: Frontend [COMPLETED]

### Task 3.1: Create HTML Dashboard Template [COMPLETED]

- **Description**: Create the main HTML page for the dashboard.
- **Files to Create**:
  - `/Users/ivan/Desktop/apps/Proxycon/web/static/index.html`
- **Dependencies**: None
- **Acceptance Criteria**: Dashboard UI structure
- **Complexity**: Medium

**Sub-tasks**:
1. Create HTML structure:
   - Header with title and action buttons
   - Status cards section (auth + proxy)
   - Activity log section with controls
   - Charts section (2 side-by-side)
   - Statistics bar
2. Add Chart.js from CDN
3. Add placeholder elements with IDs for JS targeting
4. Include CSS and JS file references
5. Add meta tags and favicon

---

### Task 3.2: Create CSS Styles [COMPLETED]

- **Description**: Implement the dashboard styling.
- **Files to Create**:
  - `/Users/ivan/Desktop/apps/Proxycon/web/static/style.css`
- **Dependencies**: Task 3.1
- **Acceptance Criteria**: Clean, functional UI
- **Complexity**: Medium

**Sub-tasks**:
1. Define color variables:
   - Primary: #4F46E5
   - Success: #10B981
   - Error: #EF4444
   - Warning: #F59E0B
   - Background: #F9FAFB
2. Style components:
   - Header bar
   - Status cards with badges
   - Activity log table
   - Chart containers
   - Statistics bar
   - Buttons (primary, secondary, danger)
3. Add status badge styles:
   - .badge-success (green)
   - .badge-error (red)
   - .badge-warning (yellow)
4. Style activity log rows with status colors
5. Use system font stack

---

### Task 3.3: Create JavaScript Application [COMPLETED]

- **Description**: Implement the dashboard JavaScript logic.
- **Files to Create**:
  - `/Users/ivan/Desktop/apps/Proxycon/web/static/main.js`
- **Dependencies**: Task 3.1, Task 3.2
- **Acceptance Criteria**: LOG-04, LOG-05, STATS-03, STATS-04, ACT-01, ACT-02, ACT-03
- **Complexity**: Large

**Sub-tasks**:
1. Create `ProxyconDashboard` object with state management
2. Implement API methods:
   - `api.getStatus()`
   - `api.getActivity(limit)`
   - `api.getStats()`
   - `api.login()`
   - `api.logout()`
   - `api.refresh()`
3. Implement SSE connection:
   - Connect to /api/events
   - Handle activity events
   - Handle stats events
   - Handle heartbeat
   - Auto-reconnect on disconnect
4. Implement render methods:
   - `render.status(data)` - update status cards
   - `render.activity(events)` - update log table
   - `render.stats(data)` - update stats bar
5. Implement charts:
   - Initialize Chart.js instances
   - `render.modelChart(data)` - pie chart
   - `render.hourlyChart(data)` - line chart
6. Implement UI controls:
   - Pause/Resume button
   - Clear log button
   - Login/Logout buttons
   - Refresh token button
7. Add event listeners and initialization

---

### Task 3.4: Set Up Go Embed [COMPLETED]

- **Description**: Configure Go embed directive to include static files in binary.
- **Files to Create**:
  - `/Users/ivan/Desktop/apps/Proxycon/web/embed.go`
- **Dependencies**: Task 3.1, Task 3.2, Task 3.3
- **Acceptance Criteria**: DASH-04
- **Complexity**: Small

**Sub-tasks**:
1. Create embed.go with:
   ```go
   package web

   import "embed"

   //go:embed static/*
   var StaticFiles embed.FS
   ```
2. Update dashboard server to serve embedded files
3. Configure proper MIME types
4. Verify files are embedded in binary

---

## Task Group 4: Integration [COMPLETED]

### Task 4.1: Update Config Defaults [COMPLETED]

- **Description**: Add dashboard configuration constants to the config package.
- **Files to Modify**:
  - `/Users/ivan/Desktop/apps/Proxycon/internal/config/defaults.go`
  - `/Users/ivan/Desktop/apps/Proxycon/internal/config/config.go`
- **Dependencies**: None
- **Acceptance Criteria**: Dashboard configuration available
- **Complexity**: Small

**Sub-tasks**:
1. Add constants to defaults.go:
   - `DefaultDashboardPort = 8318`
   - `DefaultDashboardEnabled = true`
2. Add to Config struct:
   - Dashboard.Port
   - Dashboard.Enabled
3. Add environment variable support:
   - `PROXYCON_DASHBOARD_PORT`
   - `PROXYCON_DASHBOARD_ENABLED`
4. Update config file parsing

---

### Task 4.2: Integrate Activity Collection with Proxy [COMPLETED]

- **Description**: Modify proxy handler to emit activity events to the collector.
- **Files to Modify**:
  - `/Users/ivan/Desktop/apps/Proxycon/internal/proxy/handler.go`
- **Dependencies**: Task 1.4
- **Acceptance Criteria**: LOG-02, LOG-03
- **Complexity**: Small

**Sub-tasks**:
1. Add Collector field to Handler struct
2. Add `WithCollector(collector)` option
3. In `ServeHTTP`:
   - Call `collector.RecordRequest()` at start
   - Call `collector.RecordResponse()` after upstream response
   - Call `collector.RecordError()` on errors
4. Extract model from request body (if available)
5. Calculate latency using time.Since

---

### Task 4.3: Update Start Command [COMPLETED]

- **Description**: Modify the start command to also start the dashboard server.
- **Files to Modify**:
  - `/Users/ivan/Desktop/apps/Proxycon/internal/cli/start.go`
  - `/Users/ivan/Desktop/apps/Proxycon/internal/cli/root.go`
- **Dependencies**: Task 2.1, Task 4.1
- **Acceptance Criteria**: DASH-03
- **Complexity**: Medium

**Sub-tasks**:
1. Add flags to start command:
   - `--no-dashboard` (bool, default false)
   - `--dashboard-port` (int, default 8318)
2. In start command Run:
   - Create Store
   - Create Collector
   - Pass Collector to proxy Handler
   - If dashboard enabled:
     - Create Dashboard Server
     - Start in goroutine
   - Handle shutdown for both servers
3. Update startup messages to show dashboard URL
4. Handle dashboard port conflicts

---

## Task Group 5: Testing & Verification [COMPLETED]

### Task 5.1: Create Dashboard Unit Tests [COMPLETED]

- **Description**: Ensure all dashboard components have unit tests.
- **Files to Create/Verify**:
  - `/Users/ivan/Desktop/apps/Proxycon/internal/dashboard/dashboard_test.go`
  - `/Users/ivan/Desktop/apps/Proxycon/internal/activity/activity_test.go`
- **Dependencies**: All implementation tasks
- **Acceptance Criteria**: Test coverage for core functionality
- **Complexity**: Medium

**Sub-tasks**:
1. Test Store operations:
   - Event storage and retrieval
   - Stats calculation
   - Thread safety
2. Test Ring Buffer:
   - Push/Get operations
   - Overflow handling
3. Test API handlers:
   - Response format
   - Error handling
4. Test SSE broadcasting:
   - Connection management
   - Event delivery

---

### Task 5.2: Manual Testing & Verification [COMPLETED]

- **Description**: Manually verify the dashboard works end-to-end.
- **Dependencies**: All implementation tasks
- **Acceptance Criteria**: All DASH-*, STATUS-*, LOG-*, STATS-*, ACT-*, SEC-* criteria
- **Complexity**: Medium

**Sub-tasks**:
1. Build and run proxycon with dashboard
2. Open browser to http://127.0.0.1:8318
3. Verify:
   - [ ] Status cards display correctly
   - [ ] Activity log updates in real-time
   - [ ] Charts render and update
   - [ ] Statistics are accurate
   - [ ] Login button works
   - [ ] Refresh button works
   - [ ] Pause/Resume works
   - [ ] Dashboard only accessible on localhost
4. Test with actual Factory Droid CLI requests
5. Document any issues found

---

## Summary: Task Dependency Graph

```
Group 1: Data Layer
  1.1 (Event Types)
   |
   v
  1.2 (Ring Buffer) --> 1.3 (Store) --> 1.4 (Collector)

Group 2: Server
  1.3, 1.4 --> 2.1 (Dashboard Server)
  2.1 --> 2.2 (API Handlers)
  2.1, 1.4 --> 2.3 (SSE Broadcasting)

Group 3: Frontend
  (none) --> 3.1 (HTML)
  3.1 --> 3.2 (CSS)
  3.1, 3.2 --> 3.3 (JavaScript)
  3.1, 3.2, 3.3 --> 3.4 (Go Embed)

Group 4: Integration
  (none) --> 4.1 (Config)
  1.4 --> 4.2 (Proxy Integration)
  2.1, 4.1 --> 4.3 (CLI Integration)

Group 5: Testing
  All --> 5.1 (Unit Tests)
  All --> 5.2 (Manual Verification)
```

## Recommended Implementation Order

1. **Phase 1 - Data Layer** (Tasks 1.1, 1.2, 1.3, 1.4)
2. **Phase 2 - Dashboard Server** (Tasks 2.1, 2.2, 2.3)
3. **Phase 3 - Frontend** (Tasks 3.1, 3.2, 3.3, 3.4)
4. **Phase 4 - Integration** (Tasks 4.1, 4.2, 4.3)
5. **Phase 5 - Testing** (Tasks 5.1, 5.2)

---

## Acceptance Criteria Reference

| ID | Description | Related Tasks |
|----|-------------|---------------|
| DASH-01 | Dashboard starts on port 8318 | 2.1 |
| DASH-02 | Dashboard binds to localhost only | 2.1 |
| DASH-03 | Dashboard can be disabled with --no-dashboard | 4.3 |
| DASH-04 | Dashboard embedded in single binary | 3.4 |
| STATUS-01 | Shows authentication status | 2.2 |
| STATUS-02 | Shows token expiry countdown | 2.2, 3.3 |
| STATUS-03 | Shows proxy server status | 2.2 |
| STATUS-04 | Shows proxy uptime | 2.2, 3.3 |
| LOG-01 | Real-time updates via SSE | 2.3, 3.3 |
| LOG-02 | Shows request method, path, model | 4.2, 3.3 |
| LOG-03 | Shows response status and latency | 4.2, 3.3 |
| LOG-04 | Color coding by status | 3.3 |
| LOG-05 | Pause/resume functionality | 3.3 |
| LOG-06 | Limits to 1000 events | 1.2 |
| STATS-01 | Shows total request count | 1.3, 3.3 |
| STATS-02 | Shows success/failure breakdown | 1.3, 3.3 |
| STATS-03 | Shows requests by model | 1.3, 3.3 |
| STATS-04 | Shows requests per hour chart | 1.3, 3.3 |
| STATS-05 | Shows average latency | 1.3, 3.3 |
| ACT-01 | Login button triggers OAuth flow | 2.2, 3.3 |
| ACT-02 | Logout button clears tokens | 2.2, 3.3 |
| ACT-03 | Refresh button forces token refresh | 2.2, 3.3 |
| SEC-01 | Dashboard localhost-only | 2.1 |
| SEC-02 | No token values displayed | 2.2, 3.3 |
| SEC-03 | No request bodies logged | 1.4, 4.2 |
