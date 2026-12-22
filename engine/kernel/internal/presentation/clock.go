package presentation

import "time"

type clockState struct {
	epoch time.Time
	now   time.Time
	next  uint64
}

type clock struct {
	*clockState
}

func (s clockState) copy() clockState { return s }

// reserve counts work another module schedules now, so work due at one instant runs in the order it was scheduled.
func (s *clock) reserve() { s.next++ }

func (s *clock) Instant() time.Time {
	return s.now
}

func (s *clock) initialize(at time.Time) {
	if s.epoch.IsZero() {
		s.epoch, s.now = at, at
	}
}

func (s *clock) AdvanceTo(target time.Time) {
	if s.epoch.IsZero() {
		s.epoch = target
	}
	if target.Before(s.now) {
		target = s.now
	}
	s.now = target
}

func (c *Control) AdvanceTo(at time.Time) {
	c.clock.AdvanceTo(at)
	c.now = c.clock.Instant()
}

// setBack runs the clock from at again, as only a document starting in the past asks for (A.3.22.2 Table A.38).
func (c *Control) setBack(at time.Time) {
	c.clock.now = at
	c.now = at
}
