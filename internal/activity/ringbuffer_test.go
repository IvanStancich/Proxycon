package activity

import (
	"sync"
	"testing"
)

func TestNewRingBuffer(t *testing.T) {
	t.Run("creates buffer with specified capacity", func(t *testing.T) {
		rb := NewRingBuffer[int](10)
		if rb.Capacity() != 10 {
			t.Errorf("expected capacity 10, got %d", rb.Capacity())
		}
		if rb.Len() != 0 {
			t.Errorf("expected length 0, got %d", rb.Len())
		}
	})

	t.Run("handles zero capacity", func(t *testing.T) {
		rb := NewRingBuffer[int](0)
		if rb.Capacity() != 1 {
			t.Errorf("expected capacity 1 for zero input, got %d", rb.Capacity())
		}
	})

	t.Run("handles negative capacity", func(t *testing.T) {
		rb := NewRingBuffer[int](-5)
		if rb.Capacity() != 1 {
			t.Errorf("expected capacity 1 for negative input, got %d", rb.Capacity())
		}
	})
}

func TestRingBuffer_Push(t *testing.T) {
	t.Run("pushes elements correctly", func(t *testing.T) {
		rb := NewRingBuffer[int](5)
		rb.Push(1)
		rb.Push(2)
		rb.Push(3)

		if rb.Len() != 3 {
			t.Errorf("expected length 3, got %d", rb.Len())
		}

		all := rb.GetAll()
		expected := []int{1, 2, 3}
		if len(all) != len(expected) {
			t.Fatalf("expected %d elements, got %d", len(expected), len(all))
		}
		for i, v := range expected {
			if all[i] != v {
				t.Errorf("at index %d: expected %d, got %d", i, v, all[i])
			}
		}
	})

	t.Run("overwrites oldest when full", func(t *testing.T) {
		rb := NewRingBuffer[int](3)
		rb.Push(1)
		rb.Push(2)
		rb.Push(3)
		rb.Push(4) // Should overwrite 1
		rb.Push(5) // Should overwrite 2

		if rb.Len() != 3 {
			t.Errorf("expected length 3, got %d", rb.Len())
		}

		all := rb.GetAll()
		expected := []int{3, 4, 5}
		if len(all) != len(expected) {
			t.Fatalf("expected %d elements, got %d", len(expected), len(all))
		}
		for i, v := range expected {
			if all[i] != v {
				t.Errorf("at index %d: expected %d, got %d", i, v, all[i])
			}
		}
	})
}

func TestRingBuffer_GetAll(t *testing.T) {
	t.Run("returns empty slice for empty buffer", func(t *testing.T) {
		rb := NewRingBuffer[int](5)
		all := rb.GetAll()
		if len(all) != 0 {
			t.Errorf("expected empty slice, got %d elements", len(all))
		}
	})

	t.Run("returns elements in order", func(t *testing.T) {
		rb := NewRingBuffer[string](5)
		rb.Push("a")
		rb.Push("b")
		rb.Push("c")

		all := rb.GetAll()
		expected := []string{"a", "b", "c"}
		for i, v := range expected {
			if all[i] != v {
				t.Errorf("at index %d: expected %s, got %s", i, v, all[i])
			}
		}
	})

	t.Run("returns elements in order after wrap", func(t *testing.T) {
		rb := NewRingBuffer[int](3)
		for i := 1; i <= 7; i++ {
			rb.Push(i)
		}

		all := rb.GetAll()
		expected := []int{5, 6, 7}
		if len(all) != len(expected) {
			t.Fatalf("expected %d elements, got %d", len(expected), len(all))
		}
		for i, v := range expected {
			if all[i] != v {
				t.Errorf("at index %d: expected %d, got %d", i, v, all[i])
			}
		}
	})
}

