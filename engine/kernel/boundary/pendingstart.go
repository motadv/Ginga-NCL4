package boundary

import (
	"ncl4/engine/ncl/document"
)

// PendingStart is a media START sent while the Player is there, whose Event stays sleeping until its display begins (main-player-timing).
type PendingStart struct {
	// Seq tells this start from a later one of the same object.
	Seq  uint64
	Path string
	// Occurrence is the object's presentation occurrences beside the START, which its display report names.
	Occurrence int
	Commanded  bool
	Prepared   bool
	ActionContext
	// Origin names what asked for the start, so a start no display holds presents as its caller did.

	// Mirrored marks a start a Nested document's change copied onto its media, kept across the wait.

	// Areas are the code areas started while it waited, which start once it does.
	Areas  []document.Anchor
	ByArea bool
}

// DecidePendingStart asks Display hold whether the start of Path waits for the display of Object.
type DecidePendingStart struct {
	Object, Path string
	Prepared     bool
	ActionContext

	// Woken says a code area's start woke Path's sleeping presentation, kept across a routed action.

	// Wake is the code area whose start woke Path's sleeping presentation, empty when a plain start did.
	Wake document.Anchor
}

// PendingStartHeld says the start waits, so its owner sends the START.
type PendingStartHeld struct {
	Object string
	Start  PendingStart
}

// NotePendingStartOccurrence asks Display hold to note the occurrence the START sent for Object names.
type NotePendingStartOccurrence struct {
	Object     string
	Seq        uint64
	Path       string
	Occurrence int
	Anchor     document.Anchor
	From       float64
}

// JoinPendingStartArea asks Display hold to add a code area started while Path waits; Woke says the area's start is what made it wait.
type JoinPendingStartArea struct {
	Object, Path string
	Anchor       document.Anchor
	Woke         bool
}

// PendingStartReported hands Display hold a displayBegan report for Object.
type PendingStartReported struct {
	Object string
	Report DisplayReport
}

// PendingStartReleased lets Start go; Report is the displayBegan that released it, nil on the Engine's clock.
type PendingStartReleased struct {
	Object string
	Start  PendingStart
	Report *DisplayReport
	// Held says Display hold kept the start, so it takes the held start back; a passed start only presents.
	Held     bool
	Shown    *float64
	Backstop bool
}

// PendingStartDropped drops Object's start with no transition, as a stop or abort does.
type PendingStartDropped struct {
	Object, Path string
	Action       document.Action
	Cascade      bool
}

func (DecidePendingStart) kernelRequest()         {}
func (PendingStartHeld) kernelRequest()           {}
func (NotePendingStartOccurrence) kernelRequest() {}
func (JoinPendingStartArea) kernelRequest()       {}
func (PendingStartReported) kernelRequest()       {}
func (PendingStartReleased) kernelRequest()       {}
func (PendingStartDropped) kernelRequest()        {}

func (DecidePendingStart) Name() string         { return "decide-pending-start" }
func (PendingStartHeld) Name() string           { return "pending-start-held" }
func (NotePendingStartOccurrence) Name() string { return "note-pending-start-occurrence" }
func (JoinPendingStartArea) Name() string       { return "join-pending-start-area" }
func (PendingStartReported) Name() string       { return "pending-start-reported" }
func (PendingStartReleased) Name() string       { return "pending-start-released" }
func (PendingStartDropped) Name() string        { return "pending-start-dropped" }

type PendingStartInstructed NotePendingStartOccurrence

func (PendingStartInstructed) kernelRequest() {}
func (PendingStartInstructed) Name() string   { return "pending-start-instructed" }
