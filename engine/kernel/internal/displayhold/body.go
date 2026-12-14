package displayhold

import "ncl4/engine/kernel/boundary"

// holdBodyStart holds the body's start with its <body> port while an expected Player is absent, and leaves it to the caller otherwise.
func (s *State) holdBodyStart(r boundary.HoldBodyStart) []boundary.Request {
	if s.expectPlayer && s.player == "" {
		s.bodyHeld, s.bodyPort = true, r.Interface
		return nil
	}
	return []boundary.Request{boundary.BodyStartReleased{Interface: r.Interface}}
}
