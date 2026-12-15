package presentation

import (
	"maps"

	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
)

type nodeRuntime struct {
	PrePaused map[string]bool

	sms      map[document.EventKey]*eventSM
	instance *presentationInstance

	mainEvent     document.Anchor
	lambdaSilent  bool
	changedBuffer bool
}

func (d *nodeRuntime) StateOf(key document.EventKey) document.EventState {
	if sm, ok := d.sms[key]; ok {
		return sm.State
	}
	return document.StateSleeping
}

func (d *nodeRuntime) Occurrences(key document.EventKey) int {
	if sm, ok := d.sms[key]; ok {
		return sm.Occurrences
	}
	return 0
}

func (d *nodeRuntime) AnyPresentationActive() bool {
	for key, sm := range d.sms {
		if key.EventType == document.EventTypePresentation && sm.State != document.StateSleeping {
			return true
		}
	}
	return false
}

func groupPresented(instance *presentationInstance) bool {
	return instance != nil && instance.presented()
}

type runtimeModel struct {
	nodes  map[*document.Node]*nodeRuntime
	groups map[*document.ReuseGroup]*presentationInstance
}

func (m *runtimeModel) storeNode(n *document.Node, d *nodeRuntime) {
	if m.nodes == nil {
		m.nodes = make(map[*document.Node]*nodeRuntime)
	}
	m.nodes[n] = d
}

func (m *runtimeModel) storeGroup(g *document.ReuseGroup, instance *presentationInstance) {
	if m.groups == nil {
		m.groups = make(map[*document.ReuseGroup]*presentationInstance)
	}
	m.groups[g] = instance
}

func (m *runtimeModel) forgetNode(n *document.Node) { delete(m.nodes, n) }

func (m runtimeModel) copy() runtimeModel {
	c := copier{instances: make(map[*presentationInstance]*presentationInstance)}
	out := runtimeModel{nodes: make(map[*document.Node]*nodeRuntime, len(m.nodes)), groups: make(map[*document.ReuseGroup]*presentationInstance, len(m.groups))}
	for g, instance := range m.groups {
		out.groups[g] = c.instance(instance)
	}
	for n, d := range m.nodes {
		out.nodes[n] = c.node(d)
	}
	return out
}

type copier struct {
	instances map[*presentationInstance]*presentationInstance
}

func (c copier) instance(p *presentationInstance) *presentationInstance {
	if p == nil {
		return nil
	}
	if done, ok := c.instances[p]; ok {
		return done
	}
	d := *p
	d.values = p.values.copy()
	c.instances[p] = &d
	return &d
}

func (c copier) node(n *nodeRuntime) *nodeRuntime {
	d := *n
	d.PrePaused = maps.Clone(n.PrePaused)
	d.sms = make(map[document.EventKey]*eventSM, len(n.sms))
	for k, sm := range n.sms {
		cp := *sm
		d.sms[k] = &cp
	}
	d.instance = c.instance(n.instance)
	return &d
}

func (s State) nodeData(n *document.Node) *nodeRuntime { return s.model.nodes[n] }

func (s State) groupInstance(g *document.ReuseGroup) *presentationInstance {
	if g == nil {
		return nil
	}
	return s.model.groups[g]
}

type nodeHandle struct {
	*nodeRuntime

	node *document.Node
}

func (c *Control) handle(node *document.Node, d *nodeRuntime) *nodeHandle {
	return &nodeHandle{nodeRuntime: d, node: node}
}

func (c *Control) handleFor(node *document.Node) *nodeHandle {
	d := c.state.nodeData(node)
	if d == nil {
		d = c.newNodeData(node)
	}
	return c.handle(node, d)
}

func (c *Control) existingHandle(node *document.Node) *nodeHandle {
	if d := c.state.nodeData(node); d != nil {
		return c.handle(node, d)
	}
	return nil
}

func (c *Control) groupHandleFor(g *document.ReuseGroup) *groupHandle {
	if g == nil {
		return nil
	}
	instance := c.state.groupInstance(g)
	if instance == nil {
		instance = &presentationInstance{}
		c.state.storeGroup(g, instance)
	}
	return &groupHandle{instance: instance, state: c.state, group: g}
}

func (c *Control) handleAt(path string) *nodeHandle {
	n := c.state.nodes[path]
	if n == nil {
		c.raise(diagnostic.PathEndsNowhere.New(path, "runtime access ignored: no such component"))
		return nil
	}
	return c.handleFor(n)
}

func (c *Control) newNodeData(node *document.Node) *nodeRuntime {
	d := &nodeRuntime{}
	if node.Group != nil {
		d.instance = c.groupHandleFor(node.Group).instance
	} else {
		d.instance = &presentationInstance{}
	}
	c.state.storeNode(node, d)
	if node.Group == nil && node.IsSettings() {
		c.beginProperties(c.handle(node, d), []*document.Node{node})
	}
	return d
}

func (rt *nodeHandle) media() *document.Media {
	if rt.node == nil {
		return nil
	}
	return rt.node.Media
}

func (rt *nodeHandle) sm(key document.EventKey) *eventSM {
	if rt.sms == nil {
		rt.sms = make(map[document.EventKey]*eventSM)
	}
	sm, ok := rt.sms[key]
	if !ok {
		sm = &eventSM{Key: key}
		sm.Lasting = key.EventType == document.EventTypeAttribution && rt.node != nil && rt.node.Media != nil && rt.node.Media.Imperative()
		rt.sms[key] = sm
	}
	return sm
}

func (c *Control) applyTo(rt *nodeHandle, key document.EventKey, a document.Action) (transition string, changed bool) {
	sm := rt.sm(key)
	gradual := sm.gradual
	transition, changed = sm.Apply(a)
	if changed {
		c.runtimeChanged(rt.node.Path)
	}
	if changed && gradual {
		c.moveChange(rt, key, a)
	}
	if changed && key == wholePresentation && rt.media() != nil {
		c.driveContent(rt, a)
	}
	return transition, changed
}

func (c *Control) noteInstanceChange(rt *nodeHandle, changed bool) {
	c.notes.member(rt.node).changedInstance = changed
	if changed {
		c.runtimeGroupChanged(rt.node)
	}
}

func (c *Control) sweepToSleeping(rt *nodeHandle, key document.EventKey) {
	sm := rt.sm(key)
	if sm.State == document.StateSleeping {
		return
	}
	if sm.gradual {
		c.endChange(rt, key)
	}
	sm.State = document.StateSleeping
	c.runtimeChanged(rt.node.Path)
}
