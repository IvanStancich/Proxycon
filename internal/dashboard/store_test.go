package dashboard

import (
	"sync"
	"testing"
	"time"

	"proxycon/internal/activity"
)

func TestNewStore(t *testing.T) {
	store := NewStore()

	if store.EventCount() != 0 {
		t.Errorf("expected 0 events, got %d", store.EventCount())
	}

	if store.EventCapacity() != DefaultEventBufferSize {
		t.Errorf("expected capacity %d, got %d", DefaultEventBufferSize, store.EventCapacity())
	}

	stats := store.GetStats()
	if stats.TotalRequests != 0 {
		t.Errorf("expected 0 total requests, got %d", stats.TotalRequests)
	}
}

func TestNewStoreWithCapacity(t *testing.T) {
	store := NewStoreWithCapacity(50)

	if store.EventCapacity() != 50 {
		t.Errorf("expected capacity 50, got %d", store.EventCapacity())
	}
}

func TestStore_AddEvent(t *testing.T) {
	store := NewStore()

	event := activity.NewResponseEvent("POST", "/v1/messages", "claude-sonnet", 200, 1500, true)
	store.AddEvent(event)

	if store.EventCount() != 1 {
		t.Errorf("expected 1 event, got %d", store.EventCount())
	}

	events := store.GetEvents(10)
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}

	if events[0].ID != event.ID {
		t.Errorf("expected event ID %s, got %s", event.ID, events[0].ID)
	}
}

func TestStore_AddEvent_NilEvent(t *testing.T) {
	store := NewStore()
	store.AddEvent(nil)

	if store.EventCount() != 0 {
		t.Errorf("expected 0 events after adding nil, got %d", store.EventCount())
	}
}

func TestStore_UpdateStats(t *testing.T) {
	store := NewStore()

	// Add response events (these update stats)
	store.AddEvent(activity.NewResponseEvent("POST", "/v1/messages", "claude-sonnet", 200, 1000, true))
	store.AddEvent(activity.NewResponseEvent("POST", "/v1/messages", "claude-sonnet", 200, 2000, false))
	store.AddEvent(activity.NewResponseEvent("POST", "/v1/messages", "claude-opus", 500, 500, true))
	store.AddEvent(activity.NewErrorEvent("POST", "/v1/messages", "claude-sonnet", "timeout", false))

	stats := store.GetStats()

	if stats.TotalRequests != 4 {
		t.Errorf("expected 4 total requests, got %d", stats.TotalRequests)
	}

	if stats.SuccessfulRequests != 2 {
		t.Errorf("expected 2 successful requests, got %d", stats.SuccessfulRequests)
	}

	if stats.FailedRequests != 2 {
		t.Errorf("expected 2 failed requests, got %d", stats.FailedRequests)
	}

	if stats.StreamingRequests != 2 {
		t.Errorf("expected 2 streaming requests, got %d", stats.StreamingRequests)
	}

	// Check latency
	if stats.TotalLatencyMs != 3500 {
		t.Errorf("expected total latency 3500ms, got %d", stats.TotalLatencyMs)
	}

	// Check by model
	if stats.RequestsByModel["claude-sonnet"] != 3 {
		t.Errorf("expected 3 claude-sonnet requests, got %d", stats.RequestsByModel["claude-sonnet"])
	}
	if stats.RequestsByModel["claude-opus"] != 1 {
		t.Errorf("expected 1 claude-opus request, got %d", stats.RequestsByModel["claude-opus"])
	}
}

func TestStore_RequestEventsDoNotUpdateStats(t *testing.T) {
	store := NewStore()

	// Request events should not update stats (to avoid double-counting)
	store.AddEvent(activity.NewRequestEvent("POST", "/v1/messages", "claude-sonnet", true))
	store.AddEvent(activity.NewRequestEvent("POST", "/v1/messages", "claude-opus", false))

	stats := store.GetStats()

	if stats.TotalRequests != 0 {
		t.Errorf("expected 0 total requests from request events, got %d", stats.TotalRequests)
	}
}

func TestStore_GetEvents(t *testing.T) {
	store := NewStore()

	for i := 0; i < 10; i++ {
		store.AddEvent(activity.NewResponseEvent("POST", "/v1/messages", "claude-sonnet", 200, int64(i*100), false))
	}

	t.Run("returns limited events", func(t *testing.T) {
		events := store.GetEvents(5)
		if len(events) != 5 {
			t.Errorf("expected 5 events, got %d", len(events))
		}
	})

	t.Run("returns all events with zero limit", func(t *testing.T) {
		events := store.GetEvents(0)
		if len(events) != 10 {
			t.Errorf("expected 10 events, got %d", len(events))
		}
	})

	t.Run("returns all events with negative limit", func(t *testing.T) {
		events := store.GetEvents(-1)
		if len(events) != 10 {
			t.Errorf("expected 10 events, got %d", len(events))
		}
	})
}

