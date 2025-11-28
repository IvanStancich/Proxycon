package dashboard

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"proxycon/internal/activity"
)

func TestNewCollector(t *testing.T) {
	store := NewStore()
	collector := NewCollector(store)

	if collector.Store() != store {
		t.Error("expected collector to use provided store")
	}

	if collector.SubscriberCount() != 0 {
		t.Errorf("expected 0 subscribers, got %d", collector.SubscriberCount())
	}
}

func TestNewCollectorWithDefaultStore(t *testing.T) {
	collector := NewCollectorWithDefaultStore()

	if collector.Store() == nil {
		t.Error("expected collector to have a store")
	}
}

func TestCollector_RecordRequest(t *testing.T) {
	collector := NewCollectorWithDefaultStore()

	event := collector.RecordRequest("POST", "/v1/messages", "claude-sonnet", true)

	if event.Type != activity.EventTypeRequest {
		t.Errorf("expected request event type, got %s", event.Type)
	}
	if event.Method != "POST" {
		t.Errorf("expected POST method, got %s", event.Method)
	}
	if event.Path != "/v1/messages" {
		t.Errorf("expected /v1/messages path, got %s", event.Path)
	}
	if event.Model != "claude-sonnet" {
		t.Errorf("expected claude-sonnet model, got %s", event.Model)
	}
	if !event.Streaming {
		t.Error("expected streaming to be true")
	}

	// Verify event was stored
	events := collector.GetEvents(10)
	if len(events) != 1 {
		t.Errorf("expected 1 event in store, got %d", len(events))
	}
}

func TestCollector_RecordResponse(t *testing.T) {
	collector := NewCollectorWithDefaultStore()
	startTime := time.Now().Add(-100 * time.Millisecond) // Simulate 100ms ago

	event := collector.RecordResponse("POST", "/v1/messages", "claude-opus", 200, startTime, false)

	if event.Type != activity.EventTypeResponse {
		t.Errorf("expected response event type, got %s", event.Type)
	}
	if event.Status != 200 {
		t.Errorf("expected status 200, got %d", event.Status)
	}
	if event.Latency < 100 {
		t.Errorf("expected latency >= 100ms, got %d", event.Latency)
	}
	if event.Streaming {
		t.Error("expected streaming to be false")
	}
}

func TestCollector_RecordResponseWithLatency(t *testing.T) {
	collector := NewCollectorWithDefaultStore()

	event := collector.RecordResponseWithLatency("POST", "/v1/messages", "claude-sonnet", 200, 1500, true)

	if event.Latency != 1500 {
		t.Errorf("expected latency 1500ms, got %d", event.Latency)
	}
}

func TestCollector_RecordError(t *testing.T) {
	collector := NewCollectorWithDefaultStore()

	event := collector.RecordError("POST", "/v1/messages", "claude-sonnet", "connection timeout", false)

	if event.Type != activity.EventTypeError {
		t.Errorf("expected error event type, got %s", event.Type)
	}
	if event.Error != "connection timeout" {
		t.Errorf("expected 'connection timeout' error, got %s", event.Error)
	}
}

func TestCollector_RecordErrorWithStatus(t *testing.T) {
	collector := NewCollectorWithDefaultStore()
	startTime := time.Now().Add(-50 * time.Millisecond)

	event := collector.RecordErrorWithStatus("POST", "/v1/messages", "claude-sonnet", 502, "bad gateway", startTime, true)

	if event.Status != 502 {
		t.Errorf("expected status 502, got %d", event.Status)
	}
	if event.Latency < 50 {
		t.Errorf("expected latency >= 50ms, got %d", event.Latency)
	}
}

func TestCollector_Subscribe(t *testing.T) {
	collector := NewCollectorWithDefaultStore()

	var received *activity.ActivityEvent
	var wg sync.WaitGroup
	wg.Add(1)

	subID := collector.Subscribe(func(event *activity.ActivityEvent) {
		received = event
		wg.Done()
	})

	if subID == "" {
		t.Error("expected non-empty subscription ID")
	}
	if collector.SubscriberCount() != 1 {
		t.Errorf("expected 1 subscriber, got %d", collector.SubscriberCount())
	}

	// Record an event and verify subscriber receives it
	collector.RecordRequest("POST", "/v1/messages", "claude-sonnet", true)

	wg.Wait()

	if received == nil {
		t.Error("subscriber did not receive event")
	}
	if received.Method != "POST" {
		t.Errorf("expected POST method, got %s", received.Method)
	}
}

func TestCollector_Unsubscribe(t *testing.T) {
	collector := NewCollectorWithDefaultStore()

	subID := collector.Subscribe(func(event *activity.ActivityEvent) {})

	if collector.SubscriberCount() != 1 {
		t.Errorf("expected 1 subscriber, got %d", collector.SubscriberCount())
	}

	// Unsubscribe
	removed := collector.Unsubscribe(subID)
	if !removed {
		t.Error("expected Unsubscribe to return true")
	}
	if collector.SubscriberCount() != 0 {
		t.Errorf("expected 0 subscribers after unsubscribe, got %d", collector.SubscriberCount())
	}

	// Unsubscribe again should return false
	removed = collector.Unsubscribe(subID)
	if removed {
		t.Error("expected Unsubscribe to return false for already removed subscriber")
	}
}

