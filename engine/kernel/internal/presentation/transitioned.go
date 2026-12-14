package presentation

import (
	"errors"
	"fmt"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
)

type Origin = boundary.TransitionOrigin

const (
	Commanded   = boundary.TransitionCommanded
	Timed       = boundary.TransitionTimed
	Reported    = boundary.TransitionReported
	Followed    = boundary.TransitionFollowed
	Displayed   = boundary.TransitionDisplayed
	Invalidated = boundary.TransitionInvalidated
)

const maxReactionDepth = 256

func (c *Control) applyRequest(r boundary.Apply) {
	c.applyWith(r.Path, r.Event, r.Action, r.Origin, r.Mirrored, r.Woken, r.NamedKeyOnly)
}

func (c *Control) apply(facts boundary.ActionContext, path string, key document.EventKey, action document.Action, origin Origin) bool {
	return c.applyWith(path, key, action, origin, facts.Mirrored, facts.Woken, false)
}

func (c *Control) applyWith(path string, key document.EventKey, action document.Action, origin Origin, mirrored, woken, namedKeyOnly bool) bool {
	rt := c.handleAt(path)
	if rt == nil {
		return false
	}
	if c.reactionDepth >= maxReactionDepth {
		c.raise(diagnostic.LinkCycle.New(path, fmt.Sprintf("reaction depth exceeded before %s at %s: action dropped", actionName(action), path)))
		return false
	}
	if key == wholePresentation && action == document.Start && rt.StateOf(key) == document.StateSleeping {
		c.beginValues(c.state.nodes[path])
	}
	transition, changed := c.applyTo(rt, key, action)
	if !changed {
		if origin != Reported && key == wholePresentation {
			c.raise(diagnostic.TransitionIgnored.New(path, fmt.Sprintf("%s on %s ignored: no transition from %s", actionName(action), key.EventType, rt.StateOf(key))))
		}
		return false
	}
	c.stepApplied(boundary.Applied{
		Path: path, Event: key, Action: action, Transition: transition,
		NamedKeyOnly: namedKeyOnly, ActionContext: boundary.ActionContext{Origin: origin, Mirrored: mirrored, Woken: woken},
	})
	if key == wholePresentation {
		c.closeMainEvent(rt)
	}
	return true
}

func (c *Control) applied(r boundary.Applied) {

	c.reactionDepth++

	// Content time has heard the start, so its playhead now says whether this start is a silent seek.
	if r.Event == wholePresentation && r.Action == document.Start {
		if rt := c.existingHandle(c.state.nodes[r.Path]); rt != nil {
			rt.lambdaSilent = c.playhead(rt) > 0
		}
	}

	payload := c.transitioned(r)
	c.publish(boundary.TransitionRecorded{Transition: payload})
	var held []heldReport
	var following []followingMember
	if r.Event == wholePresentation {
		if rt := c.existingHandle(c.state.nodes[r.Path]); rt != nil {
			held, following = c.releaseSharedChange(rt)
		}
	}
	c.releaseSwitchChoice(r.Path, r.Event, r.Action)
	c.endParentPause(r.Path, r.Event, r.Transition)
	if node := c.state.nodes[r.Path]; r.Event == wholePresentation && isNested(node) && (r.Action == document.Stop || r.Action == document.Abort) {
		// After the parent's derived action, so Links have released a paused parent's Links before key control returns.
		c.publish(boundary.NestedDocumentEnded{Object: c.objectPath(r.Path)})
	}
	for _, h := range held {
		c.stepApplied(boundary.Applied{Path: h.Path, Event: h.Key, Action: h.Action, Transition: h.Transition, ActionContext: boundary.ActionContext{Origin: Timed, Mirrored: r.Mirrored}})
	}
	for _, m := range following {
		c.stepApplied(boundary.Applied{Path: m.Node.Path, Event: r.Event, Action: r.Action, Transition: m.Transition, ActionContext: boundary.ActionContext{Origin: r.Origin, Mirrored: r.Mirrored}})
		c.closeMainEvent(c.handleFor(m.Node))
	}
	c.publishScheduled(payload)
	c.step(boundary.TransitionDone{})
}

func (c *Control) transitionDone() {
	c.reactionDepth = max(c.reactionDepth-1, 0)
	c.unsettled--
	if c.unsettled < 0 {
		c.fail(errors.New("a TransitionDone came with no Applied stepped"))
		c.unsettled = 0
	}
	c.settleIfQuiet()
}

