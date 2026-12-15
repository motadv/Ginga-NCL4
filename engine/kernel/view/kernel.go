package view

import (
	"time"

	"ncl4/engine/kernel/boundary"
)

// Kernel lends Presentation control what it reads of the other modules' state. It never asks a
// module to decide anything: a decision travels as a request the module answers on its own.
type Kernel interface {
	ScriptError(object string) string
	Playhead(instance string, now time.Time) boundary.ContentPlayhead
	StartFrom(instance string, f boundary.ContentFacts) float64

	Pending(object string) (boundary.PendingStart, bool)
	Awaited(object string) (string, bool)
	PlayerLoads(path string) bool

	Prepared(path, anchor string) bool
	PreparedAnchor(path string) (string, bool)
	Anchor(path, anchor string) string

	Assess(object, property string) (string, bool)

	// Screen is the Player's screen in pixels, which lengths written in different units resolve against.
	Screen() (width, height int, ok bool)
}