func TestCollector_MultipleSubscribers(t *testing.T) {
	collector := NewCollectorWithDefaultStore()

	var count1, count2 int32
	var wg sync.WaitGroup
	wg.Add(2)

	sub1 := collector.Subscribe(func(event *activity.ActivityEvent) {
		atomic.AddInt32(&count1, 1)
		wg.Done()
	})

	sub2 := collector.Subscribe(func(event *activity.ActivityEvent) {
		atomic.AddInt32(&count2, 1)
		wg.Done()
	})

	if collector.SubscriberCount() != 2 {
		t.Errorf("expected 2 subscribers, got %d", collector.SubscriberCount())
	}

	// Record event
	collector.RecordRequest("GET", "/health", "", false)

	wg.Wait()

	if atomic.LoadInt32(&count1) != 1 {
		t.Errorf("subscriber 1 expected 1 event, got %d", count1)
	}
	if atomic.LoadInt32(&count2) != 1 {
		t.Errorf("subscriber 2 expected 1 event, got %d", count2)
	}

	// Unsubscribe one
	collector.Unsubscribe(sub1)

	wg.Add(1)
	collector.RecordRequest("GET", "/health", "", false)
	wg.Wait()

	if atomic.LoadInt32(&count1) != 1 {
		t.Errorf("subscriber 1 should not receive more events after unsubscribe, got %d", count1)
	}
	if atomic.LoadInt32(&count2) != 2 {
		t.Errorf("subscriber 2 expected 2 events, got %d", count2)
	}

	collector.Unsubscribe(sub2)
}

func TestCollector_GetEvents(t *testing.T) {
	collector := NewCollectorWithDefaultStore()

	collector.RecordRequest("POST", "/v1/messages", "claude-sonnet", true)
	collector.RecordResponse("POST", "/v1/messages", "claude-sonnet", 200, time.Now(), true)

	events := collector.GetEvents(10)
	if len(events) != 2 {
		t.Errorf("expected 2 events, got %d", len(events))
	}
}

func TestCollector_GetEventsSince(t *testing.T) {
	collector := NewCollectorWithDefaultStore()

	collector.RecordRequest("POST", "/v1/messages", "claude-sonnet", true)
	time.Sleep(10 * time.Millisecond)

	midpoint := time.Now()
	time.Sleep(10 * time.Millisecond)

	collector.RecordRequest("POST", "/v1/messages", "claude-opus", false)

	events := collector.GetEventsSince(midpoint)
	if len(events) != 1 {
		t.Errorf("expected 1 event since midpoint, got %d", len(events))
	}
}

func TestCollector_GetStats(t *testing.T) {
	collector := NewCollectorWithDefaultStore()

	collector.RecordResponse("POST", "/v1/messages", "claude-sonnet", 200, time.Now(), true)
	collector.RecordResponse("POST", "/v1/messages", "claude-opus", 500, time.Now(), false)

	stats := collector.GetStats()

	if stats.TotalRequests != 2 {
		t.Errorf("expected 2 total requests, got %d", stats.TotalRequests)
	}
	if stats.SuccessfulRequests != 1 {
		t.Errorf("expected 1 successful request, got %d", stats.SuccessfulRequests)
	}
	if stats.FailedRequests != 1 {
		t.Errorf("expected 1 failed request, got %d", stats.FailedRequests)
	}
}

func TestCollector_Clear(t *testing.T) {
	collector := NewCollectorWithDefaultStore()

	collector.RecordResponse("POST", "/v1/messages", "claude-sonnet", 200, time.Now(), true)

	collector.Clear()

	events := collector.GetEvents(10)
	if len(events) != 0 {
		t.Errorf("expected 0 events after clear, got %d", len(events))
	}

	stats := collector.GetStats()
	if stats.TotalRequests != 0 {
		t.Errorf("expected 0 total requests after clear, got %d", stats.TotalRequests)
	}
}

func TestCollector_ThreadSafety(t *testing.T) {
	collector := NewCollectorWithDefaultStore()
	var wg sync.WaitGroup

	numRecorders := 5
	numSubscribers := 3
	recordsPerRoutine := 50

	// Start subscribers
	var subIDs []string
	for i := 0; i < numSubscribers; i++ {
		subID := collector.Subscribe(func(event *activity.ActivityEvent) {
			// Simulate some work
			_ = event.ID
		})
		subIDs = append(subIDs, subID)
	}

	// Start recorders
	for i := 0; i < numRecorders; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < recordsPerRoutine; j++ {
				if j%3 == 0 {
					collector.RecordRequest("POST", "/v1/messages", "claude-sonnet", true)
				} else if j%3 == 1 {
					collector.RecordResponse("POST", "/v1/messages", "claude-sonnet", 200, time.Now(), true)
				} else {
					collector.RecordError("POST", "/v1/messages", "claude-sonnet", "test error", false)
				}
			}
		}(i)
	}

	// Add/remove subscribers while recording
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < recordsPerRoutine; i++ {
			subID := collector.Subscribe(func(event *activity.ActivityEvent) {})
			collector.Unsubscribe(subID)
		}
	}()

	wg.Wait()

	// Clean up subscribers
	for _, subID := range subIDs {
		collector.Unsubscribe(subID)
	}

	// Verify data integrity
	events := collector.GetEvents(0)
	expectedEvents := numRecorders * recordsPerRoutine
	if len(events) != expectedEvents {
		t.Errorf("expected %d events, got %d", expectedEvents, len(events))
	}
}

func TestItoa(t *testing.T) {
	tests := []struct {
		input    int
		expected string
	}{
		{0, "0"},
		{1, "1"},
		{123, "123"},
		{-1, "-1"},
		{-123, "-123"},
		{1000000, "1000000"},
	}

	for _, tc := range tests {
		result := itoa(tc.input)
		if result != tc.expected {
			t.Errorf("itoa(%d) = %s, expected %s", tc.input, result, tc.expected)
		}
	}
}
