package presentation

import (
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/document"
)

// deriveAfterTransition is the last listener of a Transitioned row, so the context a child left or joined derives after every other module saw it.
func (c *Control) deriveAfterTransition(r boundary.Transitioned) {
	if r.Event != wholePresentation {
		return
	}
	node := c.state.nodes[r.Path]
	if node == nil || (r.Action == document.Abort && node.IsComposite()) {
		return
	}
	c.derive(node.Parent, node, r.Transition, r.Origin, r.Mirrored)
}

func (c *Control) deriveRequest(r boundary.Derive) {
	parent, child := c.state.nodes[r.Parent], c.state.nodes[r.Child]
	if parent == nil || child == nil {
		return
	}
	c.derive(parent, child, r.Transition, r.Origin, r.Mirrored)
}

func (c *Control) derive(node, child *document.Node, transition string, origin Origin, mirrored bool) {
	if node == nil || node.Path == "" {
		return
	}
	entered := transition == document.TransitionStarts || transition == document.TransitionResumes
	if entered && c.countsForDerivation(node, child) {
		switch c.readView().stateOf(node.Path) {
		case document.StateSleeping:
			// Derived in place, so the state rule below reads the parent's new state, as it did before the split.
			c.applyDerived(node, document.Start, origin, mirrored)
		case document.StatePaused:
			c.applyDerived(node, document.Resume, origin, mirrored)
		}
	}
	if action, ok := stateRuleAction(c.readView().stateOf(node.Path), c.readView().derivedState(node)); ok {
		c.applyDerived(node, action, origin, mirrored)
	}
}

// applyDerived stays silent for a paused context, whose fact endParentPause raised before the child's Transitioned, or its own cascade's facts tell.
func (c *Control) applyDerived(node *document.Node, action document.Action, origin Origin, mirrored bool) {
	if c.readView().stateOf(node.Path) != document.StatePaused {
		c.publishScheduled(boundary.ActionDerived{Node: node, Action: action})
	}
	c.applyWith(node.Path, wholePresentation, action, origin, mirrored, false, false)
}

func (c *Control) countsForDerivation(node, child *document.Node) bool {
	return node.Type != document.NodeSwitch || c.switches.Member(node.Path) == child
}

func stateRuleAction(cur, implied document.EventState) (document.Action, bool) {
	switch {
	case cur == document.StateOccurring && implied == document.StateSleeping:
		return document.Stop, true
	case cur == document.StateOccurring && implied == document.StatePaused:
		return document.Pause, true
	case cur == document.StatePaused && implied == document.StateSleeping:
		return document.Stop, true
	}
	return 0, false
}

func (c *Control) childrenCommanded(r boundary.ChildrenCommanded) {
	c.unmarkCascading(r.Path)
	node := c.cascaded(r.Path)
	if node == nil {
		return
	}
	if r.Action == document.Resume {
		c.handleFor(node).PrePaused = nil
	}
	c.publishScheduled(boundary.CascadeEnded{Node: node, Action: r.Action})
}

func (c *Control) cascaded(path string) *document.Node {
	if c.root != nil && path == c.root.Path {
		return c.root
	}
	return c.state.nodes[path]
}

func (c *Control) endParentPause(path string, key document.EventKey, transition string) {
	node := c.state.nodes[path]
	if key != wholePresentation || node == nil {
		return
	}
	parent := node.Parent
	if parent == nil || parent.Path == "" || c.cascadingNow(parent.Path) || c.readView().stateOf(parent.Path) != document.StatePaused {
		return
	}
	var action document.Action
	switch transition {
	case document.TransitionStarts, document.TransitionResumes:
		if !c.countsForDerivation(parent, node) {
			return
		}
		action = document.Resume
	case document.TransitionStops, document.TransitionAborts:
		if c.readView().derivedState(parent) != document.StateSleeping {
			return
		}
		action = document.Stop
	default:
		return
	}
	c.handleFor(parent).PrePaused = nil
	c.publishScheduled(boundary.ActionDerived{Node: parent, Action: action})
}
