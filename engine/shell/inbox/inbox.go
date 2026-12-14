package inbox

import (
	"sync"
	"time"
)

// Inbox is unbounded, so a goroutine putting an input never waits on the loop taking it.
type Entry[T any] struct {
	At    time.Time
	Value T
}

type Inbox[T any] struct {
	mu      sync.Mutex
	ready   chan struct{}
	pending []Entry[T]
	closed  bool
}

func New[T any]() *Inbox[T] {
	return &Inbox[T]{ready: make(chan struct{}, 1)}
}

// Put stamps inputs under the queue lock so their times follow delivery order.
func (in *Inbox[T]) Put(values ...T) bool {
	in.mu.Lock()
	defer in.mu.Unlock()
	if in.closed {
		return false
	}
	in.append(values)
	return true
}

func (in *Inbox[T]) append(values []T) {
	for _, value := range values {
		in.pending = append(in.pending, Entry[T]{At: time.Now(), Value: value})
	}
	in.signal()
}

func (in *Inbox[T]) Take(wakeup <-chan time.Time) (Entry[T], bool) {
	notified := false
	for {
		in.mu.Lock()
		if len(in.pending) > 0 {
			next := in.pending[0]
			in.pending[0] = Entry[T]{}
			in.pending = in.pending[1:]
			in.mu.Unlock()
			return next, true
		}
		if in.closed {
			in.mu.Unlock()
			return Entry[T]{}, false
		}
		if notified {
			at := time.Now()
			in.mu.Unlock()
			return Entry[T]{At: at}, true
		}
		in.mu.Unlock()
		select {
		case <-in.ready:
		case <-wakeup:
			notified = true
		}
	}
}

func (in *Inbox[T]) Close(final ...T) {
	in.mu.Lock()
	defer in.mu.Unlock()
	if !in.closed {
		in.closed = true
		in.append(final)
	}
}

func (in *Inbox[T]) signal() {
	select {
	case in.ready <- struct{}{}:
	default:
	}
}
