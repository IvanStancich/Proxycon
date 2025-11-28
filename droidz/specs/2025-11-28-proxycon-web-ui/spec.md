# Proxycon Web UI Dashboard - Technical Specification

**Version:** 1.0
**Date:** 2025-11-28
**Status:** Draft
**Depends On:** Proxycon MVP (2025-11-28-proxycon-mvp)

---

## Table of Contents

1. [Overview](#1-overview)
2. [Technical Architecture](#2-technical-architecture)
3. [Component Specifications](#3-component-specifications)
4. [Data Flow](#4-data-flow)
5. [API Specifications](#5-api-specifications)
6. [Frontend Specifications](#6-frontend-specifications)
7. [Security Considerations](#7-security-considerations)
8. [Testing Strategy](#8-testing-strategy)
9. [File Structure](#9-file-structure)
10. [Acceptance Criteria](#10-acceptance-criteria)

---

## 1. Overview

### 1.1 Purpose

Add a browser-based dashboard to Proxycon that provides visual monitoring, real-time activity logs, usage analytics, and settings management. The dashboard runs alongside the proxy server and is accessible via a web browser at `http://127.0.0.1:8318`.

### 1.2 Goals

| Goal | Description |
|------|-------------|
| Visibility | Monitor proxy and authentication status at a glance |
| Observability | Real-time view of request activity and logs |
| Analytics | Track usage patterns and token consumption |
| Management | Configure settings and manage authentication |

### 1.3 Non-Goals (Out of Scope)

- Mobile responsive design (desktop-first for MVP)
- Dark mode toggle
- Multi-user authentication
- Remote access over network
- Historical data beyond current session

### 1.4 Dependencies

- Proxycon MVP must be fully implemented
- No additional Go dependencies required (uses standard library)
- Frontend: Vanilla HTML/CSS/JS with embedded Chart.js CDN

---

## 2. Technical Architecture

### 2.1 High-Level Architecture

```
+------------------+     +------------------+     +------------------+
|                  |     |                  |     |                  |
|   Web Browser    |---->|   Dashboard      |     |   Proxy Server   |
|   (localhost)    |     |   Server         |     |   (port 8317)    |
|                  |<----|   (port 8318)    |     |                  |
+------------------+     +--------+---------+     +--------+---------+
                                 |                         |
                                 |   Event Bus            |
                                 +----------+--------------+
                                            |
                                            v
                                 +------------------+
                                 |   Activity       |
                                 |   Collector      |
                                 +------------------+
                                            |
                                            v
                                 +------------------+
                                 |   In-Memory      |
                                 |   Store          |
                                 +------------------+
```

### 2.2 Tech Stack

| Component | Technology | Rationale |
|-----------|------------|-----------|
| Backend | Go net/http | Consistent with proxy, no new dependencies |
| Frontend | Vanilla HTML/CSS/JS | Minimal complexity, embeddable |
| Real-time | Server-Sent Events (SSE) | Already used for proxy streaming |
| Charts | Chart.js (CDN) | Lightweight, no build step |
| Storage | In-memory | Simple, no persistence needed |
| Embedding | Go embed directive | Single binary distribution |

### 2.3 Component Overview

```
+------------------------------------------------------------------+
|                       Proxycon Binary                             |
+------------------------------------------------------------------+
|                                                                   |
|  +--------------------+     +---------------------------+         |
|  |                    |     |                           |         |
|  |   Proxy Server     |<--->|   Activity Collector      |         |
|  |   (port 8317)      |     |   (event bus)             |         |
|  +--------------------+     +-------------+-------------+         |
|                                           |                       |
|  +--------------------+                   |                       |
|  |                    |                   v                       |
|  |   Dashboard Server |     +--------------------------+          |
|  |   (port 8318)      |<--->|   In-Memory Store        |          |
|  |                    |     |   - Activity log (1000)  |          |
|  +--------------------+     |   - Stats counters       |          |
|                             +--------------------------+          |
|                                                                   |
+------------------------------------------------------------------+
```

---

## 3. Component Specifications

### 3.1 Activity Collector

The activity collector captures proxy request/response events for display in the dashboard.

#### 3.1.1 Event Types

```go
type ActivityEvent struct {
    ID        string    `json:"id"`
    Timestamp time.Time `json:"timestamp"`
    Type      string    `json:"type"` // "request", "response", "error"
    Method    string    `json:"method"`
    Path      string    `json:"path"`
    Model     string    `json:"model,omitempty"`
    Status    int       `json:"status,omitempty"`
    Latency   int64     `json:"latency_ms,omitempty"`
    Streaming bool      `json:"streaming"`
    Error     string    `json:"error,omitempty"`
}
```

#### 3.1.2 Collection Points

| Point | Data Captured |
|-------|---------------|
| Request received | Method, path, model (from body), timestamp, streaming flag |
| Response sent | Status code, latency, error (if any) |

#### 3.1.3 Storage Limits

| Parameter | Value |
|-----------|-------|
| Max events | 1000 (ring buffer) |
| Retention | Current session only |
| Memory limit | ~1MB estimated |

### 3.2 Dashboard Server

HTTP server that serves the dashboard UI and API endpoints.

#### 3.2.1 Server Configuration

| Parameter | Default | Description |
|-----------|---------|-------------|
| Port | 8318 | Dashboard port |
| Host | 127.0.0.1 | Localhost only |

#### 3.2.2 Endpoints

| Path | Method | Description |
|------|--------|-------------|
| `/` | GET | Dashboard HTML page |
| `/static/*` | GET | Static assets (JS, CSS) |
| `/api/status` | GET | Current status (auth + proxy) |
| `/api/activity` | GET | Recent activity log |
| `/api/stats` | GET | Usage statistics |
| `/api/config` | GET | Current configuration |
| `/api/config` | POST | Update configuration |
| `/api/events` | GET | SSE endpoint for real-time events |
| `/api/login` | POST | Trigger OAuth login flow |
| `/api/logout` | POST | Clear tokens |
| `/api/refresh` | POST | Force token refresh |

### 3.3 In-Memory Store

Thread-safe storage for activity data and statistics.

#### 3.3.1 Data Structures

```go
type Store struct {
    mu        sync.RWMutex
    events    *RingBuffer[ActivityEvent] // size 1000
    stats     *Stats
    startTime time.Time
}

type Stats struct {
    TotalRequests     int64
    SuccessfulRequests int64
    FailedRequests    int64
    StreamingRequests int64
    TotalLatencyMs    int64
    RequestsByModel   map[string]int64
    RequestsByHour    [24]int64 // rolling 24h buckets
}
```

#### 3.3.2 Operations

| Operation | Thread Safety |
|-----------|---------------|
| AddEvent | Write lock |
| GetEvents | Read lock |
| GetStats | Read lock |
| IncrementCounter | Atomic operation |

---

## 4. Data Flow

### 4.1 Request Activity Flow

```
Factory Droid CLI
       |
       | 1. API Request
       v
+------------------+
|   Proxy Handler  |
+------------------+
       |
       | 2. Emit "request" event
       v
+------------------+
| Activity         |
| Collector        |
+------------------+
       |
       | 3. Store event
       v
+------------------+
| In-Memory Store  |
+------------------+
       |
       | 4. Broadcast via SSE
       v
+------------------+
| Dashboard        |
| (browser)        |
+------------------+
```

### 4.2 SSE Event Flow

```
Browser                    Dashboard Server              Store
   |                              |                         |
   |  GET /api/events            |                         |
   |----------------------------->|                         |
   |                              |                         |
   |  HTTP 200 (event-stream)    |                         |
   |<-----------------------------|                         |
   |                              |                         |
   |                              |<-- New event stored ----|
   |                              |                         |
   |  data: {"type":"activity"..} |                         |
   |<-----------------------------|                         |
   |                              |                         |
   |  ... more events ...        |                         |
```

---

## 5. API Specifications

### 5.1 GET /api/status

Returns current authentication and proxy status.

**Response:**
```json
{
  "auth": {
    "status": "authenticated",
    "expires_at": "2025-11-28T18:00:00Z",
    "expires_in_seconds": 19800
  },
  "proxy": {
    "status": "running",
    "address": "http://127.0.0.1:8317",
    "uptime_seconds": 3600
  },
  "dashboard": {
    "version": "0.1.0"
  }
}
```

### 5.2 GET /api/activity

Returns recent activity events.

**Query Parameters:**
| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| limit | int | 100 | Max events to return |
| since | string | - | ISO timestamp filter |

**Response:**
```json
{
  "events": [
    {
      "id": "evt_123",
      "timestamp": "2025-11-28T12:30:00Z",
      "type": "response",
      "method": "POST",
      "path": "/v1/messages",
      "model": "claude-sonnet-4-20250514",
      "status": 200,
      "latency_ms": 1523,
      "streaming": true
    }
  ],
  "total": 150
}
```

### 5.3 GET /api/stats

Returns usage statistics.

**Response:**
```json
{
  "summary": {
    "total_requests": 150,
    "successful_requests": 145,
    "failed_requests": 5,
    "streaming_requests": 120,
    "average_latency_ms": 1200
  },
  "by_model": {
    "claude-sonnet-4-20250514": 100,
    "claude-opus-4-20250514": 50
  },
  "by_hour": [
    {"hour": 0, "count": 10},
    {"hour": 1, "count": 5}
  ]
}
```

### 5.4 GET /api/config

Returns current configuration.

**Response:**
```json
{
  "server": {
    "port": 8317,
    "host": "127.0.0.1"
  },
  "dashboard": {
    "port": 8318,
    "enabled": true
  },
  "logging": {
    "level": "info"
  }
}
```

### 5.5 POST /api/config

Updates configuration (limited fields).

**Request:**
```json
{
  "logging": {
    "level": "debug"
  }
}
```

**Response:**
```json
{
  "success": true,
  "message": "Configuration updated"
}
```

### 5.6 GET /api/events (SSE)

Server-Sent Events endpoint for real-time updates.

**Event Types:**

| Event | Data | Trigger |
|-------|------|---------|
| `activity` | ActivityEvent JSON | New request/response |
| `status` | Status JSON | Status change |
| `stats` | Stats JSON | Stats update (every 10s) |
| `heartbeat` | Empty | Keep-alive (every 30s) |

**Example Stream:**
```
event: activity
data: {"id":"evt_123","type":"response","status":200,...}

event: stats
data: {"total_requests":151,...}

event: heartbeat
data:
```

### 5.7 POST /api/login

Triggers OAuth login flow.

**Response:**
```json
{
  "success": true,
  "message": "Browser opened for authentication"
}
```

### 5.8 POST /api/logout

Clears stored tokens.

**Response:**
```json
{
  "success": true,
  "message": "Logged out successfully"
}
```

### 5.9 POST /api/refresh

Forces token refresh.

**Response:**
```json
{
  "success": true,
  "message": "Token refreshed",
  "expires_at": "2025-11-28T20:00:00Z"
}
```

---

## 6. Frontend Specifications

### 6.1 Page Layout

```
+--------------------------------------------------------------+
|  Proxycon Dashboard                           [Login] [Stop]  |
+--------------------------------------------------------------+
|                                                               |
|  +------------------+  +------------------+                   |
|  | Authentication   |  | Proxy Server     |                   |
|  | Status: OK       |  | Status: Running  |                   |
|  | Expires: 5h 32m  |  | Port: 8317       |                   |
|  | [Refresh]        |  | Uptime: 2h 15m   |                   |
|  +------------------+  +------------------+                   |
|                                                               |
|  +----------------------------------------------------------+ |
|  | Activity Log                          [Pause] [Clear]    | |
|  +----------------------------------------------------------+ |
|  | 12:30:05 | POST /v1/messages | claude-sonnet | 200 | 1.5s| |
|  | 12:30:02 | POST /v1/messages | claude-opus   | 200 | 2.3s| |
|  | 12:29:58 | POST /v1/messages | claude-sonnet | 200 | 1.2s| |
|  +----------------------------------------------------------+ |
|                                                               |
|  +-------------------------+  +----------------------------+  |
|  | Requests by Model       |  | Requests per Hour          |  |
|  | [Pie Chart]             |  | [Line Chart]               |  |
|  +-------------------------+  +----------------------------+  |
|                                                               |
|  +----------------------------------------------------------+ |
|  | Statistics                                               | |
|  | Total: 150 | Success: 145 | Failed: 5 | Avg: 1.2s       | |
|  +----------------------------------------------------------+ |
+--------------------------------------------------------------+
```

### 6.2 UI Components

#### 6.2.1 Status Cards

| Card | Content |
|------|---------|
| Authentication | Status badge, expiry countdown, refresh button |
| Proxy Server | Status badge, address, uptime |

#### 6.2.2 Activity Log

| Feature | Description |
|---------|-------------|
| Real-time updates | New entries appear at top |
| Color coding | Green=success, Red=error, Yellow=warning |
| Pause/Resume | Stop real-time updates |
| Clear | Clear current log |
| Max rows | 100 visible, virtual scroll |

#### 6.2.3 Charts

| Chart | Type | Data |
|-------|------|------|
| Requests by Model | Pie/Donut | Model distribution |
| Requests per Hour | Line | 24h rolling window |

### 6.3 Styling

| Property | Value |
|----------|-------|
| Font | System font stack |
| Primary color | #4F46E5 (Indigo) |
| Success color | #10B981 (Green) |
| Error color | #EF4444 (Red) |
| Background | #F9FAFB (Light gray) |
| Card background | #FFFFFF |

### 6.4 JavaScript Structure

```javascript
// main.js
const ProxyconDashboard = {
  // State
  state: {
    status: null,
    activity: [],
    stats: null,
    paused: false,
    eventSource: null
  },

  // Initialize
  init() {
    this.loadInitialData();
    this.connectSSE();
    this.bindEvents();
  },

  // API methods
  api: {
    getStatus: () => fetch('/api/status').then(r => r.json()),
    getActivity: () => fetch('/api/activity').then(r => r.json()),
    getStats: () => fetch('/api/stats').then(r => r.json()),
    login: () => fetch('/api/login', {method: 'POST'}),
    logout: () => fetch('/api/logout', {method: 'POST'}),
    refresh: () => fetch('/api/refresh', {method: 'POST'})
  },

  // SSE connection
  connectSSE() {
    this.state.eventSource = new EventSource('/api/events');
    // Handle events...
  },

  // UI updates
  render: {
    status: (data) => { /* Update status cards */ },
    activity: (events) => { /* Update activity log */ },
    stats: (data) => { /* Update stats and charts */ }
  }
};
```

---

## 7. Security Considerations

### 7.1 Access Control

| Measure | Implementation |
|---------|----------------|
| Localhost only | Dashboard binds to 127.0.0.1 |
| No authentication | Trusted local user only |
| CORS | Same-origin only |

### 7.2 Data Protection

| Measure | Implementation |
|---------|----------------|
| No tokens displayed | Auth status only, no actual token values |
| No request bodies | Only metadata logged |
| Redacted headers | Authorization values masked |

### 7.3 API Security

| Measure | Implementation |
|---------|----------------|
| No sensitive operations | Cannot change critical settings |
| Local requests only | Origin validation |
| Rate limiting | Not needed (localhost) |

---

## 8. Testing Strategy

### 8.1 Unit Tests

| Component | Test Focus |
|-----------|------------|
| Store | Ring buffer operations, thread safety |
| Activity Collector | Event capture, limits |
| Dashboard handlers | API response format |

### 8.2 Integration Tests

| Scenario | Validation |
|----------|------------|
| SSE connection | Events received correctly |
| Activity logging | Request/response captured |
| Status endpoint | Auth and proxy status accurate |

### 8.3 Manual Testing

- [ ] Dashboard loads without errors
- [ ] Status cards show correct information
- [ ] Activity log updates in real-time
- [ ] Charts render correctly
- [ ] Login/Logout buttons work
- [ ] Pause/Resume activity log works

---

## 9. File Structure

### 9.1 New Files

```
internal/
├── dashboard/
│   ├── server.go         # Dashboard HTTP server
│   ├── handlers.go       # API handlers
│   ├── store.go          # In-memory store
│   ├── collector.go      # Activity collector
│   ├── sse.go            # SSE broadcasting
│   └── dashboard_test.go # Tests
├── activity/
│   ├── event.go          # Event types
│   └── ringbuffer.go     # Ring buffer implementation
web/
├── static/
│   ├── index.html        # Dashboard HTML
│   ├── style.css         # Styles
│   └── main.js           # JavaScript
└── embed.go              # Go embed directive
```

### 9.2 Modified Files

| File | Changes |
|------|---------|
| `internal/config/defaults.go` | Add DashboardPort constant |
| `internal/proxy/handler.go` | Emit activity events |
| `internal/cli/start.go` | Start dashboard server |
| `internal/cli/root.go` | Add --no-dashboard flag |

---

## 10. Acceptance Criteria

### 10.1 Dashboard Server

| ID | Criterion | Priority |
|----|-----------|----------|
| DASH-01 | Dashboard starts on port 8318 | Must |
| DASH-02 | Dashboard binds to localhost only | Must |
| DASH-03 | Dashboard can be disabled with --no-dashboard | Should |
| DASH-04 | Dashboard embedded in single binary | Must |

### 10.2 Status Display

| ID | Criterion | Priority |
|----|-----------|----------|
| STATUS-01 | Shows authentication status (authenticated/expired/not logged in) | Must |
| STATUS-02 | Shows token expiry countdown | Must |
| STATUS-03 | Shows proxy server status (running/stopped) | Must |
| STATUS-04 | Shows proxy uptime | Should |

### 10.3 Activity Log

| ID | Criterion | Priority |
|----|-----------|----------|
| LOG-01 | Real-time updates via SSE | Must |
| LOG-02 | Shows request method, path, model | Must |
| LOG-03 | Shows response status and latency | Must |
| LOG-04 | Color coding by status | Should |
| LOG-05 | Pause/resume functionality | Should |
| LOG-06 | Limits to 1000 events | Must |

### 10.4 Statistics

| ID | Criterion | Priority |
|----|-----------|----------|
| STATS-01 | Shows total request count | Must |
| STATS-02 | Shows success/failure breakdown | Must |
| STATS-03 | Shows requests by model | Should |
| STATS-04 | Shows requests per hour chart | Should |
| STATS-05 | Shows average latency | Should |

### 10.5 Actions

| ID | Criterion | Priority |
|----|-----------|----------|
| ACT-01 | Login button triggers OAuth flow | Must |
| ACT-02 | Logout button clears tokens | Should |
| ACT-03 | Refresh button forces token refresh | Should |

### 10.6 Security

| ID | Criterion | Priority |
|----|-----------|----------|
| SEC-01 | Dashboard localhost-only | Must |
| SEC-02 | No token values displayed | Must |
| SEC-03 | No request bodies logged | Must |

---

## Appendix A: CLI Changes

### New Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--no-dashboard` | - | false | Disable dashboard server |
| `--dashboard-port` | - | 8318 | Dashboard server port |

### Updated Start Command

```bash
# Start proxy with dashboard (default)
proxycon start

# Start proxy without dashboard
proxycon start --no-dashboard

# Start with custom dashboard port
proxycon start --dashboard-port 9000
```

---

## Appendix B: Version History

| Version | Date | Author | Changes |
|---------|------|--------|---------|
| 1.0 | 2025-11-28 | Proxycon Team | Initial specification |
