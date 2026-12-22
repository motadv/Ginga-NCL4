package presentation

import (
	"fmt"
	"time"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
)

func (c *Control) startComponent(facts boundary.ActionContext, node *document.Node, wake document.Anchor) error {
	return c.performStartComponent(facts, node, wake, true)
}

func (c *Control) performStartComponent(facts boundary.ActionContext, node *document.Node, wake document.Anchor, route bool) error {
	c.freezeDescriptor(node)
	if route && c.routeRemote(boundary.ActionRequest{Address: boundary.Address{Path: node.Path},
		Action: document.Start, EventType: document.EventTypePresentation, ActionContext: boundary.ActionContext{Origin: facts.Origin, Mirrored: facts.Mirrored,
			Woken: facts.Woken}}) {
		return nil
	}
	path := node.Path
	c.publishScheduled(boundary.ActionInstructed{Node: node, Action: document.Start})
	if c.readView().stateOf(path) != document.StateSleeping {
		c.raise(diagnostic.TransitionIgnored.New(path, fmt.Sprintf("start ignored: presentation already %s", c.readView().stateOf(path))))
		return nil
	}
	if c.hasPendingStart(c.objectPath(path)) {
		return nil
	}
	if c.joinsPausedInstance(node) {
		c.raise(diagnostic.TransitionIgnored.New(path, "start ignored: its Presentation instance is paused (A.4.2.1)"))
		return nil
	}
	if c.scriptMissing(path) {
		return nil
	}
	if c.groupHandleFor(node.Group).Presented() {
		c.apply(facts, path, wholePresentation, document.Start, facts.Origin)
		return nil
	}
	c.asksDisplay(facts, node, wake)
	return nil
}

func (c *Control) presentInstance(facts boundary.ActionContext, node *document.Node, prepareNode, prepareMembers bool, origin Origin) error {
	g := node.Group
	if g == nil {
		c.step(boundary.Present{Path: node.Path, PrepareNode: prepareNode, PrepareMembers: prepareMembers, ActionContext: boundary.ActionContext{Origin: origin, Mirrored: facts.Mirrored, Woken: facts.Woken}})
		return nil
	}
	c.presentStartingMembers(node, prepareNode, prepareMembers, boundary.ActionContext{Origin: origin, Mirrored: facts.Mirrored, Woken: facts.Woken})
	return nil
}

func (c *Control) presentRequest(r boundary.Present) {
	facts := r.ActionContext

	node := c.state.nodes[r.Path]
	if node == nil {
		return
	}
	if node.Group == nil {
		c.presentPreparing(facts, node, r.PrepareNode, r.Origin)
		return
	}
	c.presentStartingMembers(node, r.PrepareNode, r.PrepareMembers, boundary.ActionContext{Origin: r.Origin, Mirrored: r.Mirrored, Woken: r.Woken})
}

// presentStartingMembers raises one request per starting member, so each member's whole reaction finishes before the next is checked.
func (c *Control) presentStartingMembers(node *document.Node, prepareNode, prepareMembers bool, ctx boundary.ActionContext) {
	c.freezeDescriptor(node.Group.Object())
	starting := c.readView().startingMembers(node)
	for i, m := range starting {
		prepare := prepareMembers
		if i == 0 {
			prepare = prepareNode
		}
		c.step(boundary.PresentMember{Object: node.Path, Path: m.Path, Prepare: prepare, First: i == 0, ActionContext: ctx})
	}
}

func (c *Control) presentMember(r boundary.PresentMember) {
	facts := r.ActionContext

	object, member := c.state.nodes[r.Object], c.state.nodes[r.Path]
	if object == nil || member == nil {
		return
	}
	if !r.First {
		if !c.groupHandleFor(object.Group).Presented() {
			return
		}
		if c.readView().stateOf(member.Path) != document.StateSleeping || !c.freezeSwitchesChoosing(member) {
			return
		}
		c.handleFor(member).FollowMainEvent(c.handleFor(object))
	}
	c.presentPreparing(facts, member, r.Prepare, r.Origin)
}

