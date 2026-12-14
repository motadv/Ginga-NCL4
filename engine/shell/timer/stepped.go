package timer

import (
	"sync"
	"time"
)

type Stepped struct {
	mu      sync.Mutex
	epoch   time.Time
	now     time.Time
	next    uint64
	pending map[uint64]scriptTask
}

type scriptTask struct {
	due  time.Time
	fire func()
}

func NewStepped(epoch time.Time) *Stepped {
	return &Stepped{epoch: epoch, now: epoch, pending: make(map[uint64]scriptTask)}
}

func (s *Stepped) NewScript() *Script {
	clock := func() time.Time {
		s.mu.Lock()
		defer s.mu.Unlock()
		return s.now
	}
	script := NewScript(nil, func(at time.Time) float64 { return at.Sub(s.epoch).Seconds() }, clock)
	script.schedule = func(at time.Time, seconds float64, id uint64) func() {
		s.mu.Lock()
		s.next++
		token := s.next
		s.pending[token] = scriptTask{due: at.Add(scriptDelay(seconds)), fire: func() { script.Fire(id) }}
		s.mu.Unlock()
		return func() {
			s.mu.Lock()
			defer s.mu.Unlock()
			delete(s.pending, token)
		}
	}
	return script
}

func (s *Stepped) NextDue() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, next := s.earliest()
	return next.due
}

func (s *Stepped) earliest() (uint64, scriptTask) {
	var token uint64
	var next scriptTask
	for id, task := range s.pending {
		if token == 0 || task.due.Before(next.due) || (task.due.Equal(next.due) && id < token) {
			token, next = id, task
		}
	}
	return token, next
}

func (s *Stepped) StepTo(at time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.now = at
}

func (s *Stepped) ExpireNext() {
	s.mu.Lock()
	token, next := s.earliest()
	delete(s.pending, token)
	s.mu.Unlock()
	if token != 0 {
		next.fire()
	}
}
