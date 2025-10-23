package main

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// Reading from a unbuffered channel blocks
func TestReadUnbufferedChannel(t *testing.T) {
	ch := make(chan int)
	assertReadBlocked(t, ch)
}

// Writing to a unbuffered channel blocks
func TestWriteUnbufferedChannel(t *testing.T) {
	ch := make(chan int)
	assertWriteBlocked(t, ch)
}

// TestUnbufferedChannel shows how to safely write and read from an unbuffered channel
func TestUnbufferedChannel(t *testing.T) {
	ch := make(chan int)

	wg := sync.WaitGroup{}
	values := []int{1, 2, 3, 4, 5}

	wg.Go(func() {
		for _, val := range values {
			ch <- val
		}
		close(ch)
	})

	wg.Go(func() {
		for val := range ch {
			assert.Contains(t, values, val)
		}
	})

	wg.Wait()
}

// Reading from a buffered and not empty channel returns the value
func TestReadBufferedAndNotEmptyChannel(t *testing.T) {
	ch := make(chan int, 1)
	ch <- 1

	assert.Equal(t, 1, <-ch)
	assert.Equal(t, 0, len(ch))
	assert.True(t, cap(ch) == 1)
}

// Reading from a nil channel blocks
func TestReadNilChannel(t *testing.T) {
	var ch chan int
	assertReadBlocked(t, ch)
}

// Reading from a buffered and empty channel blocks
func TestReadBufferedAndEmptyChannel(t *testing.T) {
	ch := make(chan int, 1)
	assertReadBlocked(t, ch)
}

// Reading from a closed channel returns the zero value and ok = false
func TestReadClosedChannel(t *testing.T) {
	ch := make(chan int)
	close(ch)

	val, ok := <-ch
	assert.Zero(t, val)
	assert.False(t, ok)
}

// Writing to a nil channel blocks
func TestWriteToNilChannel(t *testing.T) {
	var ch chan int
	assertWriteBlocked(t, ch)
}

// Writing to a buffered and full channel blocks
func TestWriteToBufferedAndFullChannel(t *testing.T) {
	ch := make(chan int, 1)
	ch <- 1
	assertWriteBlocked(t, ch)
}

// Writing to a buffered and non full channel is non blocking
func TestWriteToBufferedAndNonFullChannel(t *testing.T) {
	ch := make(chan int, 1)
	ch <- 1 // Non blocking write

	assert.Equal(t, 1, len(ch)) // Value properly written
}

// Writing to a closed channel panics
func TestWriteToClosedChannel(t *testing.T) {
	ch := make(chan int)
	close(ch)
	assert.Panics(t, func() { ch <- 1 })
}

// Closing a nil channel panics
func TestCloseNilChannel(t *testing.T) {
	var ch chan int
	assert.Panics(t, func() { close(ch) })
}

// Closing a buffered and non empty channel closes the channel and returns the values in the channel
func TestCloseBufferedAndNonEmptyChannel(t *testing.T) {
	ch := make(chan int, 5)

	values := []int{1, 2, 3}
	for _, val := range values {
		ch <- val
	}

	close(ch)

	val, ok := <-ch
	assert.True(t, ok)
	assert.Contains(t, values, val)

	for val := range ch { // Keeps reading from the channel until it's empty
		assert.Contains(t, values, val)
	}
}

// Closing a buffered and empty channel returns the zero value and ok = false when reading from the channel
func TestCloseBufferedAndEmptyChannel(t *testing.T) {
	ch := make(chan int, 1)
	close(ch)
	val, ok := <-ch
	assert.Zero(t, val)
	assert.False(t, ok)
}

// Closing a closed channel panics
func TestCloseAClosedChannel(t *testing.T) {
	ch := make(chan int)
	close(ch)
	assert.Panics(t, func() { close(ch) })
}

func assertReadBlocked(t *testing.T, ch chan int) {
	select {
	case <-ch:
		assert.Fail(t, "reading from channel should block, but it completed")
	case <-time.After(100 * time.Millisecond):
		// Expected: the read blocked and didn't complete
		// Test passes
	}
}

func assertWriteBlocked(t *testing.T, ch chan int) {
	select {
	case ch <- 1:
		assert.Fail(t, "writing to channel should block, but it completed")
	case <-time.After(100 * time.Millisecond):
		// Expected: the write blocked and didn't complete
		// Test passes
	}
}
