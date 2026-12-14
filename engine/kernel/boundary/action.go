package boundary

import "ncl4/engine/ncl/document"

// ActionInstructed says Action was instructed on Node, before any transition or cascade moves it or its children (A.4.2–A.4.3).
type ActionInstructed struct {
	Node   *document.Node
	Action document.Action
}

// CascadeEnded comes once every child the action commanded has moved, so what was set aside for the cascade can end.
type CascadeEnded struct {
	Node   *document.Node
	Action document.Action
}

// ActionDerived comes when a composite's action follows from its children rather than an instruction (A.4.4).
type ActionDerived struct {
	Node   *document.Node
	Action document.Action
}

func (ActionInstructed) kernelRequest() {}
func (CascadeEnded) kernelRequest()     {}
func (ActionDerived) kernelRequest()    {}

func (ActionInstructed) Name() string { return "action-instructed" }
func (CascadeEnded) Name() string     { return "cascade-ended" }
func (ActionDerived) Name() string    { return "action-derived" }
