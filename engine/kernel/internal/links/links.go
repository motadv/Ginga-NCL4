// Package links is the Links Kernel module: the link index, conditions and immediate actions (A.3.8–A.3.9).
package links

import (
	"maps"
	"slices"
	"sort"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
)

// ref names a Link by document identity, so the State holds no node and survives a rebound document.
type ref = boundary.LinkRef

// refOf names an unnamed Link by its place among its owner's unnamed Links; removing one renumbers those after it.
func refOf(owner *document.Node, link *document.Link) ref {
	if link.ID != "" {
		return ref{Owner: owner.Path, ID: link.ID}
	}
	unnamed := 0
	for _, l := range owner.Links {
		if l == link {
			break
		}
		if l.ID == "" {
			unnamed++
		}
	}
	return ref{Owner: owner.Path, Unnamed: unnamed + 1}
}

type index map[boundary.TriggerEvent][]ref

type State struct {
	index   index
	latches latches
	delays  delays
	held    heldByContext
	// placementHeld holds the authored Links that read a node whose Placement is a class (A.3.20.4 p.160).
	placementHeld map[ref]bool
	suspension
}

func Open(v Reader) State {
	s := State{index: index{}, latches: latches{}, held: heldByContext{}, placementHeld: map[ref]bool{},
		suspension: suspension{stopping: map[string]int{}, droppedAt: map[string]uint64{}}}
	s.index.addTree(v.Addressing(), v.Root())
	return s
}

func (s State) Copy() State {
	s.index, s.latches, s.delays, s.held = s.index.copy(), s.latches.copy(), s.delays.copy(), s.held.copy()
	s.placementHeld = maps.Clone(s.placementHeld)
	s.suspension = s.suspension.copy()
	return s
}

// Handle stops a Trigger at the first Link that fires, so the composer runs its actions before the next is checked.
func Handle(v Reader, s *State, req boundary.Request) []boundary.Request {
	switch r := req.(type) {
	case boundary.Transitioned:
		return s.transitioned(v, r)
	case boundary.Triggered:
		var raised []boundary.Request
		*s, raised = s.trigger(v, r)
		return raised
	case boundary.StructureRevised:
		s.structureRevised(v, r)
		return nil
	case boundary.DocumentStarted:
		*s = Open(v)
		return nil
	case boundary.Recognized:
		return s.recognize(v, r)
	case boundary.LinkDelayed:
		*s = s.schedule(v, r)
		return nil
	case boundary.LinkDelayElapsed:
		var raised []boundary.Request
		*s, raised = s.elapse(v)
		return raised
	case boundary.ActionInstructed:
		*s = s.instructed(v, r)
		return nil
	case boundary.CascadeEnded:
		*s = s.cascadeEnded(v, r)
		return nil
	case boundary.ActionDerived:
		*s = s.derived(v, r)
		return nil
	case boundary.ReadingLinkHeld:
		owner, link := readingLink(v, r.Link)
		if owner == nil || link == nil {
			return nil
		}
		s.placementHeld[refOf(owner, link)] = true
		return nil
	case boundary.ReadingLinkUnheld:
		owner, link := readingLink(v, r.Link)
		if owner == nil || link == nil {
			return nil
		}
		delete(s.placementHeld, refOf(owner, link))
		return nil
	}
	return nil
}

func (s *State) structureRevised(v Reader, r boundary.StructureRevised) {
	for _, l := range r.RemovedLinks {
		removed := refOf(l.Owner, l.Link)
		s.remove(removed)
		s.renumberAfter(removed)
	}
	for _, node := range r.RemovedNodes {
		node.Walk(func(n *document.Node) {
			for _, l := range n.Links {
				s.remove(refOf(n, l))
			}
			s.forgetContext(n.Path)
		})
	}
	if r.Rebound {
		s.index = index{}
		s.index.addTree(v.Addressing(), v.Root())
		return
	}
	for _, node := range r.AddedNodes {
		s.index.addTree(v.Addressing(), node)
	}
	for _, l := range r.AddedLinks {
		s.index.add(v.Addressing(), l.Link, l.Owner)
	}
}