func (c *Control) beginValues(node *document.Node) {
	rt := c.handleFor(node)
	if !rt.ValuesBegun() {
		c.beginProperties(rt, c.readView().startingMembers(node))
	}
}

func (c *Control) freezeSwitchesChoosing(member *document.Node) bool {
	switches, chosen := c.readView().switchesChoosing(member)
	if !chosen {
		return false
	}
	for _, sw := range switches {
		c.switches.SelectSwitch(sw)
	}
	return true
}

func (c *Control) joinsPausedInstance(node *document.Node) bool {
	return c.groupHandleFor(node.Group).Paused()
}

func (c *Control) presentPreparing(facts boundary.ActionContext, node *document.Node, prepare bool, origin Origin) error {
	path := node.Path
	c.freezeDescriptor(node)
	if prepare && !isNested(node) {
		c.drivePreparationStart(path, c.mainEvent(path))
		c.askScheduled(boundary.CompletePreparation{Path: path})
	}
	c.apply(facts, path, wholePresentation, document.Start, origin)
	return nil
}

func (c *Control) startRepeating(facts boundary.ActionContext, componentPath, name string, repetitions int, repeatDelay boundary.Seconds) error {
	n, err := c.node(componentPath)
	if err != nil {
		return err
	}
	return c.acting(n, name, "start", func(a document.AddressedAnchor) error { return c.start(facts, a, repetitions, repeatDelay) })
}

func (c *Control) start(facts boundary.ActionContext, a document.AddressedAnchor, repetitions int, repeatDelay boundary.Seconds) error {
	return c.performStart(facts, a, repetitions, repeatDelay, true)
}

func (c *Control) performStart(facts boundary.ActionContext, a document.AddressedAnchor, repetitions int, repeatDelay boundary.Seconds, route bool) error {
	n := a.Node()
	c.freezeDescriptor(n)
	if route && c.routeRemote(boundary.ActionRequest{Address: boundary.Address{Path: n.Path, Interface: string(a.Anchor())},
		Action: document.Start, EventType: document.EventTypePresentation,
		Repetitions: repetitions, RepeatDelay: repeatDelay, ActionContext: boundary.ActionContext{Origin: facts.Origin, Mirrored: facts.Mirrored},
	}) {
		return nil
	}
	if key, restart, ok := c.restartOf(a); ok && c.readView().stateOf(n.Path) == document.StateSleeping && !c.joinsPausedInstance(n) &&
		(route || repetitions != 0 || repeatDelay != 0) {
		c.askScheduled(boundary.SetContentRepetitions{Path: n.Path, Event: key, Repetitions: repetitions, Delay: repeatDelay, Restart: restart})
	}
	return c.performAct(facts, a, document.Start, route)
}

func (c *Control) restartOf(a document.AddressedAnchor) (document.EventKey, boundary.Restart, bool) {
	node := a.Node()
	switch area := c.actedArea(a, document.Start); {
	case area != nil:
		key := presentationKey(area.Anchor())
		return key, boundary.RestartAnchor{Anchor: area.Anchor()}, true
	case node.IsComposite():
		return wholePresentation, boundary.RestartNode{}, true
	case node.PresentsContent():
		return wholePresentation, boundary.RestartMedia{}, true
	}
	return document.EventKey{}, nil, false
}

func (c *Control) restart(facts boundary.ActionContext, r boundary.ContentRestart) {
	node := c.state.nodes[r.Path]
	if c.existingHandle(node) == nil {
		return
	}
	var err error
	switch restart := r.Restart.(type) {
	case boundary.RestartAssign:
		c.assign(facts, document.AddressedAnchorOf(node, restart.Anchor), restart.Value, changeSpan{restart.Duration, restart.By})
	case boundary.RestartAnchor:
		err = c.startAnchor(facts, node, node.AreaAt(restart.Anchor))
	case boundary.RestartNode:
		err = c.startNode(facts, node)
	case boundary.RestartMedia:
		err = c.startComponent(facts, node, document.LambdaAnchor)
	}
	c.fail(err)
}

