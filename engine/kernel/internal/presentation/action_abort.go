package presentation

import (
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/document"
)

func (c *Control) abortComponent(facts boundary.ActionContext, componentPath string) error {
	if c.dropPendingStart(componentPath, document.Abort) {
		return nil
	}
	return c.commandMedia(facts, componentPath, document.Abort)
}

func (c *Control) abortNode(facts boundary.ActionContext, node *document.Node) error {
	if node.PresentsContent() {
		return c.abortComponent(facts, node.Path)
	}
	children := c.selectedChildren(node)
	c.markCascading(node.Path)
	c.publishScheduled(boundary.ActionInstructed{Node: node, Action: document.Abort})
	c.apply(facts, node.Path, wholePresentation, document.Abort, facts.Origin)
	c.handleFor(node).PrePaused = nil
	for _, child := range children {
		c.step(boundary.ActionRequest{Address: boundary.Address{Path: child.Path}, Action: document.Abort,
			EventType: document.EventTypePresentation, ActionContext: boundary.ActionContext{Origin: facts.Origin, Mirrored: facts.Mirrored}})
	}
	if node.Parent != nil && node.Parent.Path != "" {
		c.step(boundary.Derive{Parent: node.Parent.Path, Child: node.Path, Transition: document.TransitionAborts, ActionContext: boundary.ActionContext{Origin: facts.Origin, Mirrored: facts.Mirrored}})
	}
	c.step(boundary.ChildrenCommanded{Path: node.Path, Action: document.Abort})
	return nil
}

func (c *Control) Abort(facts boundary.ActionContext, componentPath, name string) error {
	return c.actAt(facts, componentPath, name, document.Abort)
}
