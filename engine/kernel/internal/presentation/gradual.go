package presentation

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
	"ncl4/engine/ncl/propertyrule"
)

// changeSpan keeps by beside duration, as a by without a duration changes nothing (A.3.14 pp.141–142).
type changeSpan struct {
	duration boundary.Seconds
	by       string
}

func (g changeSpan) instant() bool { return g.duration <= 0 }

func attributionKey(property document.Anchor) document.EventKey {
	return document.EventKey{Anchor: property, EventType: document.EventTypeAttribution}
}

// changeRunning says the property's Gradual attribution occurs or is paused, so a start on it finds no transition (Table A.22).
func (c *Control) changeRunning(n *document.Node, property document.Anchor) bool {
	rt := c.existingHandle(n)
	if rt == nil {
		return false
	}
	sm := rt.sms[attributionKey(property)]
	return sm != nil && sm.gradual && sm.State != document.StateSleeping
}

// gradualOn keeps a set's duration only where its property can change gradually; any other set is instant, with a warning (A.3.14 p.141).
func (c *Control) gradualOn(a document.AddressedAnchor, over changeSpan) changeSpan {
	if over.instant() {
		return over
	}
	if reason := notGradual(a.Node(), a.Anchor()); reason != "" {
		c.raiseInstant(a, over, reason)
		return changeSpan{}
	}
	return over
}

func notGradual(n *document.Node, property document.Anchor) string {
	switch {
	case property == currentTimeProperty:
		return "currentTime moves the content, not a value"
	case n.Media == nil || n.Type == document.NodeEffect:
		return "only a media's presentation properties change gradually"
	case n.IsSettings():
		return "a settings node's properties change at once"
	case n.Media.Imperative():
		return "an imperative object's script owns its properties"
	case !propertyrule.Gradual(propertyrule.Media, string(property)):
		return "its rule reads no number, length or colour"
	}
	return ""
}

func (c *Control) raiseInstant(a document.AddressedAnchor, over changeSpan, reason string) {
	c.raise(diagnostic.InstantAttribution.New(a.Node().Path+"."+string(a.Anchor()),
		fmt.Sprintf("set over %gs assigned at once: %s", float64(over.duration), reason)))
}

// startGradual applies the set as one A.22 start that also holds the changing value; it reports false when the value must be assigned at once.
func (c *Control) startGradual(facts boundary.ActionContext, rt *nodeHandle, a document.AddressedAnchor, value string, over changeSpan) bool {
	property := a.Anchor()
	values, err := c.changes(rt, string(property), value, over)
	if err != nil {
		c.raiseInstant(a, over, err.Error())
		return false
	}
	sleeping := rt.StateOf(wholePresentation) == document.StateSleeping && !rt.ValuesBegun()
	store := c.properties(rt)
	for _, m := range values {
		store.hold(m.name, m.value, sleeping)
	}
	c.runtimeGroupChanged(rt.node)
	c.publishScheduled(boundary.PropertyChanged{Path: rt.node.Path, Property: string(property), Value: value})
	if !facts.Mirrored && isNested(rt.node) {
		c.ask(boundary.SetNestedProperty{MediaPath: rt.node.Path, Property: string(property), Value: value, At: c.now})
	}
	rt.sm(attributionKey(property)).gradual = true
	c.publishScheduled(boundary.GradualAttributionStarted{Path: rt.node.Path, Property: property,
		Due: c.now.Add(over.duration.Duration()), OnDevice: onDevice(rt)})
	c.notifyAttribution(facts, rt.node.Path, property)
	return true
}

func onDevice(rt *nodeHandle) bool {
	return rt.media() != nil && rt.media().Placement() != ""
}

type changingValue struct {
	name  string
	value propertyrule.Value
}

// changes starts each value the set changes from the value it holds now: a List property's members change one by one (A.3.6 p.119).
func (c *Control) changes(rt *nodeHandle, property, value string, over changeSpan) ([]changingValue, error) {
	members := []propertyrule.Member{{Name: property, Value: value}}
	if propertyrule.Members(property) != nil {
		var err error
		if members, err = propertyrule.SplitList(property, value); err != nil {
			return nil, err
		}
	}
	store := c.properties(rt)
	var values []changingValue
	warned := false
	for _, m := range members {
		from := store.Value(m.Name)
		if from == "" {
			return nil, fmt.Errorf("%s holds no value to change from", m.Name)
		}
		start, err := propertyrule.Ruled(propertyrule.Media, m.Name, from)
		if err != nil {
			return nil, err
		}
		end, err := propertyrule.Ruled(propertyrule.Media, m.Name, m.Value)
		if err != nil {
			return nil, err
		}
		by, err := propertyrule.Step(over.by, m.Value)
		if err != nil && !warned {
			warned = true
			c.raise(diagnostic.StepUnit.New(rt.node.Path+"."+property,
				fmt.Sprintf("set of %s to %q by %q changes linearly: %v", property, value, over.by, err)))
		}
		v, err := propertyrule.Changing(m.Name, start, end, c.now, over.duration.Duration(), by)
		if errors.Is(err, propertyrule.ErrMixedUnits) {
			v, err = c.changeInPixels(rt, m.Name, start, end, over.duration, by)
		}
		if err != nil {
			return nil, err
		}
		values = append(values, changingValue{m.Name, v})
	}
	return values, nil
}