// transitioned turns one transition into the Trigger its conditions read, and a start that also fires the stopping half.
func (s State) transitioned(v Reader, r boundary.Transitioned) []boundary.Request {
	if !v.Notified(r.Path, r.Event) {
		return nil
	}
	trigger := boundary.Trigger{
		Event: boundary.TriggerEvent{ComponentPath: r.Path, Anchor: r.Event.Anchor, EventType: r.Event.EventType, Transition: r.Transition},
		Key:   r.Event.Key, NamedKeyOnly: r.NamedKeyOnly,
	}
	raised := []boundary.Request{boundary.Triggered{Trigger: trigger}}
	if r.Transition == document.TransitionStarts && v.FiresThrough(r.Path, r.Event) {
		trigger.Event.Transition = document.TransitionStops
		raised = append(raised, boundary.Triggered{Trigger: trigger})
	}
	return raised
}

func (s State) trigger(v Reader, r boundary.Triggered) (State, []boundary.Request) {
	if r.Next == 0 {
		r.DropsBefore = s.drops
	}
	candidates := s.index[r.Trigger.Event]
	node := v.Node(r.Trigger.Event.ComponentPath)
	checked := 0
	for i := r.Next; i < len(candidates); i++ {
		checked++
		link, ok := resolve(v, candidates[i])
		if !ok || s.placementHeld[link.ref] || (node != nil && !inPerspective(v, link.Owner, node)) || s.suspended(link.Owner) || s.droppedSince(link.Owner, r.DropsBefore) {
			continue
		}
		if evaluate(link, r.Trigger, v, s.latches) {
			r.Next = i + 1
			raised := append([]boundary.Request{boundary.LinkWork{Checked: checked, Fired: 1}}, actionsOf(link)...)
			return s, append(raised, r)
		}
	}
	if checked == 0 {
		return s, nil
	}
	return s, []boundary.Request{boundary.LinkWork{Checked: checked}}
}

// recognize finds the targets before any fires, so a Link a Recognition starts does not become a target of the same one.
func (s State) recognize(v Reader, r boundary.Recognized) []boundary.Request {
	var raised []boundary.Request
	for _, event := range s.index.conditionEvents(r.EventType) {
		if v.PresentedAt(event.ComponentPath, event.Anchor) {
			raised = append(raised, boundary.Triggered{Trigger: boundary.Trigger{Event: event, Key: r.Key}})
		}
	}
	if raised == nil {
		return []boundary.Request{boundary.Diagnosed{Diagnostic: diagnostic.RecognitionUnaddressed.New(r.EventType+"["+r.Key+"]", "addressed to nothing presented")}}
	}
	return raised
}

// drop forgets what a Link is part-way through: its half-met conditions and its delays, held or not.
func (s *State) drop(link ref) {
	s.latches.reset(link)
	s.delays = s.delays.cancel(link)
	s.held.cancel(link)
}

func (s *State) remove(link ref) {
	s.drop(link)
	delete(s.placementHeld, link)
	for event, refs := range s.index {
		refs = slices.DeleteFunc(refs, func(r ref) bool { return r == link })
		if len(refs) == 0 {
			delete(s.index, event)
		} else {
			s.index[event] = refs
		}
	}
}

// readingLink finds a Link by its id, or by its place among a composition's Links when it is unnamed.
func readingLink(v Reader, r boundary.ReadingLink) (*document.Node, *document.Link) {
	ownerPath, id, index := r.OwnerPath, r.ID, r.Index
	owner := v.Node(ownerPath)
	if owner == nil && v.Root().Path == ownerPath {
		owner = v.Root()
	}
	if owner == nil {
		return nil, nil
	}
	for _, link := range owner.Links {
		if id != "" && link.ID == id {
			return owner, link
		}
	}
	if id == "" && index >= 0 && index < len(owner.Links) {
		return owner, owner.Links[index]
	}
	return nil, nil
}