func TestRingBuffer_GetLast(t *testing.T) {
	t.Run("returns last n elements newest first", func(t *testing.T) {
		rb := NewRingBuffer[int](10)
		for i := 1; i <= 5; i++ {
			rb.Push(i)
		}

		last := rb.GetLast(3)
		expected := []int{5, 4, 3}
		if len(last) != len(expected) {
			t.Fatalf("expected %d elements, got %d", len(expected), len(last))
		}
		for i, v := range expected {
			if last[i] != v {
				t.Errorf("at index %d: expected %d, got %d", i, v, last[i])
			}
		}
	})

	t.Run("returns all if n exceeds length", func(t *testing.T) {
		rb := NewRingBuffer[int](10)
		rb.Push(1)
		rb.Push(2)

		last := rb.GetLast(10)
		if len(last) != 2 {
			t.Errorf("expected 2 elements, got %d", len(last))
		}
	})

	t.Run("returns empty slice for zero n", func(t *testing.T) {
		rb := NewRingBuffer[int](5)
		rb.Push(1)

		last := rb.GetLast(0)
		if len(last) != 0 {
			t.Errorf("expected empty slice, got %d elements", len(last))
		}
	})

	t.Run("returns empty slice for empty buffer", func(t *testing.T) {
		rb := NewRingBuffer[int](5)

		last := rb.GetLast(3)
		if len(last) != 0 {
			t.Errorf("expected empty slice, got %d elements", len(last))
		}
	})
}

func TestRingBuffer_Clear(t *testing.T) {
	t.Run("clears all elements", func(t *testing.T) {
		rb := NewRingBuffer[int](5)
		rb.Push(1)
		rb.Push(2)
		rb.Push(3)

		rb.Clear()

		if rb.Len() != 0 {
			t.Errorf("expected length 0 after clear, got %d", rb.Len())
		}
		if !rb.IsEmpty() {
			t.Error("expected buffer to be empty after clear")
		}
	})

	t.Run("can push after clear", func(t *testing.T) {
		rb := NewRingBuffer[int](3)
		rb.Push(1)
		rb.Push(2)
		rb.Clear()
		rb.Push(10)

		if rb.Len() != 1 {
			t.Errorf("expected length 1, got %d", rb.Len())
		}
		all := rb.GetAll()
		if len(all) != 1 || all[0] != 10 {
			t.Errorf("expected [10], got %v", all)
		}
	})
}

func TestRingBuffer_Len(t *testing.T) {
	t.Run("returns correct length", func(t *testing.T) {
		rb := NewRingBuffer[int](5)

		if rb.Len() != 0 {
			t.Errorf("expected 0, got %d", rb.Len())
		}

		rb.Push(1)
		if rb.Len() != 1 {
			t.Errorf("expected 1, got %d", rb.Len())
		}

		rb.Push(2)
		rb.Push(3)
		if rb.Len() != 3 {
			t.Errorf("expected 3, got %d", rb.Len())
		}
	})

	t.Run("capped at capacity", func(t *testing.T) {
		rb := NewRingBuffer[int](3)
		for i := 0; i < 10; i++ {
			rb.Push(i)
		}

		if rb.Len() != 3 {
			t.Errorf("expected 3 (capacity), got %d", rb.Len())
		}
	})
}

func TestRingBuffer_IsEmpty(t *testing.T) {
	rb := NewRingBuffer[int](5)

	if !rb.IsEmpty() {
		t.Error("expected empty buffer to return true")
	}

	rb.Push(1)
	if rb.IsEmpty() {
		t.Error("expected non-empty buffer to return false")
	}

	rb.Clear()
	if !rb.IsEmpty() {
		t.Error("expected cleared buffer to return true")
	}
}

func TestRingBuffer_IsFull(t *testing.T) {
	rb := NewRingBuffer[int](3)

	if rb.IsFull() {
		t.Error("expected non-full buffer to return false")
	}

	rb.Push(1)
	rb.Push(2)
	if rb.IsFull() {
		t.Error("expected non-full buffer to return false")
	}

	rb.Push(3)
	if !rb.IsFull() {
		t.Error("expected full buffer to return true")
	}

	rb.Push(4) // Overwrite
	if !rb.IsFull() {
		t.Error("expected buffer to remain full after overwrite")
	}
}

