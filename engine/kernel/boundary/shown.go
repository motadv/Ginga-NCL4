package boundary

import (
	"time"
)

// DisplayBackstop bounds every wait on the Player's display, after which the Engine's clock runs it (main-player-timing).
const DisplayBackstop = 5 * time.Second

// StartShown says the Player reported Object's released Pending start displaying at Shown (#747).
type StartShown struct {
	Object string
	Shown  float64
}

// ShownAwaited asks Display hold to hold Object's playhead until the Player reports Report; a Playing wait is a stall's.
type ShownAwaited struct{ Object, Report string }

// ShownHeld says Object's playhead holds, so Content time stops it at the authored position.
type ShownHeld struct{ Object string }

// ShownReported hands Display hold a seeked, resumed or playing report for Object.
type ShownReported struct {
	Object string
	Report DisplayReport
}

// ShownReleased lets Object's playhead run; Report is the one that released it, nil on the Engine's clock.
type ShownReleased struct {
	Object   string
	Shown    *float64
	Awaited  string
	Report   *DisplayReport
	Backstop bool
}

// DisplayDue runs a display backstop as a timer Reaction of its own, before work due with it that was scheduled after it, by Scheduled.
type DisplayDue struct {
	Due       time.Time
	Scheduled uint64
	// Timer and Owner name the work in its Reaction's Cause, which the Reaction's Metric reports.
	Timer string
	Owner string
}

// DisplayElapsed reaches Display hold while Presentation control handles DisplayDue.
type DisplayElapsed struct{}

func (StartShown) kernelRequest()     {}
func (ShownAwaited) kernelRequest()   {}
func (ShownHeld) kernelRequest()      {}
func (ShownReported) kernelRequest()  {}
func (ShownReleased) kernelRequest()  {}
func (DisplayDue) kernelRequest()     {}
func (DisplayElapsed) kernelRequest() {}

func (StartShown) Name() string     { return "start-shown" }
func (ShownAwaited) Name() string   { return "shown-awaited" }
func (ShownHeld) Name() string      { return "shown-held" }
func (ShownReported) Name() string  { return "shown-reported" }
func (ShownReleased) Name() string  { return "shown-released" }
func (DisplayDue) Name() string     { return "display-due" }
func (DisplayElapsed) Name() string { return "display-elapsed" }
