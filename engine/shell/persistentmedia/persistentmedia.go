// Package persistentmedia is the Shell's Persistent Media Player adapter (NBR §7.6).
package persistentmedia

import "ncl4/engine/kernel/boundary"

// Adapter carries the Kernel's instructions for the Persistent Media Player.
type Adapter interface {
	Carry([]boundary.PersistentMedia) error
}

// Discard is the stand-in before the player is reachable: it drops every instruction.
type Discard struct{}

func (Discard) Carry([]boundary.PersistentMedia) error { return nil }
