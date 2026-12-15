package presentation

import (
	"fmt"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
)

// assignedValue reads a $ value only now, so it sees what the actions handled before this set wrote.
func (c *Control) assignedValue(request boundary.ActionRequest) (string, bool) {
	from := request.ValueFrom
	if from == nil {
		return request.Value, true
	}
	n := c.state.nodes[from.Address.Path]
	if n == nil {
		return "", false
	}
	a, failure := c.actingAddressing().ReadingPath(n, from.Address.Interface)
	if failure != nil {
		c.raisePathFailure(diagnostic.ValueUnreadable, "$"+from.Role+" not read", failure)
		return "", false
	}
	return c.readView().assessedProperty(a), true
}

func (c *Control) Set(facts boundary.ActionContext, componentPath, name, value string) error {
	n, err := c.node(componentPath)
	if err != nil {
		return err
	}
	return c.reading(n, name, "set", func(a document.AddressedAnchor) error {
		c.setLogged(facts, a, value, 0, 0)
		return nil
	})
}

func (c *Control) setRepeating(facts boundary.ActionContext, a document.AddressedAnchor, value string, repetitions int, repeatDelay boundary.Seconds) error {
	return c.performSetRepeating(facts, a, value, repetitions, repeatDelay, changeSpan{}, true)
}

func (c *Control) performSetRepeating(facts boundary.ActionContext, a document.AddressedAnchor, value string, repetitions int, repeatDelay boundary.Seconds, over changeSpan, route bool) error {
	if route && c.routeRemote(boundary.ActionRequest{Address: boundary.Address{Path: a.Node().Path, Interface: string(a.Anchor())},
		Action: document.Start, EventType: document.EventTypeAttribution, Value: value,
		Repetitions: repetitions, RepeatDelay: repeatDelay, Duration: over.duration, By: over.by,
		ActionContext: boundary.ActionContext{Origin: facts.Origin, Mirrored: facts.Mirrored}}) {
		return nil
	}
	if err := c.ruleRefusal(a, value); err != nil {
		return err
	}
	if c.changeRunning(a.Node(), a.Anchor()) {
		c.raise(diagnostic.TransitionIgnored.New(a.Node().Path, fmt.Sprintf("set of %s ignored: its Gradual attribution occurs, and Table A.22 has no start from occurring", a.Anchor())))
		return nil
	}
	over = c.gradualOn(a, over)
	key := attributionKey(a.Anchor())
	c.askScheduled(boundary.SetContentRepetitions{Path: a.Node().Path, Event: key, Repetitions: repetitions, Delay: repeatDelay,
		Restart: boundary.RestartAssign{Anchor: a.Anchor(), Value: value, Duration: over.duration, By: over.by}})
	c.performAssign(facts, a, value, over, route)
	return nil
}

func (c *Control) ruleRefusal(a document.AddressedAnchor, value string) error {
	property := a.Anchor()
	if property != currentTimeProperty && !c.handleFor(a.Node()).FollowsItsRule(string(property), value) {
		return fmt.Errorf("%s.%s=%q is not a value its rule allows (A.3.6 p.119, A.3.7 p.122)", a.Node().Path, property, value)
	}
	return nil
}

func (c *Control) setLogged(facts boundary.ActionContext, a document.AddressedAnchor, value string, repetitions int, repeatDelay boundary.Seconds) {
	c.performSetLogged(facts, a, value, repetitions, repeatDelay, changeSpan{}, true)
}

func (c *Control) performSetLogged(facts boundary.ActionContext, a document.AddressedAnchor, value string, repetitions int, repeatDelay boundary.Seconds, over changeSpan, route bool) {
	if err := c.performSetRepeating(facts, a, value, repetitions, repeatDelay, over, route); err != nil {
		c.raise(diagnostic.ValueIgnored.New(a.Node().Path+"."+string(a.Anchor()), fmt.Sprintf("set to %q ignored: %v", value, err)))
	}
}

// assign starts a repetition, a new Gradual attribution from the value the property holds then when over lasts.
func (c *Control) assign(facts boundary.ActionContext, a document.AddressedAnchor, value string, over changeSpan) {
	c.performAssign(facts, a, value, over, true)
}

func (c *Control) performAssign(facts boundary.ActionContext, a document.AddressedAnchor, value string, over changeSpan, route bool) {
	componentPath, property := a.Node().Path, a.Anchor()
	if route && c.routeRemote(boundary.ActionRequest{Address: boundary.Address{Path: componentPath, Interface: string(property)},
		Action: document.Start, EventType: document.EventTypeAttribution, Value: value, Duration: over.duration, By: over.by,
		ActionContext: boundary.ActionContext{Origin: facts.Origin, Mirrored: facts.Mirrored}}) {
		return
	}
	if property == currentTimeProperty {
		c.setCurrentTime(componentPath, value)
		return
	}
	if !over.instant() && c.startGradual(facts, c.handleFor(a.Node()), a, value, over) {
		return
	}
	if !c.setProperty(c.handleFor(a.Node()), string(property), value) {
		c.raise(diagnostic.ValueIgnored.New(componentPath+"."+string(property), fmt.Sprintf("set to %q ignored: not a value its rule allows", value)))
		return
	}
	if a.Node().IsSettings() {
		c.publish(boundary.RuntimeChanged{All: true})
	}
	if !facts.Mirrored && isNested(a.Node()) {
		c.ask(boundary.SetNestedProperty{MediaPath: componentPath, Property: string(property), Value: value, At: c.now})
	}
	c.notifyAttribution(facts, componentPath, property)
}

func (c *Control) notifyAttribution(facts boundary.ActionContext, path string, property document.Anchor) {
	sharing := c.sharingAttribution(path, property)
	key := document.EventKey{Anchor: property, EventType: document.EventTypeAttribution}
	if !c.apply(facts, path, key, document.Start, facts.Origin) {
		c.ask(boundary.PostScriptAttribution{Path: path, Property: string(property)})
		c.settleIfQuiet()
	}
	for _, m := range sharing {
		c.apply(facts, m.Path, key, document.Start, Followed)
	}
}

func (c *Control) sharingAttribution(path string, property document.Anchor) []*document.Node {
	n := mediaAt(c.state.nodes, path)
	if n == nil || n.Group == nil || (property == currentTimeProperty && c.readView().stateOf(path) == document.StateSleeping) {
		return nil
	}
	return c.groupHandleFor(n.Group).OtherPresentedDefining(n, property)
}

const currentTimeProperty = document.CurrentTimeAnchor

func (c *Control) setCurrentTime(path, value string) {
	rt := c.handleAt(path)
	if rt == nil {
		return
	}
	var startDesc *document.Descriptor
	if n := mediaAt(c.state.nodes, c.objectPath(path)); n != nil {
		startDesc = c.switches.WouldSelectDescriptor(n)
	}
	c.seek(rt, value, startDesc, c.startWaitsAt(path))
}

// startWaitsAt says path's own start waits for its display, so a seek places that start.
func (c *Control) startWaitsAt(path string) bool {
	p, ok := c.kernel.Pending(c.objectPath(path))
	return ok && p.Path == path
}

func (c *Control) setSetting(facts boundary.ActionContext, r boundary.SettingAttributed) {
	n := mediaAt(c.state.nodes, r.Path)
	if n == nil {
		return
	}
	_ = c.reading(n, r.Variable, "set", func(a document.AddressedAnchor) error {
		c.setLogged(facts, a, r.Value, 0, 0)
		return nil
	})
}
