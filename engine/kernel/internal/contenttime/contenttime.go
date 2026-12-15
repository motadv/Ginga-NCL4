// Package contenttime is the Content time Kernel module: playheads, area edges, explicitDur and repetitions (A.3.6 pp.117–118, A.3.9, A.4.2).
package contenttime

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"time"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/view"
	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
)

// edge is a position on its instance's playhead where content time asks for a transition.
type edge struct {
	// at is -Inf for an edge the playhead is already past, due as soon as the playhead moves.
	at     float64
	event  document.EventKey
	action document.Action
	// floor is when the playhead last began moving with this edge on it; nothing on it is due before.
	floor     time.Time
	scheduled uint64
	seq       uint64
}

type member struct {
	instance string
	facts    facts
	edges    []edge
}

// State holds members by path and playheads by Presentation instance; a Reuse group's members share one.
type State struct {
	playheads     map[string]playhead
	members       map[string]member
	presentedMain map[string]document.Anchor
	pendingShown  map[string]float64
	repeats       map[slot]repetition
	heldRestarts  map[string][]string
	seq           uint64
}

func Open() State {
	return State{
		playheads:     map[string]playhead{},
		members:       map[string]member{},
		presentedMain: map[string]document.Anchor{},
		repeats:       map[slot]repetition{},
		heldRestarts:  map[string][]string{},
	}
}

// Copy shares no mutable value with s, as every change replaces a member's edges rather than writing into them.
func (s State) Copy() State {
	s.playheads, s.members, s.repeats = maps.Clone(s.playheads), maps.Clone(s.members), maps.Clone(s.repeats)
	s.presentedMain, s.pendingShown = maps.Clone(s.presentedMain), maps.Clone(s.pendingShown)
	held := make(map[string][]string, len(s.heldRestarts))
	for k, paths := range s.heldRestarts {
		held[k] = slices.Clone(paths)
	}
	s.heldRestarts = held
	return s
}

// Handle steps s in place, as the Kernel owns it for the call, and returns the requests it raises.
func Handle(v view.Presentation, s *State, req boundary.Request) []boundary.Request {
	now := v.Now()
	var raised []boundary.Request
	switch r := req.(type) {
	case boundary.StartShown:
		if s.pendingShown == nil {
			s.pendingShown = map[string]float64{}
		}
		s.pendingShown[r.Object] = r.Shown
	case boundary.InstanceStarted:
		f := readMemberFacts(v, r.Member)
		p := s.playheads[r.Instance]
		if r.Changed {
			authored := f.mainBegin() + p.offsetTimeWithin(f)
			p = p.start(now, authored)
			p.authored, p.offsetTime, p.lead = authored, 0, 0
			if shown, ok := s.pendingShown[r.Instance]; ok {
				delete(s.pendingShown, r.Instance)
				p.lead = shown - authored
			}
		}
		s.playheads[r.Instance] = p
		s.members[r.Member] = member{instance: r.Instance, facts: f}
		s.presentedMain[r.Member] = f.main
		// A start counts only the areas ending past its Main event's beginning-time (A.4.2.1 p.180).
		raised, _ = s.arm(v, r.Member, f.mainBegin())
	case boundary.InstancePaused:
		if r.Changed {
			s.playheads[r.Instance] = s.playheads[r.Instance].pause(now)
		}
	case boundary.InstanceResumed:
		if r.Changed {
			s.playheads[r.Instance] = s.playheads[r.Instance].resume(now)
		}
		s.renote(v, r.Member)
	case boundary.InstanceEnded:
		if r.Changed {
			p := s.playheads[r.Instance].pause(now)
			p.lead = 0
			s.playheads[r.Instance] = p
		}
		raised = s.end(r)
	case boundary.SeekContent:
		raised = s.seek(v, r)
	case boundary.PropertyChanged:
		raised = s.propertyChanged(v, r)
	case boundary.ShownHeld:
		if n := v.Node(r.Object); n != nil && n.Media != nil {
			p := s.playheads[r.Object]
			p.authored = p.classifying(now)
			s.playheads[r.Object] = p.pause(now)
		}
	case boundary.PlayheadReleased:
		release := r.Release
		if n := v.Node(release.Object); n != nil && n.Media != nil {
			p := s.playheads[release.Object].resume(now)
			if release.Shown != nil {
				p.lead = *release.Shown - p.at(now)
			}
			s.playheads[release.Object] = p
			raised = s.rearm(v, s.presentedMembers(v, release.Object), p.classifying(now), false)
			s.settle(release.Object, now)
		}
	case boundary.InstanceStartSettled:
		delete(s.pendingShown, r.Instance)
		s.settle(r.Instance, now)
	case boundary.MainEventChosen:
		p := s.playheads[r.Instance]
		p.offsetTime = 0
		s.playheads[r.Instance] = p
	case boundary.ContentElapsed:
		*s, raised = s.elapse()
		return raised
	case boundary.DocumentStarted:
		clear(s.presentedMain)
		clear(s.pendingShown)
		s.repeat(v, req)
	case boundary.StructureRevised:
		for _, node := range r.RemovedNodes {
			node.Walk(func(n *document.Node) { s.forgetNode(v, n) })
		}
	default:
		s.repeat(v, req)
	}
	return raised
}