func TestRingBuffer_Peek(t *testing.T) {
	t.Run("returns oldest element", func(t *testing.T) {
		rb := NewRingBuffer[int](5)
		rb.Push(10)
		rb.Push(20)
		rb.Push(30)

		val, ok := rb.Peek()
		if !ok {
			t.Error("expected ok to be true")
		}
		if val != 10 {
			t.Errorf("expected 10, got %d", val)
		}

		// Peek should not remove
		if rb.Len() != 3 {
			t.Errorf("expected length 3, got %d", rb.Len())
		}
	})

	t.Run("returns false for empty buffer", func(t *testing.T) {
		rb := NewRingBuffer[int](5)

		_, ok := rb.Peek()
		if ok {
			t.Error("expected ok to be false for empty buffer")
		}
	})

	t.Run("returns oldest after wrap", func(t *testing.T) {
		rb := NewRingBuffer[int](3)
		rb.Push(1)
		rb.Push(2)
		rb.Push(3)
		rb.Push(4) // Overwrites 1

		val, ok := rb.Peek()
		if !ok || val != 2 {
			t.Errorf("expected 2, got %d (ok=%v)", val, ok)
		}
	})
}

func TestRingBuffer_PeekNewest(t *testing.T) {
	t.Run("returns newest element", func(t *testing.T) {
		rb := NewRingBuffer[int](5)
		rb.Push(10)
		rb.Push(20)
		rb.Push(30)

		val, ok := rb.PeekNewest()
		if !ok {
			t.Error("expected ok to be true")
		}
		if val != 30 {
			t.Errorf("expected 30, got %d", val)
		}
	})

	t.Run("returns false for empty buffer", func(t *testing.T) {
		rb := NewRingBuffer[int](5)

		_, ok := rb.PeekNewest()
		if ok {
			t.Error("expected ok to be false for empty buffer")
		}
	})

	t.Run("returns newest after wrap", func(t *testing.T) {
		rb := NewRingBuffer[int](3)
		rb.Push(1)
		rb.Push(2)
		rb.Push(3)
		rb.Push(4)

		val, ok := rb.PeekNewest()
		if !ok || val != 4 {
			t.Errorf("expected 4, got %d (ok=%v)", val, ok)
		}
	})
}

func TestRingBuffer_ThreadSafety(t *testing.T) {
	rb := NewRingBuffer[int](100)
	var wg sync.WaitGroup
	numWriters := 10
	numReaders := 5
	writesPerWriter := 100

	// Start writers
	for i := 0; i < numWriters; i++ {
		wg.Add(1)
		go func(writerID int) {
			defer wg.Done()
			for j := 0; j < writesPerWriter; j++ {
				rb.Push(writerID*1000 + j)
			}
		}(i)
	}

	// Start readers
	for i := 0; i < numReaders; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < writesPerWriter; j++ {
				_ = rb.GetAll()
				_ = rb.Len()
				_ = rb.GetLast(10)
				_, _ = rb.Peek()
				_, _ = rb.PeekNewest()
			}
		}()
	}

	wg.Wait()

	// Buffer should be full and have valid data
	if rb.Len() != 100 {
		t.Errorf("expected buffer to be full with 100 elements, got %d", rb.Len())
	}
}

func TestRingBuffer_WithActivityEvents(t *testing.T) {
	rb := NewRingBuffer[*ActivityEvent](5)

	// Push some events
	rb.Push(NewRequestEvent("POST", "/v1/messages", "claude-sonnet", true))
	rb.Push(NewResponseEvent("POST", "/v1/messages", "claude-sonnet", 200, 1500, true))
	rb.Push(NewErrorEvent("POST", "/v1/messages", "claude-opus", "timeout", false))

	all := rb.GetAll()
	if len(all) != 3 {
		t.Fatalf("expected 3 events, got %d", len(all))
	}

	// Verify order
	if all[0].Type != EventTypeRequest {
		t.Errorf("expected first event to be request, got %s", all[0].Type)
	}
	if all[1].Type != EventTypeResponse {
		t.Errorf("expected second event to be response, got %s", all[1].Type)
	}
	if all[2].Type != EventTypeError {
		t.Errorf("expected third event to be error, got %s", all[2].Type)
	}
}
