package contenttime

import (
	"time"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/view"
	"ncl4/engine/ncl/document"
)

// slot keeps a node's presentation repetitions apart from each property's attribution ones, as each event has its own (A.3.9 p.126).
type slot struct {
	path     string
	property document.Anchor
}

func slotOf(path string, event document.EventKey) slot {
	if event.EventType == document.EventTypeAttribution {
		return slot{path: path, property: event.Anchor}
	}
	return slot{path: path}
}

// repetition's delay runs on the application's clock, not a playhead, so only a pause on its node holds it (A.3.9 p.127).
type repetition struct {
	event       document.EventKey
	repetitions int
	delay       boundary.Seconds
	restart     boundary.Restart
	pending     bool
	held        bool
	due         time.Time
	heldFor     time.Duration
	scheduled   uint64
	seq         uint64
}

func (s *State) repeat(v view.Presentation, req boundary.Request) {
	switch r := req.(type) {
	case boundary.SetContentRepetitions:
		s.repeats[slotOf(r.Path, r.Event)] = repetition{event: r.Event, repetitions: r.Repetitions, delay: r.Delay, restart: r.Restart}
	case boundary.Transitioned:
		s.transitioned(v, r)
	case boundary.ActionInstructed:
		s.actionInstructed(v, r)
	case boundary.CascadeEnded:
		if r.Node != nil && r.Action == document.Resume {
			s.releaseDescendants(v, r.Node)
		}
	case boundary.ActionDerived:
		s.actionDerived(v, r)
	case boundary.DocumentStopped:
		for at, rep := range s.repeats {
			s.repeats[at] = rep.dropped()
		}
		clear(s.heldRestarts)
	case boundary.DocumentStarted:
		clear(s.repeats)
		clear(s.heldRestarts)
	}
}

func (s *State) transitioned(v view.Presentation, r boundary.Transitioned) {
	if r.Event == lambdaEvent {
		switch r.Action {
		case document.Start:
			s.instruct(v, slot{path: r.Path}, document.Start)
		case document.Stop, document.Abort:
			for at, rep := range s.repeats {
				if at.path == r.Path && at.property != "" {
					rep.repetitions = 0
					s.repeats[at] = rep.dropped()
				}
			}
			if r.Action == document.Abort {
				s.instruct(v, slot{path: r.Path}, document.Abort)
			}
		}
	}
	at := slotOf(r.Path, r.Event)
	if r.Event.EventType == document.EventTypeAttribution && r.Transition == document.TransitionAborts {
		if rep, ok := s.repeats[at]; ok && rep.event == r.Event {
			rep.repetitions = 0
			s.repeats[at] = rep.dropped()
		}
		return
	}
	consumes := (r.Event.EventType == document.EventTypeAttribution && s.attributionEnds(v, r)) ||
		(r.Event.EventType == document.EventTypePresentation && r.Transition == document.TransitionStops && s.isMainEvent(v, r.Path, r.Event))
	if !consumes {
		return
	}
	rep, ok := s.repeats[at]
	if !ok || rep.event != r.Event || rep.repetitions == 0 || rep.restart == nil || rep.pending {
		return
	}
	if rep.repetitions != document.RepeatIndefinite {
		rep.repetitions--
	}
	rep.pending, rep.due = true, v.Now().Add(rep.delay.Duration())
	s.repeats[at] = s.queuedNow(v, rep)
}

// attributionEnds says the set is done, so its next repetition may wait: at its starts, or at the stops of a Gradual attribution's change (A.4.2.6 p.182).
func (s *State) attributionEnds(v view.Presentation, r boundary.Transitioned) bool {
	assign, _ := s.repeats[slotOf(r.Path, r.Event)].restart.(boundary.RestartAssign)
	gradual := assign.Duration > 0
	switch r.Transition {
	case document.TransitionStarts:
		return !gradual || v.FiresThrough(r.Path, r.Event)
	case document.TransitionStops:
		return gradual
	}
	return false
}

func (s *State) isMainEvent(v view.Presentation, path string, key document.EventKey) bool {
	if n := v.Node(path); n != nil && n.Media != nil {
		return key == anchorKey(s.presentedMain[path])
	}
	return key == lambdaEvent
}

