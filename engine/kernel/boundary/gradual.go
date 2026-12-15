package boundary

import (
	"time"

	"ncl4/engine/ncl/document"
)

// GradualAttributionStarted says a set began changing a property over its duration, to end at Due (A.3.14 pp.141–142, A.4.2.6 p.182).
type GradualAttributionStarted struct {
	Path     string
	Property document.Anchor
	Due      time.Time
	// OnDevice says a Remote device's copy changes, which its device ends and reports (ADR multi-device).
	OnDevice bool
}

// GradualAttributionPaused says a change froze where it was (A.4.2.4 p.181).
type GradualAttributionPaused struct {
	Path     string
	Property document.Anchor
}

// GradualAttributionResumed says a frozen change goes on, now to end at Due (A.4.2.5 p.181).
type GradualAttributionResumed struct {
	Path     string
	Property document.Anchor
	Due      time.Time
	// OnDevice says a Remote device's copy changes, which its device ends and reports (ADR multi-device).
	OnDevice bool
}

// GradualAttributionEnded says a change holds a fixed value again: it reached its end, or a stop, an abort or its media's end left it where it was.
type GradualAttributionEnded struct {
	Path     string
	Property document.Anchor
}

// EndGradualAttribution asks Presentation control, which owns the value, to end a change whose duration is up.
type EndGradualAttribution struct {
	Path     string
	Property document.Anchor
}

// GradualDue runs before work due with it that was scheduled after it, by Scheduled.
type GradualDue struct {
	Due       time.Time
	Scheduled uint64
	Path      string
	Property  document.Anchor
}

// GradualAttributionElapsed reaches the Gradual attributions module while the composer handles GradualDue.
type GradualAttributionElapsed struct{}

// Change is a property's value while a Gradual attribution runs: the Player draws it on its own frames from StartedAt.
type Change struct {
	From, To  any
	StartedAt time.Time
	Duration  Seconds
	// Steps is the share of the whole change each step covers, one per channel; nil changes linearly.
	Steps []float64
}

func (GradualAttributionStarted) kernelRequest() {}
func (GradualAttributionPaused) kernelRequest()  {}
func (GradualAttributionResumed) kernelRequest() {}
func (GradualAttributionEnded) kernelRequest()   {}
func (EndGradualAttribution) kernelRequest()     {}
func (GradualDue) kernelRequest()                {}
func (GradualAttributionElapsed) kernelRequest() {}

func (GradualAttributionStarted) Name() string { return "gradual-attribution-started" }
func (GradualAttributionPaused) Name() string  { return "gradual-attribution-paused" }
func (GradualAttributionResumed) Name() string { return "gradual-attribution-resumed" }
func (GradualAttributionEnded) Name() string   { return "gradual-attribution-ended" }
func (EndGradualAttribution) Name() string     { return "end-gradual-attribution" }
func (GradualDue) Name() string                { return "gradual-due" }
func (GradualAttributionElapsed) Name() string { return "gradual-attribution-elapsed" }
