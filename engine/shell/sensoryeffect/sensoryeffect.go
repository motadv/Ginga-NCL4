// Package sensoryeffect is the Shell's Sensory Effect Renderer adapter (A.4.8.1 p.190).
package sensoryeffect

import "ncl4/engine/kernel/boundary"

// Adapter carries the Kernel's instructions for an app's effect elements.
type Adapter interface {
	Carry(app boundary.AppID, effects []boundary.SensoryEffect) error
}