func (s *State) forgetNode(v view.Presentation, n *document.Node) {
	delete(s.heldRestarts, n.Path)
	delete(s.presentedMain, n.Path)
	for at := range s.repeats {
		if at.path == n.Path {
			delete(s.repeats, at)
		}
	}
	delete(s.members, n.Path)
	if n.Group == nil {
		delete(s.playheads, n.Path)
		delete(s.pendingShown, n.Path)
		return
	}
	// A removed Referent voids every Referrer (ADR Void), so only a surviving Referent or fellow Referrer keeps the shared playhead.
	if n == n.Group.Referent || !groupSurvives(v, n.Group, n) {
		object := n.Group.Object().Path
		delete(s.playheads, object)
		delete(s.pendingShown, object)
	}
}

func groupSurvives(v view.Presentation, g *document.ReuseGroup, removed *document.Node) bool {
	for _, m := range g.Members {
		if m != removed && v.Node(m.Path) != nil {
			return true
		}
	}
	return false
}

// seek ignores a value outside the content, and a sleeping member's seek while another presents its instance moves nothing (A.4.2.11 pp.184–185).
func (s *State) seek(v view.Presentation, r boundary.SeekContent) []boundary.Request {
	to, ok := seekTarget(v, r.Member, r.Value)
	if !ok {
		return []boundary.Request{boundary.Diagnosed{Diagnostic: diagnostic.SeekIgnored.New(r.Member.Path+".currentTime", fmt.Sprintf("set to %q ignored: not a time this media can seek to", r.Value))}}
	}
	taken := boundary.ContentSeekTaken{Path: r.Member.Path, Offset: r.Sleeping && !r.InstancePresented && !r.Pending}
	if r.Sleeping && r.InstancePresented {
		return []boundary.Request{taken}
	}
	now := v.Now()
	p := s.playheads[r.Instance]
	from := p.classifying(now)
	p = p.seek(now, to)
	p.lead, p.authored = 0, to
	switch {
	case r.Pending:
		p.offsetTime = to - readFacts(v, r.Member).mainBegin()
	case r.Sleeping:
		p.offsetTime = to
	}
	s.playheads[r.Instance] = p
	var raised []boundary.Request
	if !r.Sleeping {
		raised = s.rearm(v, r.Members, from, r.Paused)
	}
	return append(raised, taken)
}

// seekTarget reads a real number of seconds within explicitDur; discrete media and compositions have no time to seek to.
func seekTarget(v view.Presentation, f boundary.ContentFacts, value string) (float64, bool) {
	n := v.Node(f.Path)
	if n == nil || n.Media == nil || n.Media.Discrete() {
		return 0, false
	}
	to, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsInf(to, 0) || !(to >= 0) {
		return 0, false
	}
	if end, bounded := readExplicitDur(f.ExplicitDur, f.Descriptor); bounded && to > end {
		return 0, false
	}
	return to, true
}

// offsetTimeWithin drops an Offset-time past the Main event's end, which would start nothing (A.4.2.11).
func (p playhead) offsetTimeWithin(f facts) float64 {
	if p.offsetTime >= f.mainEnd()-f.mainBegin() {
		return 0
	}
	return p.offsetTime
}

func (s *State) settle(instance string, now time.Time) {
	p := s.playheads[instance]
	if p.lead == 0 {
		return
	}
	p = p.seek(now, p.at(now)+p.lead)
	p.lead = 0
	s.playheads[instance] = p
}