func (s *State) renumberAfter(removed ref) {
	if removed.Unnamed == 0 {
		return
	}
	shift := func(r ref) ref {
		if r.Owner == removed.Owner && r.Unnamed > removed.Unnamed {
			r.Unnamed--
		}
		return r
	}
	for _, refs := range s.index {
		for i := range refs {
			refs[i] = shift(refs[i])
		}
	}
	moved := latches{}
	for k, set := range s.latches {
		if to := shift(k.link); to != k.link {
			delete(s.latches, k)
			moved[latchKey{link: to, group: k.group}] = set
		}
	}
	maps.Copy(s.latches, moved)
	for i := range s.delays {
		s.delays[i].action.Link = shift(s.delays[i].action.Link)
	}
	for _, taken := range s.held {
		for i := range taken {
			taken[i].action.Link = shift(taken[i].action.Link)
		}
	}
	placementHeld := make(map[ref]bool, len(s.placementHeld))
	for link, held := range s.placementHeld {
		placementHeld[shift(link)] = held
	}
	s.placementHeld = placementHeld
}

func resolve(v Reader, link ref) (preparedLink, bool) {
	owner := v.Node(link.Owner)
	if owner == nil && v.Root().Path == link.Owner {
		owner = v.Root()
	}
	if owner == nil {
		return preparedLink{}, false
	}
	for _, l := range owner.Links {
		if l.Connector != nil && refOf(owner, l) == link {
			return prepare(l, owner), true
		}
	}
	return preparedLink{}, false
}

// inPerspective keeps a Link from hearing a Switch member the Switch has not selected (A.3.10).
func inPerspective(v Reader, owner, node *document.Node) bool {
	for c := node; c != nil; c = c.Parent {
		if c.Parent != nil && c.Parent.Type == document.NodeSwitch && v.Member(c.Parent) != c {
			return false
		}
		if c == owner {
			return true
		}
	}
	return false
}

func (ix index) addTree(addressing document.Addressing, node *document.Node) {
	node.Walk(func(n *document.Node) {
		for _, l := range n.Links {
			ix.add(addressing, l, n)
		}
	})
}

func (ix index) add(addressing document.Addressing, link *document.Link, owner *document.Node) {
	if link.Connector == nil {
		return
	}
	pl := prepare(link, owner)
	for j := range link.Binds {
		et, tr, ok := conditionEventForRole(link.Connector, link.Binds[j].Role)
		if !ok {
			continue
		}
		for _, event := range pl.candidateEvents(j, addressing) {
			event.EventType, event.Transition = et, tr
			ix[event] = append(ix[event], pl.ref)
		}
	}
}

func (ix index) copy() index {
	c := make(index, len(ix))
	for event, refs := range ix {
		c[event] = slices.Clone(refs)
	}
	return c
}

func (ix index) conditionEvents(eventType string) []boundary.TriggerEvent {
	var events []boundary.TriggerEvent
	for event := range ix {
		if event.EventType == eventType {
			events = append(events, event)
		}
	}
	sort.Slice(events, func(i, j int) bool {
		a, b := events[i], events[j]
		if a.ComponentPath != b.ComponentPath {
			return a.ComponentPath < b.ComponentPath
		}
		if a.Anchor != b.Anchor {
			return a.Anchor < b.Anchor
		}
		return a.Transition < b.Transition
	})
	return events
}

func conditionEventForRole(connector *document.CausalConnector, role string) (eventType, transition string, ok bool) {
	if connector.SimpleCondition.Role == role {
		return document.ResolveConditionEvent(connector.SimpleCondition.EventType, connector.SimpleCondition.Transition, role)
	}
	return searchCompoundConditionForRole(&connector.CompoundCondition, role)
}

func searchCompoundConditionForRole(cond *document.CompoundCondition, role string) (string, string, bool) {
	for i := range cond.SimpleConditions {
		sc := &cond.SimpleConditions[i]
		if sc.Role == role {
			return document.ResolveConditionEvent(sc.EventType, sc.Transition, role)
		}
	}
	for i := range cond.CompoundConditions {
		if et, tr, ok := searchCompoundConditionForRole(&cond.CompoundConditions[i], role); ok {
			return et, tr, ok
		}
	}
	return "", "", false
}

func forEachComposite(node *document.Node, fn func(*document.Node)) {
	// Only a composite holds children, so filtering the pre-order walk visits every composite.
	node.Walk(func(n *document.Node) {
		if n.IsComposite() {
			fn(n)
		}
	})
}
