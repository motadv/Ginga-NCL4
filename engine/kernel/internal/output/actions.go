package output

import (
	"maps"

	"ncl4/engine/kernel/boundary"
)

type presentationChange struct {
	before, after string
	start, last   int
}

// A start rebuilds the Player's presentation, while a start ended in the same Reaction presents nothing (#533).
func netActions(messages []boundary.Message, frozen map[string]bool) ([]boundary.Message, map[string]bool) {
	next := maps.Clone(frozen)
	changes := map[string]presentationChange{}
	for i, m := range messages {
		a, ok := m.(boundary.PlayerAction)
		if !ok || a.At.Event != boundary.PresentationEvent {
			continue
		}
		c, ok := changes[a.At.Path]
		if !ok {
			before := boundary.StateOccurring
			switch {
			case frozen[a.At.Path]:
				before = boundary.StateFrozen
			case a.Action == boundary.ActStart:
				before = boundary.StateSleeping
			case a.Action == boundary.ActResume:
				before = boundary.StatePaused
			}
			c = presentationChange{before: before, after: before, start: -1}
		}
		c.last = i
		switch a.Action {
		case boundary.ActStart:
			c.start = i
			c.after = boundary.StateOccurring
		case boundary.ActStop, boundary.ActAbort:
			c.after = boundary.StateSleeping
			if a.Freeze {
				c.after = boundary.StateFrozen
			}
		case boundary.ActPause:
			c.after = boundary.StatePaused
		case boundary.ActResume:
			c.after = boundary.StateOccurring
		}
		changes[a.At.Path] = c
	}
	keep := map[int]bool{}
	for path, c := range changes {
		if c.after != boundary.StateFrozen {
			delete(next, path)
		} else {
			next[path] = true
		}
		switch {
		case c.start >= 0 && c.after != boundary.StateSleeping:
			keep[c.start] = true
			if c.after != boundary.StateOccurring {
				keep[c.last] = true
			}
		case c.after != c.before:
			keep[c.last] = true
		}
	}
	out := make([]boundary.Message, 0, len(messages))
	for i, m := range messages {
		if a, ok := m.(boundary.PlayerAction); ok && a.At.Event == boundary.PresentationEvent && !keep[i] {
			continue
		}
		out = append(out, m)
	}
	return out, next
}
