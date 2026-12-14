package presentation

import (
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/document"
)

func (c *Control) hasPendingStart(object string) bool {
	_, ok := c.kernel.Pending(object)
	return ok
}

func (c *Control) asksDisplay(facts boundary.ActionContext, node *document.Node, wake document.Anchor) {
	c.askScheduled(boundary.DecidePendingStart{Object: c.objectPath(node.Path), Path: node.Path, Wake: wake, ActionContext: boundary.ActionContext{Origin: facts.Origin, Mirrored: facts.Mirrored, Woken: facts.Woken}})
}

func (c *Control) awaitDisplay(object string, p boundary.PendingStart) {
	node := c.state.nodes[p.Path]
	c.freezeDescriptor(mediaAt(c.state.nodes, object))
	c.freezeDescriptor(node)
	if !p.Prepared {
		c.drivePreparationStart(p.Path, c.mainEvent(p.Path))
	}
	c.beginValues(node)
	rt := c.handleFor(node)
	c.waitForDisplay(rt)
	c.askScheduled(boundary.NotePendingStartOccurrence{Object: object, Path: p.Path, Seq: p.Seq, Occurrence: c.readView().OccurrencesOfEvent(object, wholePresentation), Anchor: c.mainEvent(p.Path), From: c.startFrom(rt)})
}

func (c *Control) takeStart(r boundary.TakeStart) {
	facts := boundary.ActionContext{Mirrored: r.Start.Mirrored, Woken: r.Start.ByArea}

	p := r.Start
	node := c.state.nodes[p.Path]
	if node == nil {
		return
	}
	origin := p.Origin
	if r.Held {
		origin = Displayed
	}
	c.presentInstance(facts, node, !r.Held && !p.Prepared, !p.Prepared, origin)
	if r.Held {
		c.step(boundary.SettleShown{Path: p.Path})
	}
	for _, a := range areasAt(node, p.Areas) {
		c.step(boundary.StartArea{Path: p.Path, Anchor: a.Anchor(), ActionContext: boundary.ActionContext{Origin: Commanded, Mirrored: p.Mirrored}})
	}
}

func (c *Control) settleShown(r boundary.SettleShown) {
	if n := c.state.nodes[r.Path]; n != nil {
		c.settleInstanceShown(c.handleFor(n))
	}
}

func (c *Control) dropPendingStart(path string, action document.Action) bool {
	object := c.objectPath(path)
	p, ok := c.kernel.Pending(object)
	if !ok || p.Path != path {
		return false
	}
	node := c.state.nodes[path]
	cascade := node != nil && node.Parent != nil && c.cascadingNow(node.Parent.Path)
	c.publishScheduled(boundary.PendingStartDropped{Object: object, Path: path, Action: action, Cascade: cascade})
	c.endPendingStart(c.handleFor(node))
	c.publishScheduled(boundary.ActionInstructed{Node: node, Action: action})
	c.releaseSwitchChoice(path, wholePresentation, action)
	switches, _ := c.readView().switchesChoosing(node)
	for _, sw := range switches {
		c.switches.ReleaseIfIdle(sw.Path)
	}
	return true
}

func (c *Control) waitForDisplay(rt *nodeHandle) {
	rt.instance.waitForDisplay()
	c.runtimeGroupChanged(rt.node)
}

func (c *Control) endPendingStart(rt *nodeHandle) {
	rt.instance.endPendingStart()
	c.runtimeGroupChanged(rt.node)
}
