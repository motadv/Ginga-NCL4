package presentation

import (
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/document"
)

func (c *Control) stopComponent(facts boundary.ActionContext, componentPath string) error {
	if c.dropPendingStart(componentPath, document.Stop) {
		return nil
	}
	return c.commandMedia(facts, componentPath, document.Stop)
}

func (c *Control) stopNode(facts boundary.ActionContext, node *document.Node) error {
	if node.PresentsContent() {
		return c.stopComponent(facts, node.Path)
	}
	c.markCascading(node.Path)
	c.publishScheduled(boundary.ActionInstructed{Node: node, Action: document.Stop})
	for _, child := range c.selectedChildren(node) {
		c.step(boundary.ActionRequest{Address: boundary.Address{Path: child.Path}, Action: document.Stop,
			EventType: document.EventTypePresentation, ActionContext: boundary.ActionContext{Origin: facts.Origin, Mirrored: facts.Mirrored}})
	}
	c.step(boundary.ChildrenCommanded{Path: node.Path, Action: document.Stop})
	return nil
}

func (c *Control) StopAll(facts boundary.ActionContext) {
	c.documentStopping()
	// The document stays stopped until it is presented again, so this stop's cascade never ends.
	c.publishScheduled(boundary.ActionInstructed{Node: c.root, Action: document.Stop})
	for _, n := range mediaNodes(c.root) {
		c.fail(c.stopComponent(facts, n.Path))
	}
	c.releasePreparations()
	c.publish(boundary.ApplicationFinished{})
}

func (c *Control) Stop(facts boundary.ActionContext, componentPath, name string) error {
	return c.actAt(facts, componentPath, name, document.Stop)
}
