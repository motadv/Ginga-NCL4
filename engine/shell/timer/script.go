package timer

import (
	"math"
	"sync"
	"time"
)

type Script struct {
	schedule func(time.Time, float64, uint64) func()
	elapsed  func(time.Time) float64
	stamp    func() time.Time
	mu       sync.Mutex
	next     uint64
	closed   bool
	active   map[uint64]callback
}

type callback struct {
	cancel  func()
	enqueue func(ready func() bool)
}

func NewScript(schedule func(time.Time, float64, uint64) func(), elapsed func(time.Time) float64, stamp func() time.Time) *Script {
	return &Script{schedule: schedule, elapsed: elapsed, stamp: stamp, active: make(map[uint64]callback)}
}

// After implements NCLua event.timer's millisecond delay and cancellation (D.5.2 p.383).
func (s *Script) After(ms float64, enqueue func(ready func() bool)) func() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return func() {}
	}
	s.next++
	id := s.next
	cancel := s.schedule(s.Stamp(), max(ms, 0)/1000, id)
	s.active[id] = callback{cancel: cancel, enqueue: enqueue}
	return func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if c, ok := s.active[id]; ok {
			c.cancel()
			delete(s.active, id)
		}
	}
}

func (s *Script) Fire(id uint64) {
	s.mu.Lock()
	c, ok := s.active[id]
	s.mu.Unlock()
	if ok {
		c.enqueue(func() bool {
			s.mu.Lock()
			defer s.mu.Unlock()
			_, active := s.active[id]
			delete(s.active, id)
			return active
		})
	}
}

func (s *Script) Stamp() time.Time {
	if s.stamp == nil {
		return time.Time{}
	}
	return s.stamp()
}

func (s *Script) Uptime() float64 { return s.elapsed(s.Stamp()) * 1000 }

func (s *Script) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	for _, c := range s.active {
		c.cancel()
	}
	clear(s.active)
}

func NewRealtimeScript(epoch time.Time) *Script {
	s := NewScript(nil, func(at time.Time) float64 { return at.Sub(epoch).Seconds() }, time.Now)
	s.schedule = func(at time.Time, delay float64, id uint64) func() {
		t := time.AfterFunc(time.Until(at.Add(scriptDelay(delay))), func() { s.Fire(id) })
		return func() { t.Stop() }
	}
	return s
}

func scriptDelay(seconds float64) time.Duration {
	nanos := math.Round(seconds * float64(time.Second))
	switch {
	case nanos >= float64(math.MaxInt64):
		return time.Duration(math.MaxInt64)
	case nanos <= 0, math.IsNaN(nanos):
		return 0
	default:
		return time.Duration(nanos)
	}
}
