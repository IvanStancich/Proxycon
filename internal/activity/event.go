// Package activity provides types and utilities for tracking proxy request activity.
package activity

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

// EventType represents the type of activity event.
type EventType string

const (
	// EventTypeRequest indicates an incoming request event.
	EventTypeRequest EventType = "request"
	// EventTypeResponse indicates a response event.
	EventTypeResponse EventType = "response"
	// EventTypeError indicates an error event.
	EventTypeError EventType = "error"
)

// ActivityEvent represents a single proxy activity event.
type ActivityEvent struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	Type      EventType `json:"type"`
	Method    string    `json:"method"`
	Path      string    `json:"path"`
	Model     string    `json:"model,omitempty"`
	Status    int       `json:"status,omitempty"`
	Latency   int64     `json:"latency_ms,omitempty"`
	Streaming bool      `json:"streaming"`
	Error     string    `json:"error,omitempty"`
}

// generateID generates a random event ID with the format "evt_<12-char-hex>".
func generateID() string {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		// Fallback to timestamp-based ID if random fails
		return "evt_" + hex.EncodeToString([]byte(time.Now().String()[:12]))
	}
	return "evt_" + hex.EncodeToString(b)
}

// NewActivityEvent creates a new ActivityEvent with auto-generated ID and timestamp.
func NewActivityEvent(eventType EventType, method, path string) *ActivityEvent {
	return &ActivityEvent{
		ID:        generateID(),
		Timestamp: time.Now(),
		Type:      eventType,
		Method:    method,
		Path:      path,
	}
}

// NewRequestEvent creates a new request event.
func NewRequestEvent(method, path, model string, streaming bool) *ActivityEvent {
	event := NewActivityEvent(EventTypeRequest, method, path)
	event.Model = model
	event.Streaming = streaming
	return event
}

// NewResponseEvent creates a new response event.
func NewResponseEvent(method, path, model string, status int, latencyMs int64, streaming bool) *ActivityEvent {
	event := NewActivityEvent(EventTypeResponse, method, path)
	event.Model = model
	event.Status = status
	event.Latency = latencyMs
	event.Streaming = streaming
	return event
}

// NewErrorEvent creates a new error event.
func NewErrorEvent(method, path, model string, errMsg string, streaming bool) *ActivityEvent {
	event := NewActivityEvent(EventTypeError, method, path)
	event.Model = model
	event.Error = errMsg
	event.Streaming = streaming
	return event
}

// WithStatus sets the status code on the event and returns the event for chaining.
func (e *ActivityEvent) WithStatus(status int) *ActivityEvent {
	e.Status = status
	return e
}

// WithLatency sets the latency in milliseconds and returns the event for chaining.
func (e *ActivityEvent) WithLatency(latencyMs int64) *ActivityEvent {
	e.Latency = latencyMs
	return e
}

// WithError sets the error message and returns the event for chaining.
func (e *ActivityEvent) WithError(errMsg string) *ActivityEvent {
	e.Error = errMsg
	return e
}

// WithModel sets the model name and returns the event for chaining.
func (e *ActivityEvent) WithModel(model string) *ActivityEvent {
	e.Model = model
	return e
}

// IsSuccess returns true if the event represents a successful response (2xx status).
func (e *ActivityEvent) IsSuccess() bool {
	return e.Status >= 200 && e.Status < 300
}

// IsError returns true if the event is an error event or has an error status.
func (e *ActivityEvent) IsError() bool {
	return e.Type == EventTypeError || e.Status >= 400
}