func (c *Control) transitioned(r boundary.Applied) boundary.Transitioned {
	object := c.objectPath(r.Path)
	var playhead boundary.ContentPlayhead
	if rt := c.existingHandle(c.state.nodes[r.Path]); rt != nil && rt.media() != nil {
		playhead = c.playheadOf(instanceName(rt.node))
	}
	changed := false
	if r.Event == wholePresentation {
		if rt := c.existingHandle(c.state.nodes[r.Path]); rt != nil {
			changed = c.takeChangedInstance(rt)
		}
	}
	return boundary.Transitioned{
		Path: r.Path, Object: object, Event: r.Event, Action: r.Action, Transition: r.Transition,
		Origin: r.Origin, Playhead: playhead, At: c.now, Changed: changed, Mirrored: r.Mirrored,
		Woken:        r.Woken,
		NamedKeyOnly: r.NamedKeyOnly,
	}
}

func (c *Control) objectPath(path string) string {
	if n := mediaAt(c.state.nodes, path); n != nil {
		return instanceName(n)
	}
	return path
}

func (c *Control) releaseSwitchChoice(path string, key document.EventKey, action document.Action) {
	switch key.EventType {
	case document.EventTypePresentation:
		c.switches.ReleaseIfIdle(path)
		if object := c.objectPath(path); object != path {
			c.switches.ReleaseIfIdle(object)
		}
	case document.EventTypePreparation:
		if action == document.Abort {
			c.releasePreparationChoice(path, true, c.handleAt(path).changedBuffer)
		}
	}
}

func (c *Control) releasePreparationChoice(path string, held, emptied bool) {
	object := c.objectPath(path)
	if emptied || (held && object != path) {
		c.switches.ReleaseIfIdle(path)
	}
	if emptied && object != path {
		c.switches.ReleaseIfIdle(object)
	}
}

var actionNames = map[document.Action]string{document.Start: "start", document.Stop: "stop", document.Abort: "abort", document.Pause: "pause", document.Resume: "resume"}

func actionName(a document.Action) string {
	if name, ok := actionNames[a]; ok {
		return name
	}
	return "?"
}

func (c *Control) handleAutonomousEvent(facts boundary.ActionContext, event boundary.AutonomousEvent, notif boundary.Report) (reporter string) {
	eventType, ok := boundary.EventTypeOfClass[event.EventClass]
	if !ok {
		return ""
	}

	smKey := document.EventKey{
		Anchor:    document.Anchor(event.InterfaceID),
		EventType: eventType,
	}

	if eventType == document.EventTypePresentation && c.isImperative(event.ComponentPath) {
		c.raise(diagnostic.PresentationReportIgnored.New(event.ComponentPath, "presentation report of an NCLua object dropped: its script reports it"))
		return ""
	}

	if eventType == document.EventTypePresentation && event.InterfaceID != "" {
		c.raise(diagnostic.PresentationReportIgnored.New(event.ComponentPath, fmt.Sprintf("presentation report of anchor %q dropped: anchors belong to Presentation control", event.InterfaceID)))
		return ""
	}

	paths := c.notifiedPaths(event.ComponentPath, eventType)
	if len(paths) == 0 {
		c.raise(diagnostic.PresentationReportIgnored.New(event.ComponentPath, fmt.Sprintf("%s report dropped: no member of its Reuse group is presented", eventType)))
	}
	for _, path := range paths {
		action, ok := actionForReportedState(c.readView().stateOfKey(path, smKey), notif.State)
		if !ok {
			continue
		}
		c.apply(facts, path, smKey, action, Reported)
	}
	return event.ComponentPath
}

func (c *Control) notifiedPaths(path, eventType string) []string {
	n := mediaAt(c.state.nodes, path)
	if (eventType != document.EventTypeSelection && eventType != document.EventTypePresentation) || n == nil || n.Group == nil {
		return []string{path}
	}
	var paths []string
	for _, m := range c.groupHandleFor(n.Group).PresentedMembers() {
		paths = append(paths, m.Path)
	}
	return paths
}

func actionForReportedState(cur document.EventState, reported string) (document.Action, bool) {
	switch reported {
	case boundary.StateOccurring:
		if cur == document.StatePaused {
			return document.Resume, true
		}
		return document.Start, true
	case boundary.StateSleeping:
		return document.Stop, true
	case boundary.StatePaused:
		return document.Pause, true
	}
	return 0, false
}
