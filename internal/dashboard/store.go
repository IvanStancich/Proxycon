// Package dashboard provides the web dashboard backend for Proxycon.
package dashboard

import (
	"sync"
	"sync/atomic"
	"time"

	"proxycon/internal/activity"
)

// Default configuration constants.
const (
	DefaultEventBufferSize = 1000
)

// Stats holds aggregate statistics for proxy requests.
type Stats struct {
	TotalRequests      int64            `json:"total_requests"`
	SuccessfulRequests int64            `json:"successful_requests"`
	FailedRequests     int64            `json:"failed_requests"`
	StreamingRequests  int64            `json:"streaming_requests"`
	TotalLatencyMs     int64            `json:"total_latency_ms"`
	RequestsByModel    map[string]int64 `json:"requests_by_model"`
	RequestsByHour     [24]int64        `json:"requests_by_hour"`
	mu                 sync.RWMutex     // Protects RequestsByModel and RequestsByHour
}

// NewStats creates a new Stats instance.
func NewStats() *Stats {
	return &Stats{
		RequestsByModel: make(map[string]int64),
	}
}

// Clone returns a copy of the Stats safe for JSON serialization.
func (s *Stats) Clone() *Stats {
	s.mu.RLock()
	defer s.mu.RUnlock()

	clone := &Stats{
		TotalRequests:      atomic.LoadInt64(&s.TotalRequests),
		SuccessfulRequests: atomic.LoadInt64(&s.SuccessfulRequests),
		FailedRequests:     atomic.LoadInt64(&s.FailedRequests),
		StreamingRequests:  atomic.LoadInt64(&s.StreamingRequests),
		TotalLatencyMs:     atomic.LoadInt64(&s.TotalLatencyMs),
		RequestsByModel:    make(map[string]int64, len(s.RequestsByModel)),
		RequestsByHour:     s.RequestsByHour,
	}

	for k, v := range s.RequestsByModel {
		clone.RequestsByModel[k] = v
	}

	return clone
}

// AverageLatencyMs returns the average latency in milliseconds.
func (s *Stats) AverageLatencyMs() int64 {
	total := atomic.LoadInt64(&s.TotalRequests)
	if total == 0 {
		return 0
	}
	return atomic.LoadInt64(&s.TotalLatencyMs) / total
}

// Store provides thread-safe in-memory storage for activity events and statistics.
type Store struct {
	events    *activity.RingBuffer[*activity.ActivityEvent]
	stats     *Stats
	startTime time.Time
}

// NewStore creates a new Store with the default buffer size.
func NewStore() *Store {
	return NewStoreWithCapacity(DefaultEventBufferSize)
}

// NewStoreWithCapacity creates a new Store with the specified buffer capacity.
func NewStoreWithCapacity(capacity int) *Store {
	return &Store{
		events:    activity.NewRingBuffer[*activity.ActivityEvent](capacity),
		stats:     NewStats(),
		startTime: time.Now(),
	}
}

// AddEvent adds an activity event to the store and updates statistics.
func (s *Store) AddEvent(event *activity.ActivityEvent) {
	if event == nil {
		return
	}

	// Add to ring buffer
	s.events.Push(event)

	// Update statistics based on event type
	s.updateStats(event)
}

// updateStats updates the aggregate statistics based on the event.
func (s *Store) updateStats(event *activity.ActivityEvent) {
	// Only count response events for statistics (to avoid double-counting)
	if event.Type != activity.EventTypeResponse && event.Type != activity.EventTypeError {
		return
	}

	// Increment total requests
	atomic.AddInt64(&s.stats.TotalRequests, 1)

	// Track success/failure
	if event.IsError() || event.Status >= 400 {
		atomic.AddInt64(&s.stats.FailedRequests, 1)
	} else {
		atomic.AddInt64(&s.stats.SuccessfulRequests, 1)
	}

	// Track streaming
	if event.Streaming {
		atomic.AddInt64(&s.stats.StreamingRequests, 1)
	}

	// Track latency
	if event.Latency > 0 {
		atomic.AddInt64(&s.stats.TotalLatencyMs, event.Latency)
	}

	// Track by model (requires lock)
	if event.Model != "" {
		s.stats.mu.Lock()
		s.stats.RequestsByModel[event.Model]++
		s.stats.mu.Unlock()
	}

	// Track by hour (requires lock)
	hour := event.Timestamp.Hour()
	s.stats.mu.Lock()
	s.stats.RequestsByHour[hour]++
	s.stats.mu.Unlock()
}

// GetEvents returns recent events. If limit is 0 or negative, returns all events.
func (s *Store) GetEvents(limit int) []*activity.ActivityEvent {
	if limit <= 0 {
		return s.events.GetAll()
	}
	return s.events.GetLast(limit)
}

// GetEventsSince returns events since the specified timestamp.
func (s *Store) GetEventsSince(since time.Time) []*activity.ActivityEvent {
	all := s.events.GetAll()
	result := make([]*activity.ActivityEvent, 0)

	for _, event := range all {
		if event.Timestamp.After(since) {
			result = append(result, event)
		}
	}

	return result
}

// GetStats returns a copy of the current statistics.
func (s *Store) GetStats() *Stats {
	return s.stats.Clone()
}

// GetUptime returns the duration since the store was created.
func (s *Store) GetUptime() time.Duration {
	return time.Since(s.startTime)
}

// GetUptimeSeconds returns the uptime in seconds.
func (s *Store) GetUptimeSeconds() int64 {
	return int64(s.GetUptime().Seconds())
}

// GetStartTime returns the time when the store was created.
func (s *Store) GetStartTime() time.Time {
	return s.startTime
}

// Clear removes all events and resets statistics.
func (s *Store) Clear() {
	s.events.Clear()

	// Reset stats atomically
	atomic.StoreInt64(&s.stats.TotalRequests, 0)
	atomic.StoreInt64(&s.stats.SuccessfulRequests, 0)
	atomic.StoreInt64(&s.stats.FailedRequests, 0)
	atomic.StoreInt64(&s.stats.StreamingRequests, 0)
	atomic.StoreInt64(&s.stats.TotalLatencyMs, 0)

	s.stats.mu.Lock()
	s.stats.RequestsByModel = make(map[string]int64)
	s.stats.RequestsByHour = [24]int64{}
	s.stats.mu.Unlock()
}

// EventCount returns the number of events currently stored.
func (s *Store) EventCount() int {
	return s.events.Len()
}

// EventCapacity returns the maximum number of events that can be stored.
func (s *Store) EventCapacity() int {
	return s.events.Capacity()
}
