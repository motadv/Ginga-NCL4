// Package sensoryeffect is the Shell's Sensory Effect Renderer adapter (A.4.8.1 p.190).
package sensoryeffect

import "ncl4/engine/kernel/boundary"

// Adapter carries the Kernel's instructions for effect elements.
type Adapter interface {
	Carry([]boundary.SensoryEffect) error
}

// Discard is the stand-in before a renderer exists: it drops every instruction.
type Discard struct{}

func (Discard) Carry([]boundary.SensoryEffect) error { return nil }
