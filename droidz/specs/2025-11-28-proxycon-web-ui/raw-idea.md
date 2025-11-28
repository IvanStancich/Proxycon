# Proxycon Web UI Dashboard

## Overview

Add a full-featured web dashboard to Proxycon that provides:
- Visual status monitoring (auth status, proxy status)
- Real-time request logs and activity
- Usage analytics (requests per model, token estimates)
- Request history with search/filter
- Settings management

## UI Type
- **Web UI (Browser-based)**
- Served locally by the proxy on a separate port (e.g., localhost:8318)
- Simple HTML/CSS/JS - no heavy framework needed
- Embedded in the Go binary using `embed` directive

## Features

### 1. Status Dashboard (Home)
- Authentication status (logged in/expired/not logged in)
- Token expiry countdown
- Proxy server status (running/stopped)
- Uptime display
- Quick action buttons (Login, Start, Stop, Refresh Token)

### 2. Real-time Activity Log
- Live streaming of proxy requests
- Show: timestamp, method, path, model, status, latency
- Color coding by status (success=green, error=red)
- Pause/resume log streaming
- Clear log button

### 3. Usage Analytics
- Requests per hour/day chart
- Requests by model breakdown
- Estimated token usage (input/output)
- Total requests count
- Average latency

### 4. Request History
- Searchable/filterable request log
- Filter by: model, status code, date range
- Request details view (headers, timing)
- Export to CSV/JSON

### 5. Settings
- View/edit config (port, log level)
- View token info (expiry, not the actual token)
- Re-authenticate button
- Toggle features (auto-refresh, etc.)

## Tech Stack
- **Backend**: Go (add HTTP handlers to existing proxy)
- **Frontend**: Vanilla HTML/CSS/JS (embedded)
- **Real-time**: Server-Sent Events (SSE) for live logs
- **Storage**: SQLite for request history (optional, local file)
- **Charts**: Chart.js or similar lightweight library

## Architecture
```
Proxycon Binary
├── Proxy Server (port 8317)
│   └── Forwards requests to Anthropic
└── Dashboard Server (port 8318)
    ├── Static files (embedded)
    ├── API endpoints (/api/status, /api/logs, etc.)
    └── SSE endpoint (/api/events)
```

## Security
- Dashboard only accessible on localhost
- No sensitive data displayed (tokens redacted)
- Optional: password protection for dashboard

## CLI Changes
- `proxycon start` also starts dashboard server
- `--no-dashboard` flag to disable
- `--dashboard-port` to change port

## Out of Scope (MVP)
- Mobile responsive design (desktop only for MVP)
- Dark mode toggle
- Multi-user support
- Remote access
