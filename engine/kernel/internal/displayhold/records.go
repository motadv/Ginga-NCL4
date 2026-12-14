package displayhold

import (
	"maps"
	"slices"

	"ncl4/engine/kernel/boundary"
)

// recordDisplay keeps a Display record; the first one becomes the Player, which raises the body's held start.
func (s *State) recordDisplay(r boundary.DisplayRecorded) []boundary.Request {
	s.displays[r.ID] = r.Screen
	if s.player != "" {
		return nil
	}
	s.player = r.ID
	raised := []boundary.Request{boundary.RendererChanged{ID: s.player}}
	if s.bodyHeld {
		s.bodyHeld = false
		raised = append(raised, boundary.BodyStartReleased{Interface: s.bodyPort})
		s.bodyPort = ""
	}
	return raised
}

// removeDisplay forgets a Display record; the next one becomes the Player, and the last one lets every wait go.
func (s *State) removeDisplay(r boundary.DisplayRemoved) []boundary.Request {
	delete(s.displays, r.ID)
	if r.ID != s.player {
		return nil
	}
	if remaining := slices.Sorted(maps.Keys(s.displays)); len(remaining) > 0 {
		s.player = remaining[0]
		return []boundary.Request{boundary.RendererChanged{ID: s.player}}
	}
	s.player = ""
	raised := []boundary.Request{boundary.RendererChanged{ID: ""}}
	for _, object := range slices.Sorted(maps.Keys(s.starts)) {
		raised = append(raised, boundary.PendingStartReleased{Object: object, Start: s.starts[object], Held: true})
	}
	for _, object := range slices.Sorted(maps.Keys(s.held)) {
		raised = append(raised, boundary.ShownReleased{Object: object, Awaited: s.held[object].report})
	}
	raised = append(raised, boundary.PlayerLeft{})
	clear(s.backstops)
	clear(s.held)
	return raised
}