func (c *Control) startNode(facts boundary.ActionContext, node *document.Node) error {
	return c.performStartNode(facts, node, true)
}

func (c *Control) performStartNode(facts boundary.ActionContext, node *document.Node, route bool) error {
	if node.PresentsContent() {
		return c.performStartComponent(facts, node, document.LambdaAnchor, route)
	}
	c.publishScheduled(boundary.ActionInstructed{Node: node, Action: document.Start})
	if node.Type == document.NodeSwitch {
		return c.startSwitch(facts, node)
	}
	err := c.startPorts(facts, node)
	if node == c.root {
		c.publishScheduled(boundary.CascadeEnded{Node: node, Action: document.Start})
	}
	return err
}

func (c *Control) startPorts(facts boundary.ActionContext, node *document.Node) error {
	for _, p := range node.Ports {
		start := func(a document.AddressedAnchor) error { return c.start(facts, a, 0, 0) }
		if err := c.acting(node, p.ID, "start", start); err != nil {
			return err
		}
	}
	return nil
}

func (c *Control) Start(facts boundary.ActionContext, componentPath, name string) error {
	return c.startRepeating(facts, componentPath, name, 0, 0)
}

func (c *Control) startCodeArea(facts boundary.ActionContext, node *document.Node, a *document.Area) error {
	key := presentationKey(a.Anchor())
	if state := c.readView().stateOfKey(node.Path, key); state != document.StateSleeping {
		c.raise(diagnostic.TransitionIgnored.New(node.Path+"."+a.ID, fmt.Sprintf("start ignored: area already %s (A.4.5 p.188)", state)))
		return nil
	}
	if c.readView().stateOf(node.Path) == document.StateSleeping {
		object := c.objectPath(node.Path)
		if c.hasPendingStart(object) {
			c.askScheduled(boundary.JoinPendingStartArea{Object: object, Path: node.Path, Anchor: a.Anchor(), Woke: false})
			return nil
		}
		facts.Woken = true
		// The area's start was already routed, so the media it wakes starts without asking again.
		err := c.performStartComponent(facts, node, a.Anchor(), false)
		facts.Woken = false
		if err != nil {
			return err
		}
		c.step(boundary.StartArea{Path: node.Path, Anchor: a.Anchor(), ActionContext: boundary.ActionContext{Origin: facts.Origin, Mirrored: facts.Mirrored}})
		return nil
	}
	c.apply(facts, node.Path, key, document.Start, facts.Origin)
	return nil
}

func (c *Control) actOnCodeArea(facts boundary.ActionContext, node *document.Node, a *document.Area, action document.Action) error {
	key := presentationKey(a.Anchor())
	if !c.apply(facts, node.Path, key, action, facts.Origin) {
		c.raise(diagnostic.TransitionIgnored.New(node.Path+"."+a.ID, fmt.Sprintf("%s ignored: no transition from %s (Table A.22)", actionName(action), c.readView().stateOfKey(node.Path, key))))
	}
	return nil
}

func (c *Control) startAnchor(facts boundary.ActionContext, node *document.Node, a *document.Area) error {
	return c.performStartAnchor(facts, node, a, true)
}