// arm classifies the member's areas from the playhead and sets the edges ahead of it; an area passed that ends after countedAfter counts an occurrence silently (A.4.2.1, A.4.2.11).
func (s *State) arm(v view.Presentation, path string, countedAfter float64) (raised []boundary.Request, stopped []document.EventKey) {
	m := s.members[path]
	p := s.playheads[m.instance]
	now := v.Now()
	ph := p.classifying(now)
	scheduled := v.WorkScheduled()
	var edges []edge
	after := func(at float64, key document.EventKey, action document.Action) {
		if at <= ph {
			at = math.Inf(-1)
		}
		s.seq++
		edges = append(edges, edge{at: at, event: key, action: action, floor: now, scheduled: scheduled, seq: s.seq})
	}
	ask := func(key document.EventKey, action document.Action, mode boundary.ContentMode) {
		raised = append(raised, boundary.ContentTransition{Path: path, Event: key, Action: action, Mode: mode})
	}
	f := m.facts
	mainEnd := f.mainEnd()
	if f.bounded {
		after(f.explicitDur, lambdaEvent, document.Stop)
	}
	for _, a := range f.areas {
		if a.code {
			continue
		}
		key := anchorKey(a.anchor)
		isMain := a.anchor == f.main
		inside := a.begin <= ph && (!a.hasEnd || ph < a.end)
		leftBehind := !isMain && !inside && v.StateOfEvent(path, key) != document.StateSleeping
		if leftBehind {
			if f.closes(a, document.Stop, mainEnd) {
				ask(key, document.Stop, boundary.Classified)
				stopped = append(stopped, key)
			} else {
				ask(key, document.Stop, boundary.Swept)
			}
		}
		switch {
		case a.begin >= ph:
			after(a.begin, key, document.Start)
		case inside:
			ask(key, document.Start, boundary.Classified)
		case isMain:
			ask(key, document.Start, boundary.Classified)
			ask(key, document.Stop, boundary.Classified)
			after(ph, lambdaEvent, document.Stop)
		case !leftBehind && a.end > countedAfter:
			ask(key, document.Start, boundary.Classified)
			ask(key, document.Stop, boundary.Classified)
		}
		if a.hasEnd && a.end > ph {
			if isMain {
				after(a.end, lambdaEvent, document.Stop)
			} else {
				after(a.end, key, document.Stop)
			}
		}
	}
	m.edges = edges
	s.members[path] = m
	return raised, stopped
}

// rearm reports the stops a seek causes only once every member is classified, as they share one playhead.
func (s *State) rearm(v view.Presentation, members []string, countedAfter float64, paused bool) []boundary.Request {
	var raised, notified []boundary.Request
	for _, path := range members {
		classified, stopped := s.arm(v, path, countedAfter)
		raised = append(raised, classified...)
		if paused {
			for _, a := range s.members[path].facts.areas {
				raised = append(raised, boundary.ContentTransition{Path: path, Event: anchorKey(a.anchor), Action: document.Pause, Mode: boundary.Classified})
			}
		}
		for _, key := range stopped {
			notified = append(notified, boundary.ContentTransition{Path: path, Event: key, Action: document.Stop, Mode: boundary.Notified})
		}
	}
	return append(raised, notified...)
}

// renote gives the member's edges their place after what was scheduled while they were held.
func (s *State) renote(v view.Presentation, path string) {
	m, ok := s.members[path]
	if !ok {
		return
	}
	p := s.playheads[m.instance]
	edges := slices.Clone(m.edges)
	slices.SortStableFunc(edges, func(a, b edge) int { return p.due(a.at, a.floor).Compare(p.due(b.at, b.floor)) })
	for i := range edges {
		s.seq++
		edges[i].floor, edges[i].scheduled, edges[i].seq = v.Now(), v.WorkScheduled(), s.seq
	}
	m.edges = edges
	s.members[path] = m
}

func (s *State) propertyChanged(v view.Presentation, r boundary.PropertyChanged) []boundary.Request {
	if r.Property != explicitDurProperty {
		return nil
	}
	n := v.Node(r.Path)
	if n == nil || n.Media == nil || !v.InstancePresented(r.Path) {
		return nil
	}
	instance := instanceOf(n)
	paths := s.presentedMembers(v, instance)
	if len(paths) == 0 {
		return nil
	}
	for _, path := range paths {
		m := s.members[path]
		m.facts = readMemberFacts(v, path)
		s.members[path] = m
	}
	paused := v.StateOfEvent(paths[0], lambdaEvent) == document.StatePaused
	return s.rearm(v, paths, s.playheads[instance].classifying(v.Now()), paused)
}

