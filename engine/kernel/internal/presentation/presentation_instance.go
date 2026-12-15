package presentation

import (
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/document"
)

type heldReport struct {
	Path       string
	Key        document.EventKey
	Action     document.Action
	Transition string
}

type presentationInstance struct {
	presenters int
	halted     bool

	values       propertyValues
	pendingStart bool
}

func (p *presentationInstance) presented() bool { return p.presenters > 0 }

func (p *presentationInstance) valuesBegun() bool { return p.presented() || p.pendingStart }

func (p *presentationInstance) paused() bool {
	return p.presented() && p.halted
}

// start ends any wait for the display, as the playback it waited for has begun.
func (p *presentationInstance) start() (changed bool) {
	p.pendingStart = false
	p.presenters++
	return p.presenters == 1
}

func (p *presentationInstance) pause() (changed bool) {
	changed = !p.paused()
	if changed {
		p.halted = true
	}
	return changed
}

func (p *presentationInstance) resume() (changed bool) {
	changed = p.paused()
	if changed {
		p.halted = false
	}
	return changed
}

func (p *presentationInstance) end() (changed bool) {
	changed = p.presented()
	p.presenters, p.halted = 0, false
	return changed
}

func (p *presentationInstance) waitForDisplay() { p.pendingStart = true }

func (p *presentationInstance) endPendingStart() { p.pendingStart = false }

func (rt *nodeHandle) ValuesBegun() bool { return valuesBegun(rt.node, rt.nodeRuntime) }

func valuesBegun(n *document.Node, d *nodeRuntime) bool {
	return n.IsSettings() || d != nil && d.instance.valuesBegun()
}

func (rt *nodeHandle) InstancePresented() bool {
	return rt.instance.presented()
}

func (c *Control) contentFacts(rt *nodeHandle, desc *document.Descriptor) boundary.ContentFacts {
	return boundary.ContentFacts{Path: rt.node.Path, Main: rt.mainEvent, ExplicitDur: c.startingExplicitDur(rt), Descriptor: desc}
}

func (c *Control) startingExplicitDur(rt *nodeHandle) string {
	if rt.ValuesBegun() {
		return c.properties(rt).Value(explicitDurProperty)
	}
	return c.properties(rt).StartValues([]*document.Node{rt.node})[explicitDurProperty].Text
}

func (c *Control) driveContent(rt *nodeHandle, a document.Action) {
	rt.lambdaSilent = false
	switch a {
	case document.Start:
		c.closeMainEvent(rt)
		changed := rt.instance.start()
		c.noteInstanceChange(rt, changed)
		c.publishScheduled(boundary.InstanceStarted{Instance: instanceName(rt.node), Member: rt.node.Path, Changed: changed})
	case document.Pause:
		changed := rt.instance.pause()
		c.noteInstanceChange(rt, changed)
		c.publishScheduled(boundary.InstancePaused{Instance: instanceName(rt.node), Member: rt.node.Path, Changed: changed})
		c.carryToAreasAndMembers(rt, a)
	case document.Resume:
		changed := rt.instance.resume()
		c.noteInstanceChange(rt, changed)
		c.publishScheduled(boundary.InstanceResumed{Instance: instanceName(rt.node), Member: rt.node.Path, Changed: changed})
		c.carryToAreasAndMembers(rt, a)
	case document.Stop, document.Abort:
		c.endContent(rt, a)
	}
	c.carryToChanges(rt, a)
}

func (c *Control) carryToAreasAndMembers(rt *nodeHandle, a document.Action) {
	c.holdSharedReports(rt)
	c.carryAreas(rt, a)
	c.applyToOtherMembers(rt, a)
}

func (c *Control) carryAreas(rt *nodeHandle, a document.Action) {
	state := rt.StateOf(wholePresentation)
	for _, ar := range rt.media().Areas {
		if rt.StateOf(wholePresentation) != state {
			return
		}
		if ar.Anchor() != rt.mainEvent {
			c.fire(rt, presentationKey(ar.Anchor()), a)
		}
	}
	if rt.StateOf(wholePresentation) == state {
		c.notes.member(rt.node).closing = mainEventClose{main: rt.mainEvent, action: a}
	}
}