func (c *Control) performStartAnchor(facts boundary.ActionContext, node *document.Node, a *document.Area, route bool) error {
	c.freezeDescriptor(node)
	if route && c.routeRemote(boundary.ActionRequest{Address: boundary.Address{Path: node.Path, Interface: string(a.Anchor())},
		Action: document.Start, EventType: document.EventTypePresentation, ActionContext: boundary.ActionContext{Origin: facts.Origin, Mirrored: facts.Mirrored,
			Woken: facts.Woken}}) {
		return nil
	}
	if c.isImperative(node.Path) {
		return c.startCodeArea(facts, node, a)
	}
	if c.joinsPausedInstance(node) {
		c.publishScheduled(boundary.ActionInstructed{Node: node, Action: document.Start})
		c.raise(diagnostic.TransitionIgnored.New(node.Path+"."+string(a.Anchor()), "start ignored: its Presentation instance is paused (A.4.2.1)"))
		return nil
	}
	if c.groupHandleFor(node.Group).Presented() {
		return c.performStartComponent(facts, node, document.LambdaAnchor, route)
	}
	if !c.chooseMainEvent(c.handleFor(node), a) {
		c.publishScheduled(boundary.ActionInstructed{Node: node, Action: document.Start})
		c.raise(diagnostic.TransitionIgnored.New(node.Path+"."+string(a.Anchor()), fmt.Sprintf("start ignored: media already %s (A.4.2.1)", c.readView().stateOf(node.Path))))
		return nil
	}
	return c.performStartComponent(facts, node, document.LambdaAnchor, route)
}

func (c *Control) run() error {
	// Both facts come before the body starts, so a script's first call reads the presented settings.
	c.publish(boundary.ApplicationStarted{})
	c.documentStarted()
	return c.askBodyStart("", time.Time{})
}

func (c *Control) startBody(facts boundary.ActionContext, interfaceID string) error {
	c.publishScheduled(boundary.ActionInstructed{Node: c.root, Action: document.Start})
	var err error
	if interfaceID != "" {
		err = c.acting(c.root, interfaceID, "start", func(a document.AddressedAnchor) error { return c.start(facts, a, 0, 0) })
	} else {
		err = c.startPorts(facts, c.root)
	}
	c.publishScheduled(boundary.CascadeEnded{Node: c.root, Action: document.Start})
	return err
}

func actOn(c *Control, facts boundary.ActionContext, a boundary.Act) error {
	switch a.Action {
	case boundary.Start:
		return c.Start(facts, a.Path, a.Interface)
	case boundary.Stop:
		return c.Stop(facts, a.Path, a.Interface)
	case boundary.Pause:
		return c.Pause(facts, a.Path, a.Interface)
	case boundary.Resume:
		return c.Resume(facts, a.Path, a.Interface)
	case boundary.Abort:
		return c.Abort(facts, a.Path, a.Interface)
	}
	return c.Set(facts, a.Path, a.Interface, a.Value)
}

func (c *Control) startArea(r boundary.StartArea) {
	facts := r.ActionContext

	if c.readView().stateOf(r.Path) == document.StateSleeping {
		return
	}
	c.apply(facts, r.Path, presentationKey(r.Anchor), document.Start, r.Origin)
}

func areasAt(node *document.Node, anchors []document.Anchor) []*document.Area {
	var areas []*document.Area
	for _, anchor := range anchors {
		for i := range node.Media.Areas {
			if a := &node.Media.Areas[i]; a.Anchor() == anchor {
				areas = append(areas, a)
				break
			}
		}
	}
	return areas
}

func (c *Control) selectByKey(key, focusSelectedPath string) {
	objects := c.readView().presentedObjects()
	selection := document.EventKey{EventType: document.EventTypeSelection, Key: key}
	for _, n := range objects {
		for _, path := range c.notifiedPaths(n.Path, document.EventTypeSelection) {
			c.step(boundary.Apply{Path: path, Event: selection, Action: document.Start,
				NamedKeyOnly: c.objectPath(path) != focusSelectedPath, ActionContext: boundary.ActionContext{Origin: Reported},
			})
		}
	}
}

func (c *Control) isImperative(path string) bool { return isImperativeIn(c.state.nodes, path) }

func (c *Control) scriptMissing(path string) bool {
	if !c.isImperative(path) {
		return false
	}
	if err := c.kernel.ScriptError(c.objectPath(path)); err != "" {
		c.raise(diagnostic.TransitionIgnored.New(path, fmt.Sprintf("start ignored: %v (A.4.5 p.188)", err)))
		return true
	}
	return false
}
