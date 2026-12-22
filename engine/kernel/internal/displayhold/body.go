package displayhold

import (
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/view"
	"ncl4/engine/ncl/document"
)

// holdBodyStart holds the body's start with its <body> port while an expected Player is absent, and leaves it to the caller otherwise.
func (s *State) holdBodyStart(r boundary.HoldBodyStart) []boundary.Request {
	if s.expectPlayer && s.player == "" {
		s.bodyHeld, s.body = true, r
		return nil
	}
	return []boundary.Request{bodyStart(r)}
}

func bodyStart(r boundary.HoldBodyStart) boundary.Request {
	if r.StartTime.IsZero() {
		return boundary.BodyStartReleased{Interface: r.Interface}
	}
	return boundary.RunCatchUp{Interface: r.Interface, From: r.StartTime}
}

// endCatchUp holds each playhead a catch-up left moving until the Player shows its content.
func (s *State) endCatchUp(v view.Presentation) []boundary.Request {
	s.catchingUp = false
	if v.Root() == nil {
		return nil
	}
	var raised []boundary.Request
	v.Root().Walk(func(n *document.Node) {
		if n.Media == nil || n.Group != nil && n.Group.Object() != n {
			return
		}
		if !s.PlayerLoads(v, n.Path) || !s.holdable(v, n.Path) {
			return
		}
		_, held := s.await(v, boundary.ShownAwaited{Object: n.Path, Report: boundary.DisplayBegan})
		raised = append(raised, held...)
	})
	return raised
}
