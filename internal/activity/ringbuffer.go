package activity

import (
	"sync"
)

// RingBuffer is a thread-safe, fixed-size circular buffer.
// When the buffer is full, new elements overwrite the oldest ones.
type RingBuffer[T any] struct {
	mu       sync.RWMutex
	data     []T
	capacity int
	head     int  // Points to the next write position
	tail     int  // Points to the oldest element
	full     bool // Indicates if the buffer has wrapped around
}

// NewRingBuffer creates a new RingBuffer with the specified capacity.
func NewRingBuffer[T any](capacity int) *RingBuffer[T] {
	if capacity <= 0 {
		capacity = 1
	}
	return &RingBuffer[T]{
		data:     make([]T, capacity),
		capacity: capacity,
		head:     0,
		tail:     0,
		full:     false,
	}
}

// Push adds an element to the buffer. If the buffer is full, the oldest element is overwritten.
func (rb *RingBuffer[T]) Push(item T) {
	rb.mu.Lock()
	defer rb.mu.Unlock()

	rb.data[rb.head] = item
	rb.head = (rb.head + 1) % rb.capacity

	if rb.full {
		// Move tail forward since we overwrote the oldest element
		rb.tail = (rb.tail + 1) % rb.capacity
	}

	if rb.head == rb.tail {
		rb.full = true
	}
}

// GetAll returns all elements in the buffer in order from oldest to newest.
func (rb *RingBuffer[T]) GetAll() []T {
	rb.mu.RLock()
	defer rb.mu.RUnlock()

	return rb.getAllUnsafe()
}

// getAllUnsafe returns all elements without locking (caller must hold lock).
func (rb *RingBuffer[T]) getAllUnsafe() []T {
	length := rb.lenUnsafe()
	if length == 0 {
		return []T{}
	}

	result := make([]T, length)

	if rb.full || rb.head > rb.tail {
		// Elements are contiguous or buffer is full
		if rb.full {
			// Copy from tail to end, then from start to head
			n := copy(result, rb.data[rb.tail:])
			copy(result[n:], rb.data[:rb.head])
		} else {
			// Elements are contiguous from tail to head
			copy(result, rb.data[rb.tail:rb.head])
		}
	} else if rb.head < rb.tail {
		// Buffer has wrapped: tail to end, then start to head
		n := copy(result, rb.data[rb.tail:])
		copy(result[n:], rb.data[:rb.head])
	}

	return result
}

// GetLast returns the last n elements from the buffer (newest first).
func (rb *RingBuffer[T]) GetLast(n int) []T {
	rb.mu.RLock()
	defer rb.mu.RUnlock()

	all := rb.getAllUnsafe()
	if n <= 0 || len(all) == 0 {
		return []T{}
	}

	if n > len(all) {
		n = len(all)
	}

	// Return newest elements (from end of all slice)
	result := make([]T, n)
	for i := 0; i < n; i++ {
		result[i] = all[len(all)-1-i]
	}

	return result
}

// Clear removes all elements from the buffer.
func (rb *RingBuffer[T]) Clear() {
	rb.mu.Lock()
	defer rb.mu.Unlock()

	rb.head = 0
	rb.tail = 0
	rb.full = false
	// Zero out the slice to allow GC of referenced objects
	var zero T
	for i := range rb.data {
		rb.data[i] = zero
	}
}

// Len returns the number of elements in the buffer.
func (rb *RingBuffer[T]) Len() int {
	rb.mu.RLock()
	defer rb.mu.RUnlock()

	return rb.lenUnsafe()
}

// lenUnsafe returns the length without locking (caller must hold lock).
func (rb *RingBuffer[T]) lenUnsafe() int {
	if rb.full {
		return rb.capacity
	}

	if rb.head >= rb.tail {
		return rb.head - rb.tail
	}

	return rb.capacity - rb.tail + rb.head
}

// Capacity returns the maximum capacity of the buffer.
func (rb *RingBuffer[T]) Capacity() int {
	return rb.capacity
}

// IsEmpty returns true if the buffer contains no elements.
func (rb *RingBuffer[T]) IsEmpty() bool {
	rb.mu.RLock()
	defer rb.mu.RUnlock()

	return !rb.full && rb.head == rb.tail
}

// IsFull returns true if the buffer is at capacity.
func (rb *RingBuffer[T]) IsFull() bool {
	rb.mu.RLock()
	defer rb.mu.RUnlock()

	return rb.full
}

// Peek returns the oldest element without removing it.
// Returns the zero value and false if the buffer is empty.
func (rb *RingBuffer[T]) Peek() (T, bool) {
	rb.mu.RLock()
	defer rb.mu.RUnlock()

	var zero T
	if !rb.full && rb.head == rb.tail {
		return zero, false
	}

	return rb.data[rb.tail], true
}

// PeekNewest returns the newest element without removing it.
// Returns the zero value and false if the buffer is empty.
func (rb *RingBuffer[T]) PeekNewest() (T, bool) {
	rb.mu.RLock()
	defer rb.mu.RUnlock()

	var zero T
	if !rb.full && rb.head == rb.tail {
		return zero, false
	}

	// Head points to next write position, so newest is at head-1
	newestIdx := rb.head - 1
	if newestIdx < 0 {
		newestIdx = rb.capacity - 1
	}

	return rb.data[newestIdx], true
}