func TestStore_GetEventsSince(t *testing.T) {
	store := NewStore()

	// Add events with small delays
	store.AddEvent(activity.NewResponseEvent("POST", "/v1/messages", "claude-sonnet", 200, 100, false))
	time.Sleep(10 * time.Millisecond)

	midpoint := time.Now()
	time.Sleep(10 * time.Millisecond)

	store.AddEvent(activity.NewResponseEvent("POST", "/v1/messages", "claude-opus", 200, 200, false))
	store.AddEvent(activity.NewResponseEvent("POST", "/v1/messages", "claude-sonnet", 200, 300, false))

	events := store.GetEventsSince(midpoint)

	if len(events) != 2 {
		t.Errorf("expected 2 events since midpoint, got %d", len(events))
	}
}

func TestStore_GetUptime(t *testing.T) {
	store := NewStore()

	time.Sleep(50 * time.Millisecond)

	uptime := store.GetUptime()
	if uptime < 50*time.Millisecond {
		t.Errorf("expected uptime >= 50ms, got %v", uptime)
	}

	uptimeSeconds := store.GetUptimeSeconds()
	if uptimeSeconds < 0 {
		t.Errorf("expected non-negative uptime seconds, got %d", uptimeSeconds)
	}
}

func TestStore_Clear(t *testing.T) {
	store := NewStore()

	// Add some events
	store.AddEvent(activity.NewResponseEvent("POST", "/v1/messages", "claude-sonnet", 200, 1000, true))
	store.AddEvent(activity.NewResponseEvent("POST", "/v1/messages", "claude-opus", 200, 2000, false))

	// Clear
	store.Clear()

	// Verify events cleared
	if store.EventCount() != 0 {
		t.Errorf("expected 0 events after clear, got %d", store.EventCount())
	}

	// Verify stats cleared
	stats := store.GetStats()
	if stats.TotalRequests != 0 {
		t.Errorf("expected 0 total requests after clear, got %d", stats.TotalRequests)
	}
	if stats.SuccessfulRequests != 0 {
		t.Errorf("expected 0 successful requests after clear, got %d", stats.SuccessfulRequests)
	}
	if len(stats.RequestsByModel) != 0 {
		t.Errorf("expected empty RequestsByModel after clear, got %v", stats.RequestsByModel)
	}
}

func TestStats_AverageLatencyMs(t *testing.T) {
	store := NewStore()

	// Empty stats should return 0
	stats := store.GetStats()
	if stats.AverageLatencyMs() != 0 {
		t.Errorf("expected 0 average latency for empty stats, got %d", stats.AverageLatencyMs())
	}

	// Add events
	store.AddEvent(activity.NewResponseEvent("POST", "/v1/messages", "claude-sonnet", 200, 1000, false))
	store.AddEvent(activity.NewResponseEvent("POST", "/v1/messages", "claude-sonnet", 200, 2000, false))
	store.AddEvent(activity.NewResponseEvent("POST", "/v1/messages", "claude-sonnet", 200, 3000, false))

	stats = store.GetStats()
	avg := stats.AverageLatencyMs()
	if avg != 2000 {
		t.Errorf("expected average latency 2000ms, got %d", avg)
	}
}

func TestStats_Clone(t *testing.T) {
	stats := NewStats()
	stats.TotalRequests = 100
	stats.SuccessfulRequests = 90
	stats.FailedRequests = 10
	stats.RequestsByModel["claude-sonnet"] = 60
	stats.RequestsByModel["claude-opus"] = 40

	clone := stats.Clone()

	// Verify values copied
	if clone.TotalRequests != 100 {
		t.Errorf("expected TotalRequests 100, got %d", clone.TotalRequests)
	}
	if clone.RequestsByModel["claude-sonnet"] != 60 {
		t.Errorf("expected claude-sonnet count 60, got %d", clone.RequestsByModel["claude-sonnet"])
	}

	// Verify independence (modifying clone doesn't affect original)
	clone.RequestsByModel["claude-sonnet"] = 999
	if stats.RequestsByModel["claude-sonnet"] != 60 {
		t.Errorf("original was modified when clone was changed")
	}
}

func TestStore_ThreadSafety(t *testing.T) {
	store := NewStore()
	var wg sync.WaitGroup

	numWriters := 10
	numReaders := 5
	eventsPerWriter := 100

	// Writers
	for i := 0; i < numWriters; i++ {
		wg.Add(1)
		go func(writerID int) {
			defer wg.Done()
			for j := 0; j < eventsPerWriter; j++ {
				event := activity.NewResponseEvent(
					"POST",
					"/v1/messages",
					"claude-sonnet",
					200,
					int64(j),
					j%2 == 0,
				)
				store.AddEvent(event)
			}
		}(i)
	}

	// Readers
	for i := 0; i < numReaders; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < eventsPerWriter; j++ {
				_ = store.GetEvents(10)
				_ = store.GetStats()
				_ = store.GetUptime()
				_ = store.EventCount()
			}
		}()
	}

	wg.Wait()

	// Verify data integrity
	stats := store.GetStats()
	expectedTotal := int64(numWriters * eventsPerWriter)
	if stats.TotalRequests != expectedTotal {
		t.Errorf("expected %d total requests, got %d", expectedTotal, stats.TotalRequests)
	}
}

func TestStore_GetStartTime(t *testing.T) {
	before := time.Now()
	store := NewStore()
	after := time.Now()

	startTime := store.GetStartTime()

	if startTime.Before(before) || startTime.After(after) {
		t.Errorf("start time %v not between %v and %v", startTime, before, after)
	}
}
