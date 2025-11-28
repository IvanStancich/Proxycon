package dashboard

import (
	"sync"
	"time"

	"proxycon/internal/activity"
)

// Subscriber is a function that receives activity events.
type Subscriber func(event *activity.ActivityEvent)

// Collector captures proxy activity and broadcasts events to subscribers.
// It provides thread-safe access to record requests, responses, and errors,
// and manages a list of subscribers for real-time event notification.
type Collector struct {
	store       *Store
	subscribers map[string]Subscriber
	mu          sync.RWMutex
	nextSubID   int
}

// NewCollector creates a new Collector with the given store.
func NewCollector(store *Store) *Collector {
	return &Collector{
		store:       store,
		subscribers: make(map[string]Subscriber),
	}
}

// NewCollectorWithDefaultStore creates a new Collector with a default store.
func NewCollectorWithDefaultStore() *Collector {
	return NewCollector(NewStore())
}

// Store returns the underlying store.
func (c *Collector) Store() *Store {
	return c.store
}

// RecordRequest records an incoming request event.
// It creates a request event and broadcasts it to subscribers.
func (c *Collector) RecordRequest(method, path, model string, streaming bool) *activity.ActivityEvent {
	event := activity.NewRequestEvent(method, path, model, streaming)
	c.store.AddEvent(event)
	c.broadcast(event)
	return event
}

// RecordResponse records a response event with status and latency.
// The startTime is used to calculate the latency.
func (c *Collector) RecordResponse(method, path, model string, status int, startTime time.Time, streaming bool) *activity.ActivityEvent {
	latencyMs := time.Since(startTime).Milliseconds()
	event := activity.NewResponseEvent(method, path, model, status, latencyMs, streaming)
	c.store.AddEvent(event)
	c.broadcast(event)
	return event
}

// RecordResponseWithLatency records a response event with a pre-calculated latency.
func (c *Collector) RecordResponseWithLatency(method, path, model string, status int, latencyMs int64, streaming bool) *activity.ActivityEvent {
	event := activity.NewResponseEvent(method, path, model, status, latencyMs, streaming)
	c.store.AddEvent(event)
	c.broadcast(event)
	return event
}

// RecordError records an error event.
func (c *Collector) RecordError(method, path, model string, errMsg string, streaming bool) *activity.ActivityEvent {
	event := activity.NewErrorEvent(method, path, model, errMsg, streaming)
	c.store.AddEvent(event)
	c.broadcast(event)
	return event
}

// RecordErrorWithStatus records an error event with an HTTP status code.
func (c *Collector) RecordErrorWithStatus(method, path, model string, status int, errMsg string, startTime time.Time, streaming bool) *activity.ActivityEvent {
	latencyMs := time.Since(startTime).Milliseconds()
	event := activity.NewErrorEvent(method, path, model, errMsg, streaming)
	event.Status = status
	event.Latency = latencyMs
	c.store.AddEvent(event)
	c.broadcast(event)
	return event
}

// Subscribe registers a subscriber to receive events.
// Returns a subscription ID that can be used to unsubscribe.
func (c *Collector) Subscribe(subscriber Subscriber) string {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.nextSubID++
	subID := formatSubID(c.nextSubID)
	c.subscribers[subID] = subscriber
	return subID
}

// Unsubscribe removes a subscriber by its ID.
// Returns true if the subscriber was found and removed.
func (c *Collector) Unsubscribe(subID string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.subscribers[subID]; exists {
		delete(c.subscribers, subID)
		return true
	}
	return false
}

// SubscriberCount returns the number of active subscribers.
func (c *Collector) SubscriberCount() int {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return len(c.subscribers)
}

// broadcast sends an event to all subscribers.
// Subscribers are called in separate goroutines to prevent blocking.
func (c *Collector) broadcast(event *activity.ActivityEvent) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	for _, subscriber := range c.subscribers {
		// Call subscriber in goroutine to prevent slow subscribers from blocking
		go subscriber(event)
	}
}

// GetEvents returns recent events from the store.
func (c *Collector) GetEvents(limit int) []*activity.ActivityEvent {
	return c.store.GetEvents(limit)
}

// GetEventsSince returns events since the specified timestamp.
func (c *Collector) GetEventsSince(since time.Time) []*activity.ActivityEvent {
	return c.store.GetEventsSince(since)
}

// GetStats returns current statistics.
func (c *Collector) GetStats() *Stats {
	return c.store.GetStats()
}

// Clear clears all events and statistics.
func (c *Collector) Clear() {
	c.store.Clear()
}

// formatSubID formats a subscription ID.
func formatSubID(id int) string {
	return "sub_" + itoa(id)
}

// itoa is a simple int to string conversion without importing strconv.
func itoa(i int) string {
	if i == 0 {
		return "0"
	}

	var buf [20]byte
	pos := len(buf)
	negative := i < 0
	if negative {
		i = -i
	}

	for i > 0 {
		pos--
		buf[pos] = byte('0' + i%10)
		i /= 10
	}

	if negative {
		pos--
		buf[pos] = '-'
	}

	return string(buf[pos:])
}
