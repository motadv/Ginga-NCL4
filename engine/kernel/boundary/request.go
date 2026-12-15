package boundary

import (
	"time"

	"ncl4/engine/ncl/document"
)

type Address struct {
	Path      string
	Interface string
}

// Request is what the composer routes through the Reaction table by Name.
type Request interface {
	kernelRequest()
	Name() string
}

// ValueSource names the bind a $ value is read from; the set's owner reads it when it handles the set (A.3.9 p.133).
type ValueSource struct {
	Role    string
	Address Address
}

// ActionRequest keeps an Address unresolved until the action's owner handles it (A.3.6).
type ActionRequest struct {
	Address     Address
	Action      document.Action
	EventType   string
	Value       string
	ValueFrom   *ValueSource
	Repetitions int
	RepeatDelay Seconds
	// Duration and By make a set a Gradual attribution: the change lasts Duration, in steps of By as written, or linearly when By is empty (A.3.14 pp.141–142).
	Duration Seconds
	By       string
	ActionContext
	// Origin names what asked for the action: a Link or an input commands it, while a script's post reports it (D.5.5 p.385).

	// Mirrored marks a transition a Nested document's change copied onto its media, so it never steps the child again.

	// Woken marks a media start a code area's start woke, so its script does not hear the Lambda start too.

	// Routed marks an action Remote devices has already answered for, so no step asks it again.
	Routed bool
}

// Deliver brings an input into a Reaction.
type Deliver struct{ Input Input }

// Advance moves the clock, which runs every timer that falls due on the way.
type Advance struct{ To time.Time }

// Expire runs the next due timer.
type Expire struct{}

// Projection groups the retained topics by the node path, or by the node list, head and Focus.
type Projection map[string]map[Projected]any

// Sealed is a finished batch whose net change Output takes; Quiet says its Act publishes only what reaches the wire.
type Sealed struct {
	Batch Batch
	Quiet bool
	Cause string
}

// Withdraw clears everything the Kernel published.
type Withdraw struct{}

// Emit is a batch for the Shell to carry out.
type Emit struct{ Batch Batch }

// Failed is an error for the Shell to log.
type Failed struct{ Err error }

// FollowUp is a module's request to run it after the Reaction's other work, before the Reaction ends.
type FollowUp struct{}

// FollowUpDue opens the step that calls Preparation back for a FollowUp the composer held, as only Preparation raises one.
type FollowUpDue struct{}

// ReactionEnd closes the Reaction whose queue the composer has drained, so its batch goes out with the work it did.
type ReactionEnd struct{}

func (ActionRequest) kernelRequest() {}
func (Deliver) kernelRequest()       {}
func (Advance) kernelRequest()       {}
func (Expire) kernelRequest()        {}
func (Sealed) kernelRequest()        {}
func (Withdraw) kernelRequest()      {}
func (Emit) kernelRequest()          {}
func (Failed) kernelRequest()        {}
func (FollowUp) kernelRequest()      {}
func (FollowUpDue) kernelRequest()   {}
func (ReactionEnd) kernelRequest()   {}
func (Clear) kernelRequest()         {}

func (ActionRequest) Name() string { return "action" }
func (Deliver) Name() string       { return "deliver" }
func (Advance) Name() string       { return "advance" }
func (Expire) Name() string        { return "expire" }
func (Sealed) Name() string        { return "sealed" }
func (Withdraw) Name() string      { return "withdraw" }
func (Emit) Name() string          { return "emit" }
func (Failed) Name() string        { return "failed" }
func (FollowUp) Name() string      { return "follow-up" }
func (FollowUpDue) Name() string   { return "follow-up-due" }
func (ReactionEnd) Name() string   { return "reaction-end" }
func (Clear) Name() string         { return "clear" }

// ProjectionAsked names the part of the document a seal rebuilds.
// Changed names the composition paths the batch touched, or All rebuilds the document.
type ProjectionAsked struct {
	Changed []string
	All     bool
	Cause   string
}
type ProjectionBuilt struct {
	Values  Projection
	Changed []string
	All     bool
	Full    Projection
	Cause   string
}