// changeInPixels resolves lengths written in different units to pixels against the region, as final geometry is (ADR gradual-attribution).
func (c *Control) changeInPixels(rt *nodeHandle, name string, start, end propertyrule.Value, duration boundary.Seconds, by float64) (propertyrule.Value, error) {
	axis, _ := propertyrule.AxisOf(name)
	region, ok := c.regionPixels(rt, axis)
	if !ok {
		return propertyrule.Value{}, errors.New("its ends are in different units and no Display record gives the region's size in pixels")
	}
	from, to := propertyrule.InPixels(start, region), propertyrule.InPixels(end, region)
	if strings.HasSuffix(end.Text(), "%") {
		by = by / 100 * region
	}
	return propertyrule.Changing(name, from, to, c.now, duration.Duration(), by)
}

// changedNames are the values an attribution event changes: a List property's members, or the property itself.
func changedNames(property document.Anchor) []string {
	if members := propertyrule.Members(string(property)); members != nil {
		return members
	}
	return []string{string(property)}
}

// moveChange follows a Gradual attribution's event: a pause freezes the value, a resume continues it, a stop or abort keeps the value reached (A.4.2.2–A.4.2.5).
func (c *Control) moveChange(rt *nodeHandle, key document.EventKey, a document.Action) {
	store := c.properties(rt)
	switch a {
	case document.Pause:
		for _, name := range changedNames(key.Anchor) {
			store.pause(name)
		}
		c.runtimeGroupChanged(rt.node)
		c.publish(boundary.GradualAttributionPaused{Path: rt.node.Path, Property: key.Anchor})
	case document.Resume:
		var due time.Time
		resumed := false
		for _, name := range changedNames(key.Anchor) {
			if at, ok := store.resume(name); ok {
				due, resumed = at, true
			}
		}
		c.runtimeGroupChanged(rt.node)
		if resumed {
			c.publishScheduled(boundary.GradualAttributionResumed{Path: rt.node.Path, Property: key.Anchor, Due: due, OnDevice: onDevice(rt)})
		}
	case document.Stop, document.Abort:
		c.endChange(rt, key)
	}
}

// endChange fixes the value the change reached now, which is its end value once its duration is up.
func (c *Control) endChange(rt *nodeHandle, key document.EventKey) {
	rt.sm(key).gradual = false
	store := c.properties(rt)
	for _, name := range changedNames(key.Anchor) {
		store.fix(name)
	}
	c.runtimeGroupChanged(rt.node)
	c.publish(boundary.GradualAttributionEnded{Path: rt.node.Path, Property: key.Anchor})
}

// endGradual applies the stops a change's completion brings, with the end value (A.4.2.6 p.182).
func (c *Control) endGradual(r boundary.EndGradualAttribution) {
	rt := c.existingHandle(c.state.nodes[r.Path])
	if rt == nil {
		return
	}
	key := attributionKey(r.Property)
	if sm := rt.sms[key]; sm == nil || !sm.gradual || sm.State != document.StateOccurring {
		return
	}
	c.apply(boundary.ActionContext{Origin: Timed}, r.Path, key, document.Stop, Timed)
}

// carryToChanges ends running changes silently on the media's stop, as they would have ended after it (A.4.2.2–A.4.2.5, A.4.2.9 p.182).
func (c *Control) carryToChanges(rt *nodeHandle, a document.Action) {
	for _, key := range runningChanges(rt) {
		state := rt.StateOf(key)
		switch {
		case a == document.Stop:
			c.sweepToSleeping(rt, key)
		case a == document.Abort, a == document.Pause && state == document.StateOccurring, a == document.Resume && state == document.StatePaused:
			c.fire(rt, key, a)
		}
	}
}

func runningChanges(rt *nodeHandle) []document.EventKey {
	var keys []document.EventKey
	for key, sm := range rt.sms {
		if sm.gradual && sm.State != document.StateSleeping {
			keys = append(keys, key)
		}
	}
	slices.SortFunc(keys, func(a, b document.EventKey) int { return strings.Compare(string(a.Anchor), string(b.Anchor)) })
	return keys
}

// regionPixels is how long, in pixels, the media's region chain leaves it along axis, on the Player's screen.
func (c *Control) regionPixels(rt *nodeHandle, axis propertyrule.Axis) (float64, bool) {
	width, height, ok := c.kernel.Screen()
	if !ok || rt.media() == nil {
		return 0, false
	}
	screen := float64(width)
	if axis.Size == "height" {
		screen = float64(height)
	}
	var chain []map[string]propertyrule.Length
	for _, r := range rt.media().RegionAncestors {
		geometry := map[string]propertyrule.Length{}
		for name, text := range r.Geometry() {
			if l, err := propertyrule.ParseLength(propertyrule.Region, name, text); err == nil {
				geometry[name] = l
			}
		}
		chain = append(chain, geometry)
	}
	return propertyrule.RegionSize(chain, axis, screen), true
}
