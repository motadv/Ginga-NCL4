package boundary

import (
	"ncl4/engine/ncl/document"
)

// Apply asks Presentation control to apply Action to Event at Path, then raise the transition it
// made as an Applied self-request. It is data, never a closure.
type Apply struct {
	Path   string
	Event  document.EventKey
	Action document.Action
	ActionContext

	NamedKeyOnly bool
}

// Applied asks Presentation control to run the consequences of a transition its Apply made: the
// transition log, Release and derivation, then the Transitioned the Reaction table fans out.
type Applied struct {
	Path       string
	Event      document.EventKey
	Action     document.Action
	Transition string
	ActionContext

	NamedKeyOnly bool
}

// TransitionDone says one transition and everything it caused is done, so depth can fall.
type TransitionDone struct{}

// Present asks Presentation control to present Path, lifting each member of its Reuse group in
// turn as its own self-request.
type Present struct {
	Path           string
	PrepareNode    bool
	PrepareMembers bool
	ActionContext
}

// PresentMember presents one member of a Reuse group, after the members before it finished.
type PresentMember struct {
	Object  string
	Path    string
	Prepare bool
	First   bool
	ActionContext
}

// StartArea starts one code area once the media that holds it has presented.
type StartArea struct {
	Path   string
	Anchor document.Anchor
	ActionContext
}

// TakeStart takes a Pending start Display hold released, then presents it and starts the areas
// that joined while it waited.
type TakeStart struct {
	Object string
	Start  PendingStart
	Held   bool
}

// SettleShown moves the playhead onto the position the Player showed for a released start.
type SettleShown struct{ Path string }

// Derive applies the transition a child's change implies on its parent, after the child's cascade.
type Derive struct {
	Parent     string
	Child      string
	Transition string
	ActionContext
}

// ChildrenCommanded comes after the last child a composite's stop, abort or resume commanded, so it closes that cascade.
type ChildrenCommanded struct {
	Path   string
	Action document.Action
}

// RemoveNode removes Path after its abort finished.
type RemoveNode struct{ Path string }

// DropInterface removes an interface after its area abort finished.
type DropInterface struct {
	Path string
	ID   string
}

// NodesRemoved takes the freshly bound tree and removes the nodes it no longer holds, after their aborts.
type NodesRemoved struct{ Bound *document.Node }

func (Apply) kernelRequest()             {}
func (Applied) kernelRequest()           {}
func (TransitionDone) kernelRequest()    {}
func (Present) kernelRequest()           {}
func (PresentMember) kernelRequest()     {}
func (StartArea) kernelRequest()         {}
func (TakeStart) kernelRequest()         {}
func (SettleShown) kernelRequest()       {}
func (Derive) kernelRequest()            {}
func (ChildrenCommanded) kernelRequest() {}
func (RemoveNode) kernelRequest()        {}
func (DropInterface) kernelRequest()     {}
func (NodesRemoved) kernelRequest()      {}

func (Apply) Name() string             { return "apply" }
func (Applied) Name() string           { return "applied" }
func (TransitionDone) Name() string    { return "transition-done" }
func (Present) Name() string           { return "present" }
func (PresentMember) Name() string     { return "present-member" }
func (StartArea) Name() string         { return "start-area" }
func (TakeStart) Name() string         { return "take-start" }
func (SettleShown) Name() string       { return "settle-shown" }
func (Derive) Name() string            { return "derive" }
func (ChildrenCommanded) Name() string { return "children-commanded" }
func (RemoveNode) Name() string        { return "remove-node" }
func (DropInterface) Name() string     { return "drop-interface" }
func (NodesRemoved) Name() string      { return "nodes-removed" }

// ActionContext keeps a continuation's cause and mirroring facts on the request that carries it.
type ActionContext struct {
	Origin   TransitionOrigin
	Mirrored bool
	Woken    bool
}
