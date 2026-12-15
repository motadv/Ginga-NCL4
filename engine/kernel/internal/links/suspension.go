package links

import (
	"maps"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/document"
)

// suspension keeps a context's Links from evaluating while it is paused or being stopped (A.4.3.4–7 p.186).
type suspension struct {
	// stopping counts the stops or aborts of a context still under way, as one may run inside another.
	stopping map[string]int
	// drops lets a Trigger skip Links whose context was dropped after it began.
	drops     uint64
	droppedAt map[string]uint64
}

func (s suspension) copy() suspension {
	s.stopping, s.droppedAt = maps.Clone(s.stopping), maps.Clone(s.droppedAt)
	return s
}

// suspended reads a Link's owner and every context around it, as a pause or stop of any of them reaches its Links.
func (s State) suspended(owner *document.Node) bool {
	for k := owner; k != nil; k = k.Parent {
		if _, paused := s.held[k.Path]; paused || s.stopping[k.Path] > 0 {
			return true
		}
	}
	return false
}

// droppedSince catches a context dropped by an earlier Link's actions during the same Trigger's dispatch.
func (s State) droppedSince(owner *document.Node, dropsBefore uint64) bool {
	return s.droppedAt[owner.Path] > dropsBefore
}

// A context ending by derivation instructs nothing, so its Links keep their delays (A.4.3.4–7 p.186).
func (s State) instructed(v Reader, r boundary.ActionInstructed) State {
	if r.Node == nil || !r.Node.IsComposite() {
		return s
	}
	switch {
	case r.Action == document.Pause:
		if v.CompositeState(r.Node) == document.StateOccurring {
			return s.hold(v, r.Node)
		}
	case dropsLinks(r.Action):
		return s.dropContext(r.Node)
	}
	return s
}

func (s State) cascadeEnded(v Reader, r boundary.CascadeEnded) State {
	if r.Node == nil || !r.Node.IsComposite() {
		return s
	}
	switch {
	case r.Action == document.Resume:
		return s.release(v, r.Node)
	case dropsLinks(r.Action):
		return s.endDrop(r.Node)
	}
	return s
}

// A derived resume or stop ends a held context's pause, while a context nothing held keeps its delays (A.4.3.4–7 p.186).
func (s State) derived(v Reader, r boundary.ActionDerived) State {
	if r.Node == nil || !r.Node.IsComposite() {
		return s
	}
	if r.Action == document.Resume || r.Action == document.Stop {
		return s.release(v, r.Node)
	}
	return s
}

// A.4.3.4–5 p.186: a stop or abort suspends the composition's Links being evaluated, which then start over.
func dropsLinks(action document.Action) bool {
	return action == document.Stop || action == document.Abort
}

// dropContext marks the context stopping until its cascade ends, so the stop's own cascade fires none of its Links.
func (s State) dropContext(ctx *document.Node) State {
	s.drops++
	forEachComposite(ctx, func(k *document.Node) {
		delete(s.held, k.Path)
		s.droppedAt[k.Path] = s.drops
		for _, l := range k.Links {
			s.drop(refOf(k, l))
		}
	})
	s.stopping[ctx.Path]++
	return s
}

func (s State) endDrop(ctx *document.Node) State {
	if s.stopping[ctx.Path] == 0 {
		return s
	}
	if s.stopping[ctx.Path]--; s.stopping[ctx.Path] == 0 {
		delete(s.stopping, ctx.Path)
	}
	return s
}

func (s *State) forgetContext(path string) {
	delete(s.held, path)
	delete(s.stopping, path)
	delete(s.droppedAt, path)
}
