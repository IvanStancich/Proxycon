package dashboard

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"proxycon/internal/activity"
)

// SSE event types.
const (
	SSEEventActivity  = "activity"
	SSEEventStats     = "stats"
	SSEEventHeartbeat = "heartbeat"
	SSEEventStatus    = "status"
)

// SSE timing constants.
const (
	HeartbeatInterval = 30 * time.Second
	StatsInterval     = 10 * time.Second
)

// SSEActivityEvent is the SSE payload for activity events.
type SSEActivityEvent struct {
	ID        string `json:"id"`
	Timestamp string `json:"timestamp"`
	Type      string `json:"type"`
	Method    string `json:"method"`
	Path      string `json:"path"`
	Model     string `json:"model,omitempty"`
	Status    int    `json:"status,omitempty"`
	LatencyMs int64  `json:"latency_ms,omitempty"`
	Streaming bool   `json:"streaming"`
	Error     string `json:"error,omitempty"`
}

// SSEStatsEvent is the SSE payload for stats updates.
type SSEStatsEvent struct {
	TotalRequests      int64            `json:"total_requests"`
	SuccessfulRequests int64            `json:"successful_requests"`
	FailedRequests     int64            `json:"failed_requests"`
	StreamingRequests  int64            `json:"streaming_requests"`
	AverageLatencyMs   int64            `json:"average_latency_ms"`
	RequestsByModel    map[string]int64 `json:"requests_by_model"`
}

// SSEHeartbeatEvent is the SSE payload for heartbeat events.
type SSEHeartbeatEvent struct {
	Timestamp string `json:"timestamp"`
	Uptime    int64  `json:"uptime_seconds"`
}

// handleEvents handles GET /api/events (SSE endpoint).
func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	// Set SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no") // Disable nginx buffering

	// Ensure we can flush
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	// Create channel for activity events
	eventCh := make(chan *activity.ActivityEvent, 100)

	// Subscribe to collector events
	subID := s.collector.Subscribe(func(event *activity.ActivityEvent) {
		select {
		case eventCh <- event:
		default:
			// Channel full, drop event to prevent blocking
			s.logger.Warn("SSE event channel full, dropping event")
		}
	})
	defer s.collector.Unsubscribe(subID)

	s.logger.Debug("SSE client connected", "subscription_id", subID)

	// Create timers for periodic events
	heartbeatTicker := time.NewTicker(HeartbeatInterval)
	defer heartbeatTicker.Stop()

	statsTicker := time.NewTicker(StatsInterval)
	defer statsTicker.Stop()

	// Send initial stats
	s.sendStats(w, flusher)

	// Event loop
	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			s.logger.Debug("SSE client disconnected", "subscription_id", subID)
			return

		case event := <-eventCh:
			s.sendActivityEvent(w, flusher, event)

		case <-heartbeatTicker.C:
			s.sendHeartbeat(w, flusher)

		case <-statsTicker.C:
			s.sendStats(w, flusher)
		}
	}
}

// sendActivityEvent sends an activity event to the SSE client.
func (s *Server) sendActivityEvent(w http.ResponseWriter, flusher http.Flusher, event *activity.ActivityEvent) {
	sseEvent := SSEActivityEvent{
		ID:        event.ID,
		Timestamp: event.Timestamp.Format(time.RFC3339),
		Type:      string(event.Type),
		Method:    event.Method,
		Path:      event.Path,
		Model:     event.Model,
		Status:    event.Status,
		LatencyMs: event.Latency,
		Streaming: event.Streaming,
		Error:     event.Error,
	}

	data, err := json.Marshal(sseEvent)
	if err != nil {
		s.logger.Error("failed to marshal activity event", "error", err)
		return
	}

	s.writeSSE(w, flusher, SSEEventActivity, data)
}

// sendStats sends stats update to the SSE client.
func (s *Server) sendStats(w http.ResponseWriter, flusher http.Flusher) {
	stats := s.store.GetStats()

	sseEvent := SSEStatsEvent{
		TotalRequests:      stats.TotalRequests,
		SuccessfulRequests: stats.SuccessfulRequests,
		FailedRequests:     stats.FailedRequests,
		StreamingRequests:  stats.StreamingRequests,
		AverageLatencyMs:   stats.AverageLatencyMs(),
		RequestsByModel:    stats.RequestsByModel,
	}

	data, err := json.Marshal(sseEvent)
	if err != nil {
		s.logger.Error("failed to marshal stats event", "error", err)
		return
	}

	s.writeSSE(w, flusher, SSEEventStats, data)
}

// sendHeartbeat sends a heartbeat to the SSE client.
func (s *Server) sendHeartbeat(w http.ResponseWriter, flusher http.Flusher) {
	sseEvent := SSEHeartbeatEvent{
		Timestamp: time.Now().Format(time.RFC3339),
		Uptime:    int64(time.Since(s.startTime).Seconds()),
	}

	data, err := json.Marshal(sseEvent)
	if err != nil {
		s.logger.Error("failed to marshal heartbeat event", "error", err)
		return
	}

	s.writeSSE(w, flusher, SSEEventHeartbeat, data)
}

// writeSSE writes an SSE event to the response writer.
// Format: "event: {type}\ndata: {json}\n\n"
func (s *Server) writeSSE(w http.ResponseWriter, flusher http.Flusher, eventType string, data []byte) {
	_, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", eventType, data)
	if err != nil {
		s.logger.Error("failed to write SSE event", "error", err, "type", eventType)
		return
	}
	flusher.Flush()
}
