// Package gradualattributions is the Gradual attributions Kernel module: it keeps when each running change ends, never its value (ADR gradual-attribution).
package gradualattributions

import (
	"slices"
	"time"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/view"
	"ncl4/engine/ncl/document"
)

// change names one attribution event, as a property has one change running at a time (Table A.22: no start from occurring).
type change struct {
	path     string
	property document.Anchor
}

type end struct {
	change
	due       time.Time
	scheduled uint64
}

// State holds one due end per running change, by due time and then by when it was scheduled.
type State struct {
	ends []end
}

func Open() State { return State{} }

func (s State) Copy() State {
	s.ends = slices.Clone(s.ends)
	return s
}

// Next is the first change due to end, for the composer to order it against the other modules' work.
func (s State) Next() (boundary.GradualDue, bool) {
	if len(s.ends) == 0 {
		return boundary.GradualDue{}, false
	}
	e := s.ends[0]
	return boundary.GradualDue{Due: e.due, Scheduled: e.scheduled, Path: e.path, Property: e.property}, true
}

func Handle(v view.Presentation, s *State, req boundary.Request) []boundary.Request {
	switch r := req.(type) {
	case boundary.GradualAttributionStarted:
		if !r.OnDevice {
			s.schedule(v, change{r.Path, r.Property}, r.Due)
		}
	case boundary.GradualAttributionResumed:
		if !r.OnDevice {
			s.schedule(v, change{r.Path, r.Property}, r.Due)
		}
	case boundary.GradualAttributionPaused:
		s.drop(change{r.Path, r.Property})
	case boundary.GradualAttributionEnded:
		s.drop(change{r.Path, r.Property})
	case boundary.GradualAttributionElapsed:
		return s.elapse()
	case boundary.StructureRevised:
		for _, n := range r.RemovedNodes {
			n.Walk(func(removed *document.Node) {
				s.ends = slices.DeleteFunc(s.ends, func(e end) bool { return e.path == removed.Path })
			})
		}
	case boundary.DocumentStarted:
		s.ends = nil
	}
	return nil
}

// schedule never writes into the ends' array, which an earlier State may still hold.
func (s *State) schedule(v view.Presentation, c change, due time.Time) {
	s.drop(c)
	i := len(s.ends)
	for i > 0 && s.ends[i-1].due.After(due) {
		i--
	}
	s.ends = slices.Insert(slices.Clip(s.ends), i, end{change: c, due: due, scheduled: v.WorkScheduled()})
}

func (s *State) drop(c change) {
	s.ends = slices.DeleteFunc(slices.Clone(s.ends), func(e end) bool { return e.change == c })
}

func (s *State) elapse() []boundary.Request {
	if len(s.ends) == 0 {
		return nil
	}
	e := s.ends[0]
	s.ends = slices.Clone(s.ends[1:])
	return []boundary.Request{boundary.EndGradualAttribution{Path: e.path, Property: e.property}}
}