func instanceOf(n *document.Node) string {
	if n.Group != nil {
		return n.Group.Object().Path
	}
	return n.Path
}

func (s *State) presentedMembers(v view.Presentation, instance string) []string {
	n := v.Node(instance)
	if n == nil || n.Media == nil {
		return nil
	}
	if n.Group == nil {
		if _, ok := s.members[n.Path]; ok {
			return []string{n.Path}
		}
		return nil
	}
	var members []string
	for _, m := range n.Group.Members {
		if _, ok := s.members[m.Path]; ok {
			members = append(members, m.Path)
		}
	}
	return members
}

func (s *State) end(r boundary.InstanceEnded) []boundary.Request {
	m, ok := s.members[r.Member]
	if !ok {
		return nil
	}
	delete(s.members, r.Member)
	f := m.facts
	mainEnd := f.mainEnd()
	var raised []boundary.Request
	for _, a := range f.areas {
		if a.anchor == f.main {
			continue
		}
		mode := boundary.Swept
		if f.closes(a, r.Action, mainEnd) {
			mode = boundary.Reached
		}
		raised = append(raised, boundary.ContentTransition{Path: r.Member, Event: anchorKey(a.anchor), Action: r.Action, Mode: mode})
	}
	if r.Action == document.Stop && f.lambdaEnd() > mainEnd {
		raised = append(raised, boundary.ContentOutlasted{Path: r.Member})
	}
	return raised
}

type due struct {
	at        time.Time
	scheduled uint64
	seq       uint64
	path      string
	edge      int
	restart   bool
	slot      slot
}

func (d due) before(o due) bool {
	if !d.at.Equal(o.at) {
		return d.at.Before(o.at)
	}
	if d.scheduled != o.scheduled {
		return d.scheduled < o.scheduled
	}
	return d.seq < o.seq
}

// first breaks a tie by when the work was scheduled, as the composer does (one-ordered-reaction).
func (s State) first() (due, bool) {
	var best due
	found := false
	consider := func(d due) {
		if !found || d.before(best) {
			best, found = d, true
		}
	}
	for path, m := range s.members {
		p := s.playheads[m.instance]
		if !p.running {
			continue
		}
		for i, e := range m.edges {
			consider(due{at: p.due(e.at, e.floor), scheduled: e.scheduled, seq: e.seq, path: path, edge: i})
		}
	}
	for at, rep := range s.repeats {
		if rep.pending && !rep.held {
			consider(due{at: rep.due, scheduled: rep.scheduled, seq: rep.seq, path: at.path, restart: true, slot: at})
		}
	}
	return best, found
}

// Next is the first work due, for the composer to order it against the other modules' work.
func (s State) Next() (boundary.ContentDue, bool) {
	d, ok := s.first()
	if !ok {
		return boundary.ContentDue{}, false
	}
	timer, owner := "content", d.path
	if d.restart {
		timer, owner = d.slot.timer()
	}
	return boundary.ContentDue{Due: d.at, Scheduled: d.scheduled, Timer: timer, Owner: owner}, true
}

func (s State) elapse() (State, []boundary.Request) {
	d, ok := s.first()
	if !ok {
		return s, nil
	}
	if d.restart {
		rep := s.repeats[d.slot]
		s.repeats[d.slot] = rep.dropped()
		return s, []boundary.Request{boundary.ContentRestart{Path: d.path, Restart: rep.restart}}
	}
	m := s.members[d.path]
	e := m.edges[d.edge]
	m.edges = slices.Delete(slices.Clone(m.edges), d.edge, d.edge+1)
	s.members[d.path] = m
	return s, []boundary.Request{boundary.ContentTransition{Path: d.path, Event: e.event, Action: e.action, Mode: boundary.Reached}}
}

func (s State) Playhead(instance string, now time.Time) boundary.ContentPlayhead {
	p := s.playheads[instance]
	return boundary.ContentPlayhead{Position: p.at(now), Lead: p.lead}
}

// StartFrom lets a Pending start tell the Player where to begin before the playhead starts (main-player-timing).
func (s State) StartFrom(v view.Presentation, instance string, f boundary.ContentFacts) float64 {
	facts := readFacts(v, f)
	return facts.mainBegin() + s.playheads[instance].offsetTimeWithin(facts)
}