func (s *State) actionInstructed(v view.Presentation, r boundary.ActionInstructed) {
	if r.Node == nil {
		return
	}
	if r.Node.Path != "" {
		s.instruct(v, slot{path: r.Node.Path}, r.Action)
	}
	if !r.Node.IsComposite() {
		return
	}
	switch r.Action {
	case document.Pause:
		s.holdDescendants(v, r.Node)
	case document.Stop, document.Abort:
		s.dropHeldUnder(v, r.Node, r.Action)
	}
}

func (s *State) actionDerived(v view.Presentation, r boundary.ActionDerived) {
	if r.Node == nil {
		return
	}
	if r.Node.Path != "" {
		s.instruct(v, slot{path: r.Node.Path}, r.Action)
	}
	if r.Node.IsComposite() && (r.Action == document.Resume || r.Action == document.Stop) {
		s.releaseDescendants(v, r.Node)
	}
}

func (s *State) holdDescendants(v view.Presentation, node *document.Node) {
	if _, already := s.heldRestarts[node.Path]; already {
		return
	}
	var held []string
	var walk func(n *document.Node)
	walk = func(n *document.Node) {
		for _, child := range selectedChildren(v, n) {
			if v.StateOfEvent(child.Path, lambdaEvent) != document.StateSleeping {
				continue
			}
			at := slot{path: child.Path}
			if rep := s.repeats[at]; rep.pending && !rep.held {
				s.instruct(v, at, document.Pause)
				held = append(held, child.Path)
			}
			if !child.PresentsContent() {
				walk(child)
			}
		}
	}
	walk(node)
	if len(held) > 0 {
		s.heldRestarts[node.Path] = held
	}
}

func (s *State) releaseDescendants(v view.Presentation, node *document.Node) {
	s.instructHeld(v, node.Path, document.Resume)
}

func (s *State) dropHeldUnder(v view.Presentation, node *document.Node, action document.Action) {
	node.Walk(func(n *document.Node) {
		if n.IsComposite() {
			s.instructHeld(v, n.Path, action)
		}
	})
}

func (s *State) instructHeld(v view.Presentation, compositePath string, action document.Action) {
	paths, ok := s.heldRestarts[compositePath]
	if !ok {
		return
	}
	delete(s.heldRestarts, compositePath)
	for _, path := range paths {
		s.instruct(v, slot{path: path}, action)
	}
}

func selectedChildren(v view.Presentation, node *document.Node) []*document.Node {
	if node.Type == document.NodeSwitch {
		if sel := v.Member(node); sel != nil {
			return []*document.Node{sel}
		}
		return nil
	}
	return node.Children
}

// instruct follows A.4.2.2–A.4.2.6: a start, stop or abort drops a pending restart, a pause holds what its delay has left.
func (s *State) instruct(v view.Presentation, at slot, a document.Action) {
	rep, ok := s.repeats[at]
	if !ok {
		return
	}
	if a == document.Abort {
		rep.repetitions = 0
	}
	if rep.pending {
		switch a {
		case document.Start, document.Stop, document.Abort:
			rep = rep.dropped()
		case document.Pause:
			if !rep.held {
				rep.held, rep.heldFor = true, rep.due.Sub(v.Now())
			}
		case document.Resume:
			if rep.held {
				rep.held, rep.due = false, v.Now().Add(rep.heldFor)
				rep = s.queuedNow(v, rep)
			}
		}
	}
	s.repeats[at] = rep
}

// queuedNow places the delay after the timers already scheduled, as a timer scheduled now would be.
func (s *State) queuedNow(v view.Presentation, rep repetition) repetition {
	s.seq++
	rep.scheduled, rep.seq = v.WorkScheduled(), s.seq
	return rep
}

func (rep repetition) dropped() repetition {
	rep.pending, rep.held, rep.heldFor = false, false, 0
	return rep
}

// timer names a repetition's Reaction in its Cause, which the Reaction's Metric reports.
func (at slot) timer() (string, string) {
	if at.property != "" {
		return "set-repeat", at.path + "#" + string(at.property)
	}
	return "repeat", at.path
}

func (s State) Repetitions(path string) int {
	return s.repeats[slot{path: path}].repetitions
}
