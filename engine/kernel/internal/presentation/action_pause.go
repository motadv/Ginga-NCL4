package presentation

import (
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/document"
)

func (c *Control) pauseComponent(facts boundary.ActionContext, componentPath string) error {
	return c.commandMedia(facts, componentPath, document.Pause)
}

func (c *Control) resumeComponent(facts boundary.ActionContext, componentPath string) error {
	return c.commandMedia(facts, componentPath, document.Resume)
}

func (c *Control) pauseNode(facts boundary.ActionContext, node *document.Node) error {
	if node.PresentsContent() {
		return c.pauseComponent(facts, node.Path)
	}
	return c.pauseContext(facts, node)
}

func (c *Control) pauseContext(facts boundary.ActionContext, node *document.Node) error {
	c.publishScheduled(boundary.ActionInstructed{Node: node, Action: document.Pause})
	children := c.selectedChildren(node)
	already := make(map[string]bool)
	for _, child := range children {
		if c.readView().stateOf(child.Path) == document.StatePaused {
			already[child.Path] = true
		}
	}
	c.handleFor(node).PrePaused = already
	for _, child := range children {
		if c.readView().stateOf(child.Path) == document.StateOccurring {
			c.step(boundary.ActionRequest{Address: boundary.Address{Path: child.Path}, Action: document.Pause,
				EventType: document.EventTypePresentation, ActionContext: boundary.ActionContext{Origin: facts.Origin, Mirrored: facts.Mirrored}})
		}
	}
	return nil
}

func (c *Control) resumeNode(facts boundary.ActionContext, node *document.Node) error {
	if node.PresentsContent() {
		return c.resumeComponent(facts, node.Path)
	}
	c.publishScheduled(boundary.ActionInstructed{Node: node, Action: document.Resume})
	c.markCascading(node.Path)
	already := c.handleFor(node).PrePaused
	for _, child := range c.selectedChildren(node) {
		if c.readView().stateOf(child.Path) != document.StatePaused {
			continue
		}
		if already[child.Path] {
			continue
		}
		c.step(boundary.ActionRequest{Address: boundary.Address{Path: child.Path}, Action: document.Resume,
			EventType: document.EventTypePresentation, ActionContext: boundary.ActionContext{Origin: facts.Origin, Mirrored: facts.Mirrored}})
	}
	c.step(boundary.ChildrenCommanded{Path: node.Path, Action: document.Resume})
	return nil
}

func (c *Control) Pause(facts boundary.ActionContext, componentPath, name string) error {
	return c.actAt(facts, componentPath, name, document.Pause)
}

func (c *Control) Resume(facts boundary.ActionContext, componentPath, name string) error {
	return c.actAt(facts, componentPath, name, document.Resume)
}
