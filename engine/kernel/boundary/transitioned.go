package boundary

import (
	"time"

	"ncl4/engine/ncl/document"
)

// TransitionOrigin names what caused a transition, as NCLua branches on it (A.4.5 p.188).
type TransitionOrigin int

const (
	TransitionCommanded TransitionOrigin = iota
	TransitionTimed
	TransitionReported
	TransitionFollowed
	TransitionDisplayed
	TransitionInvalidated
)

// Transitioned tells the Reaction table that the Event at Path made Transition, so each listener
// reads what it needs without Presentation control knowing any of them (one-ordered-reaction).
type Transitioned struct {
	Path       string
	Object     string
	Event      document.EventKey
	Action     document.Action
	Transition string
	Origin     TransitionOrigin
	// Playhead is where the Presentation instance stood when the transition happened.
	Playhead     ContentPlayhead
	At           time.Time
	Changed      bool
	Mirrored     bool
	Woken        bool
	NamedKeyOnly bool
}

// Transition is one entry in a batch's transition log: the Event transition's moment and the wire action it asks for.
// Output builds a Command from it at the seal, so the wire follows transition order (one-ordered-reaction).
type Transition struct {
	Path       string
	Object     string
	Event      document.EventKey
	Action     document.Action
	Transition string
	Origin     TransitionOrigin
	// Playhead is where the Presentation instance stood at the moment.
	Playhead ContentPlayhead
	At       time.Time
	Changed  bool
	// StartAnchor is the area a start presents, or the anchor a preparation names (A.4.2.10).
	StartAnchor document.Anchor
	// From is where a start or a seek begins, chosen by the moment that asked for it.
	From float64
	// Ask names the wire action this moment asks for, or empty when it asks for none.
	Ask string
}

// Settled says the cascade of transitions a Reaction started has ended, so Focus and Settings re-check what changed.
type Settled struct{}

func (Transitioned) kernelRequest() {}
func (Settled) kernelRequest()      {}

func (Transitioned) Name() string { return "transitioned" }
func (Settled) Name() string      { return "settled" }

func (r Transitioned) Logged() Transition {
	return Transition{Path: r.Path, Object: r.Object, Event: r.Event, Action: r.Action, Transition: r.Transition, Origin: r.Origin, Playhead: r.Playhead, At: r.At, Changed: r.Changed}
}
