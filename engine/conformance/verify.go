package conformance

import (
	"fmt"
	"reflect"

	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
)

// call holds a Kernel call to its contract: it leaves its State as it was and a repeat from a copy gives the same result.
func (s *steppedSession) call(f func(kernel.State) (kernel.State, boundary.Output)) boundary.Output {
	if s.unverified {
		next, out := f(s.state)
		s.state = next
		return out
	}
	before := s.state.Snapshot()
	port := &recordedPort{real: s.state.Assessment()}
	given := s.state
	if port.real != nil {
		given = given.WithAssessment(port.ask)
	}
	next, out := f(given)
	if !given.Same(before) {
		s.violate("the call changed the State it was given")
	}
	again := before
	if port.real != nil {
		again = again.WithAssessment(port.replay())
	}
	next2, out2 := f(again)
	switch {
	case port.mismatch == "" && port.next != len(port.asked):
		s.violate("the repeat asked fewer assessment questions than the first call")
	case port.mismatch != "":
		s.violate("the repeat's assessment differs: " + port.mismatch)
	case !next.Same(next2):
		s.violate("the repeat reached a different State at " + next.Diff(next2))
	case !reflect.DeepEqual(out, out2):
		s.violate("the repeat produced different outputs")
	}
	s.state = next.WithAssessment(port.real)
	return out
}

func (s *steppedSession) violate(what string) {
	s.violations = append(s.violations, fmt.Errorf("kernel contract: %s", what))
}

// recordedPort asks the real synchronous assessment port once and answers every repeat from the record,
// so a repeat never reaches the Shell's script host again.
type recordedPort struct {
	real      boundary.Assessment
	asked     []boundary.ScriptAssessment
	answered  []assessed
	mismatch  string
	next      int
	replaying bool
}

type assessed struct {
	value string
	ok    bool
}

func (p *recordedPort) ask(q boundary.ScriptAssessment) (string, bool) {
	if p.replaying {
		return p.answer(q)
	}
	var value string
	var ok bool
	if p.real != nil {
		value, ok = p.real(q)
	}
	p.asked, p.answered = append(p.asked, q), append(p.answered, assessed{value, ok})
	return value, ok
}

func (p *recordedPort) replay() boundary.Assessment {
	p.replaying, p.next = true, 0
	return p.ask
}

func (p *recordedPort) answer(q boundary.ScriptAssessment) (string, bool) {
	if p.next >= len(p.asked) || !reflect.DeepEqual(p.asked[p.next], q) {
		if p.mismatch == "" {
			p.mismatch = fmt.Sprintf("question %d was %+v", p.next+1, q)
		}
		return "", false
	}
	a := p.answered[p.next]
	p.next++
	return a.value, a.ok
}