func (c *Control) endContent(rt *nodeHandle, a document.Action) {
	changed := rt.instance.end()
	c.noteInstanceChange(rt, changed)
	c.holdSharedReports(rt)
	main := rt.mainEvent
	rt.mainEvent = document.LambdaAnchor
	c.publishScheduled(boundary.InstanceEnded{Instance: instanceName(rt.node), Member: rt.node.Path, Action: a, Changed: changed})
	c.notes.member(rt.node).closing = mainEventClose{main: main, action: a}
	c.applyToOtherMembers(rt, a)
}

func (c *Control) takeContent(rt *nodeHandle, r boundary.ContentTransition) {
	switch r.Mode {
	case boundary.Reached:
		c.fire(rt, r.Event, r.Action)
	case boundary.Classified:
		c.applyTo(rt, r.Event, r.Action)
	case boundary.Swept:
		c.sweepToSleeping(rt, r.Event)
	case boundary.Notified:
		c.report(rt, r.Event, r.Action, document.TransitionStops)
	}
}

func (c *Control) holdSharedReports(rt *nodeHandle) {
	note := c.notes.member(rt.node)
	note.changedShared = note.changedInstance && rt.node.Group != nil
	if note.changedShared {
		c.notes.holdReports(rt.instance)
	}
}

func (c *Control) applyToOtherMembers(rt *nodeHandle, a document.Action) {
	if note := c.notes.member(rt.node); note.changedShared {
		note.following = c.applyToOthers(c.groupHandleFor(rt.node.Group), rt.node, a)
	}
}

func (c *Control) releaseSharedChange(rt *nodeHandle) (held []heldReport, following []followingMember) {
	note := c.notes.member(rt.node)
	if !note.changedShared {
		return nil, nil
	}
	following = note.following
	note.changedShared, note.following = false, nil
	return c.notes.releaseReports(rt.instance), following
}

// A later transition of the member must not report this one's change.
func (c *Control) takeChangedInstance(rt *nodeHandle) bool {
	note := c.notes.member(rt.node)
	changed := note.changedInstance
	note.changedInstance = false
	return changed
}

func (c *Control) fire(rt *nodeHandle, key document.EventKey, a document.Action) {
	if tr, ok := c.applyTo(rt, key, a); ok {
		c.report(rt, key, a, tr)
	}
	if key == wholePresentation {
		c.closeMainEvent(rt)
	}
}

func (c *Control) report(rt *nodeHandle, key document.EventKey, action document.Action, transition string) {
	if key != wholePresentation && c.notes.hold(rt.instance, heldReport{rt.node.Path, key, action, transition}) {
		return
	}
	c.stepApplied(boundary.Applied{Path: rt.node.Path, Event: key, Action: action, Transition: transition, ActionContext: boundary.ActionContext{Origin: Timed, Mirrored: false}})
}

func (c *Control) seek(rt *nodeHandle, value string, startDesc *document.Descriptor, pending bool) {
	state := rt.StateOf(wholePresentation)
	sleeping := state == document.StateSleeping
	desc := startDesc
	if m := rt.media(); m != nil && !sleeping {
		desc = m.Descriptor
	}
	c.askScheduled(boundary.SeekContent{Instance: instanceName(rt.node), Member: c.contentFacts(rt, desc), Value: value,
		Sleeping: sleeping, InstancePresented: rt.InstancePresented(), Pending: pending, Members: c.presentedMembers(rt),
		Paused: state == document.StatePaused})
}

func (c *Control) presentedMembers(rt *nodeHandle) []string {
	if rt.node.Group == nil {
		return []string{rt.node.Path}
	}
	var members []string
	for _, m := range c.groupHandleFor(rt.node.Group).PresentedMembers() {
		members = append(members, m.Path)
	}
	return members
}

func (c *Control) settleInstanceShown(rt *nodeHandle) {
	if !rt.instance.presented() {
		return
	}
	c.publishScheduled(boundary.InstanceStartSettled{Instance: instanceName(rt.node)})
}

func (c *Control) playhead(rt *nodeHandle) float64 {
	if rt.media() == nil {
		return 0
	}
	return c.playheadOf(instanceName(rt.node)).Position
}

func (c *Control) startFrom(rt *nodeHandle) float64 {
	if rt.media() == nil {
		return 0
	}
	return c.kernel.StartFrom(instanceName(rt.node), c.contentFacts(rt, rt.media().Descriptor))
}

func (c *Control) playheadOf(instance string) boundary.ContentPlayhead {
	return c.kernel.Playhead(instance, c.clock.Instant())
}
