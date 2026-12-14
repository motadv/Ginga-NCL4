// Package preparation is the Preparation Kernel module: which anchor each media prepares or keeps prepared, and the buffer each Reuse group shares (A.4.2.10).
package preparation

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"time"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/view"
	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
)

type buffer int

const (
	empty buffer = iota
	loading
	loaded
)

// held is the one anchor a media prepares or keeps prepared, as a start on another invalidates it (A.4.2.10 p.184).
type held struct {
	anchor   document.Anchor
	prepared bool
	// changed says its last start or abort changed the buffer its object holds, so a pause or resume of it reaches the Player.
	changed bool
}

// completion is how a preparation under way completes: the Player's report or its backstop when the Player loads it, otherwise a follow-up of the Reaction that started or resumed it.
type completion struct {
	loads  bool
	paused bool
	// at and scheduled place its backstop among the other modules' work; seq places its follow-up among the others.
	at        time.Time
	scheduled uint64
	seq       uint64
}

func (c completion) timed() bool { return c.loads && !c.paused }

// followingUp says it waits for the Reaction to end, as no Player loads it.
func (c completion) followingUp() bool { return !c.loads && !c.paused }

func (c completion) before(o completion) bool {
	if !c.at.Equal(o.at) {
		return c.at.Before(o.at)
	}
	if c.scheduled != o.scheduled {
		return c.scheduled < o.scheduled
	}
	return c.seq < o.seq
}

// State holds each media's preparation and how one under way completes, each Reuse object's shared buffer, and the media whose preparation lasts until the body ends.
type State struct {
	held          map[string]held
	completions   map[string]completion
	buffers       map[string]buffer
	untilBodyEnds map[string]bool
	seq           uint64
}

func Open() State {
	return State{held: map[string]held{}, completions: map[string]completion{}, buffers: map[string]buffer{}, untilBodyEnds: map[string]bool{}}
}

// Copy shares no mutable value with s, as every change replaces a value rather than writing into it.
func (s State) Copy() State {
	s.held, s.completions = maps.Clone(s.held), maps.Clone(s.completions)
	s.buffers, s.untilBodyEnds = maps.Clone(s.buffers), maps.Clone(s.untilBodyEnds)
	return s
}

// Next is the backstop due first, which the composer places among the other modules' work.
func (s State) Next() (boundary.PreparationDue, bool) {
	path, ok := s.firstBackstop()
	if !ok {
		return boundary.PreparationDue{}, false
	}
	c := s.completions[path]
	return boundary.PreparationDue{Due: c.at, Scheduled: c.scheduled, Owner: path}, true
}

func (s State) firstBackstop() (string, bool) {
	first, found := "", false
	for path, c := range s.completions {
		if c.timed() && (!found || c.before(s.completions[first])) {
			first, found = path, true
		}
	}
	return first, found
}

// PreparedAnchor is the anchor path's own preparation completed for, which its prepared attribute says.
func (s State) PreparedAnchor(path string) (string, bool) {
	h, ok := s.held[path]
	return string(h.anchor), ok && h.prepared
}

// Prepared says a start of path's anchor needs no preparation: a Reuse member's object holds its loaded buffer, or path prepared anchor itself.
func (s State) Prepared(v view.Presentation, path, anchor string) bool {
	if object, grouped := objectOf(v, path); grouped {
		return s.buffers[object] == loaded
	}
	h, ok := s.held[path]
	return ok && h.anchor == Anchor(v.Node(path), document.Anchor(anchor)) && h.prepared
}

// Anchor is the anchor a preparation of anchor loads: a temporal area itself, otherwise the whole object (A.4.2.10 p.183).
func Anchor(n *document.Node, anchor document.Anchor) document.Anchor {
	if area := n.AreaAt(anchor); area != nil && area.Temporal() {
		return anchor
	}
	return document.LambdaAnchor
}

// anchorBegin is where a preparation of anchor starts loading.
func anchorBegin(n *document.Node, anchor document.Anchor) float64 {
	if area := n.AreaAt(anchor); area != nil {
		begin, _ := document.ParseTime(area.Begin)
		return begin
	}
	return 0
}

func key(anchor document.Anchor) document.EventKey {
	return document.EventKey{Anchor: anchor, EventType: document.EventTypePreparation}
}

var presentation = document.EventKey{EventType: document.EventTypePresentation}

func objectOf(v view.Presentation, path string) (string, bool) {
	if n := v.Node(path); n != nil && n.PresentsContent() && n.Group != nil {
		return n.Group.Object().Path, true
	}
	return path, false
}

// reader is what Preparation reads: Presentation control's view and Display hold's waits.
type reader struct {
	view.Presentation
	DisplayReader
}

// DisplayReader answers what Preparation reads of Display hold.
type DisplayReader interface {
	StartWaits(object string) bool
	PlayerLoads(path string) bool
}

// Handle decides each preparation action and asks the transition owner for the transitions it makes.
func Handle(v view.Presentation, display DisplayReader, s *State, req boundary.Request) []boundary.Request {
	read := reader{v, display}
	var raised []boundary.Request
	switch r := req.(type) {
	case boundary.InputArrived:
		if k, ok := r.Body.(boundary.PlayerReport); ok {
			return Handle(v, display, s, boundary.PreparationReported{Event: k.Event, Report: k.Report})
		}
	case boundary.ActOnPreparation:
		*s, raised = s.act(read, r)
	case boundary.PreparationReleaseAsked:
		*s, raised = s.release(read, r.Path, r.Anchor, false)
	case boundary.ReleasePreparations:
		*s, raised = s.drop(read, r.Path)
	case boundary.StructureRevised:
		for _, node := range r.RemovedNodes {
			node.Walk(func(n *document.Node) {
				delete(s.held, n.Path)
				delete(s.completions, n.Path)
				delete(s.buffers, n.Path)
				delete(s.untilBodyEnds, n.Path)
			})
		}
	case boundary.DocumentStarted:
		*s, raised = Open(), nil
	case boundary.PendingStartDropped:
		if r.Cascade {
			return Handle(v, display, s, boundary.ReleasePreparations{Path: r.Path})
		}
	case boundary.Transitioned:
		*s, raised = s.transition(read, r)
	case boundary.PreparationReported:
		*s, raised = s.report(read, r)
	case boundary.CompletePreparation:
		*s, raised = s.complete(func(path string, _ completion) bool { return path == r.Path }, boundary.PreparationCompleted{Reported: r.Reported})
	case boundary.PlayerLeft:
		*s, raised = s.complete(func(_ string, c completion) bool { return c.timed() }, boundary.PreparationCompleted{})
	case boundary.PreparationElapsed:
		path, ok := s.firstBackstop()
		if !ok {
			return nil
		}
		*s, raised = s.complete(func(p string, _ completion) bool { return p == path }, boundary.PreparationCompleted{Backstop: true})
	case boundary.PreparationFollowUp:
		*s, raised = s.followUp(read)
	}
	return raised
}

func objectPath(v reader, path string) string {
	o, _ := objectOf(v, path)
	return o
}

// transition follows a preparation's own transition into its buffer, and a composition's end into the preparations it held.
func (s State) transition(v reader, r boundary.Transitioned) (State, []boundary.Request) {
	if r.Event.EventType == document.EventTypePreparation {
		return s.record(v, r)
	}
	n := v.Node(r.Path)
	if r.Event != presentation || n == nil || !n.IsComposite() || (r.Action != document.Stop && r.Action != document.Abort) {
		return s, nil
	}
	return s.end(v, n)
}

// report decides what the Player's report on a preparation event completes (A.4.2.10 p.184).
func (s State) report(v reader, r boundary.PreparationReported) (State, []boundary.Request) {
	if r.Event.InterfaceID != "" || r.Report.State != boundary.StateSleeping {
		return s, nil
	}
	if r.Report.Transition == boundary.TransitionAborts {
		return s.failLoad(v, r.Event.ComponentPath)
	}
	return s.complete(func(path string, c completion) bool { return c.timed() && objectPath(v, path) == r.Event.ComponentPath }, boundary.PreparationCompleted{Reported: true})
}

// complete raises in path order, so a report or departure completing several preparations completes them the same way each run.
func (s State) complete(which func(string, completion) bool, as boundary.PreparationCompleted) (State, []boundary.Request) {
	var raised []boundary.Request
	for _, path := range slices.Sorted(maps.Keys(s.completions)) {
		if !which(path, s.completions[path]) {
			continue
		}
		delete(s.completions, path)
		as.Path, as.Anchor = path, s.held[path].anchor
		if as.Backstop {
			raised = append(raised, boundary.Diagnosed{Diagnostic: diagnostic.PreparationBackstop.New(path, fmt.Sprintf("no preparation stops in %v; completing it on its own clock", boundary.PreparationBackstop))})
		}
		raised = append(raised, as)
	}
	return s, raised
}

// followUp completes the preparations waiting for the Reaction to end, in the order they started or resumed.
func (s State) followUp(v reader) (State, []boundary.Request) {
	var waiting []string
	for path, c := range s.completions {
		if c.followingUp() {
			waiting = append(waiting, path)
		}
	}
	if len(waiting) == 0 {
		return s, nil
	}
	slices.SortFunc(waiting, func(a, b string) int { return cmp.Compare(s.completions[a].seq, s.completions[b].seq) })
	var raised []boundary.Request
	for _, path := range waiting {
		delete(s.completions, path)
		if anchor := s.held[path].anchor; v.StateOfEvent(path, key(anchor)) == document.StateOccurring {
			raised = append(raised, boundary.PreparationCompleted{Path: path, Anchor: anchor})
		}
	}
	return s, raised
}

// failLoad drops the waiting start first, so no presentation starts from the buffer the releases after it empty.
func (s State) failLoad(v reader, object string) (State, []boundary.Request) {
	raised := []boundary.Request{boundary.PreparationLoadFailed{Object: object}}
	for _, path := range slices.Sorted(maps.Keys(s.completions)) {
		if objectPath(v, path) != object {
			continue
		}
		delete(s.completions, path)
		if h, ok := s.held[path]; ok {
			raised = append(raised, boundary.PreparationReleaseAsked{Path: path, Anchor: h.anchor})
		}
	}
	for _, path := range membersOf(v, object) {
		raised = append(raised, boundary.ReleasePreparations{Path: path})
	}
	return s, raised
}

func membersOf(v reader, object string) []string {
	n := v.Node(object)
	if n == nil || n.Group == nil {
		return []string{object}
	}
	paths := make([]string, len(n.Group.Members))
	for i, m := range n.Group.Members {
		paths[i] = m.Path
	}
	return paths
}

// await times the completion of a preparation that starts or resumes: a backstop on the Player's report, or a follow-up with no Player to load it.
func (s *State) await(v reader, path string) bool {
	s.seq++
	c := completion{loads: v.PlayerLoads(path), seq: s.seq}
	if c.loads {
		c.at, c.scheduled = v.Now().Add(boundary.PreparationBackstop), v.WorkScheduled()
	}
	s.completions[path] = c
	return c.followingUp()
}

func (s State) act(v reader, r boundary.ActOnPreparation) (State, []boundary.Request) {
	n := v.Node(r.Path)
	if n == nil {
		return s, nil
	}
	if !n.PresentsContent() {
		return s, []boundary.Request{boundary.Diagnosed{Diagnostic: diagnostic.PreparationNotMedia.New(r.Path, fmt.Sprintf("%sPreparation ignored: only a media loads content", actionName(r.Action)))}}
	}
	r.Anchor = Anchor(n, r.Anchor)
	switch r.Action {
	case document.Start:
		return s.start(v, n, r)
	case document.Abort:
		if v.StateOfEvent(r.Path, key(r.Anchor)) == document.StateSleeping && v.PresentationActive(r.Path) {
			return s, []boundary.Request{boundary.Diagnosed{Diagnostic: diagnostic.TransitionIgnored.New(r.Path, "abortPreparation ignored: a presentation event of it is occurring or paused")}}
		}
		return s.release(v, r.Path, r.Anchor, true)
	}
	return s, []boundary.Request{boundary.PreparationTransition{Path: r.Path, Anchor: r.Anchor, Action: r.Action, Commanded: true}}
}

// start ignores a start of a preparation under way (A.4.2.10 p.184); a startPreparation while the parent sleeps holds the buffer until the body ends.
func (s State) start(v reader, n *document.Node, r boundary.ActOnPreparation) (State, []boundary.Request) {
	if v.StateOfEvent(r.Path, key(r.Anchor)) != document.StateSleeping {
		return s, nil
	}
	var raised []boundary.Request
	if h, ok := s.held[r.Path]; ok && h.anchor != r.Anchor {
		s, raised = s.release(v, r.Path, h.anchor, false)
	}
	delete(s.untilBodyEnds, r.Path)
	raised = append(raised, boundary.PreparationTransition{Path: r.Path, Anchor: r.Anchor, Action: document.Start, Commanded: true})
	if parent := n.Parent; r.ByRole && parent != nil && parent.Parent != nil && v.StateOfEvent(parent.Path, presentation) == document.StateSleeping {
		s.untilBodyEnds[r.Path] = true
	}
	return s, raised
}

// release aborts a preparation under way, or discards a sleeping one's buffer; commanded has the Player hear of either.
func (s State) release(v reader, path string, anchor document.Anchor, commanded bool) (State, []boundary.Request) {
	if v.StateOfEvent(path, key(anchor)) != document.StateSleeping {
		return s, []boundary.Request{boundary.PreparationTransition{Path: path, Anchor: anchor, Action: document.Abort, Commanded: commanded}}
	}
	h, ok := s.held[path]
	wasHeld := ok && h.anchor == anchor && h.prepared
	if wasHeld {
		delete(s.held, path)
	}
	emptied := wasHeld
	if object, grouped := objectOf(v, path); grouped {
		emptied = s.discard(v, object)
	}
	raised := []boundary.Request{boundary.PreparationChoiceReleased{Path: path, Held: wasHeld, Emptied: emptied}}
	if emptied && commanded {
		raised = append(raised, boundary.PreparationDiscarded{Path: path})
	}
	return s, raised
}

// drop leaves a buffer a waiting start will present from (main-player-timing).
func (s State) drop(v reader, path string) (State, []boundary.Request) {
	object, _ := objectOf(v, path)
	if v.Node(path) == nil || v.StartWaits(object) {
		return s, nil
	}
	delete(s.untilBodyEnds, path)
	if h, ok := s.held[path]; ok {
		return s.release(v, path, h.anchor, true)
	}
	return s, nil
}

// end drops each media child one by one, so each release sees the transitions the one before it made.
func (s State) end(v reader, n *document.Node) (State, []boundary.Request) {
	var raised []boundary.Request
	for _, c := range n.Children {
		if c.PresentsContent() && !s.untilBodyEnds[c.Path] {
			raised = append(raised, boundary.ReleasePreparations{Path: c.Path})
		}
	}
	if n.Type == document.NodeBody {
		for _, path := range slices.Sorted(maps.Keys(s.untilBodyEnds)) {
			raised = append(raised, boundary.ReleasePreparations{Path: path})
		}
	}
	return s, raised
}

// record follows the transition into the media's preparation and its object's buffer; a Reuse member changes the buffer only when it loads or empties it.
func (s State) record(v reader, r boundary.Transitioned) (State, []boundary.Request) {
	h := s.held[r.Path]
	if h.anchor != r.Event.Anchor {
		h = held{anchor: r.Event.Anchor}
	}
	switch r.Transition {
	case document.TransitionStops:
		h.prepared = true
	case document.TransitionAborts:
		h.prepared = false
	}
	object, grouped := objectOf(v, r.Path)
	if v.StateOfEvent(r.Path, key(r.Event.Anchor)) == document.StateSleeping && !h.prepared {
		delete(s.held, r.Path)
	} else {
		s.held[r.Path] = h
	}
	changed := true
	if grouped {
		changed = h.changed
		switch r.Transition {
		case document.TransitionStarts:
			changed = s.buffers[object] == empty
			if changed {
				s.buffers[object] = loading
			}
		case document.TransitionStops:
			if s.buffers[object] == loading {
				s.buffers[object] = loaded
			}
		case document.TransitionAborts:
			changed = s.discard(v, object)
		}
	}
	if h, ok := s.held[r.Path]; ok {
		h.changed = changed
		s.held[r.Path] = h
	}
	raised := []boundary.Request{boundary.PreparationBuffer{Path: r.Path, Changed: changed}}
	if changed && r.Origin == boundary.TransitionCommanded {
		if action, ok := preparationCommand(r.Transition); ok {
			command := boundary.PreparationCommand{Path: r.Path, Action: action}
			if action == boundary.ActionPrepare {
				command.Anchor, command.From = r.Event.Anchor, anchorBegin(v.Node(r.Path), r.Event.Anchor)
			}
			raised = append(raised, command)
		}
	}
	switch r.Transition {
	case document.TransitionStarts, document.TransitionResumes:
		if s.await(v, r.Path) {
			raised = append(raised, boundary.FollowUp{})
		}
	case document.TransitionPauses:
		if c, ok := s.completions[r.Path]; ok {
			c.paused = true
			s.completions[r.Path] = c
		}
	case document.TransitionStops, document.TransitionAborts:
		delete(s.completions, r.Path)
	}
	return s, raised
}

// preparationCommand names the Player command a transition makes, once it changed the buffer.
func preparationCommand(transition string) (string, bool) {
	switch transition {
	case document.TransitionStarts:
		return boundary.ActionPrepare, true
	case document.TransitionAborts:
		return boundary.ActionDiscardPreparation, true
	case document.TransitionPauses:
		return boundary.ActionPausePreparation, true
	case document.TransitionResumes:
		return boundary.ActionResumePreparation, true
	}
	return "", false
}

// discard empties a Reuse object's buffer once no member presents, prepares or keeps it prepared (A.3.12 p.139).
func (s State) discard(v reader, object string) bool {
	if s.buffers[object] == empty || v.InstancePresented(object) {
		return false
	}
	if n := v.Node(object); n != nil && n.Group != nil {
		for _, m := range n.Group.Members {
			if _, ok := s.held[m.Path]; ok {
				return false
			}
		}
	}
	delete(s.buffers, object)
	return true
}

func actionName(a document.Action) string {
	return map[document.Action]string{document.Start: "start", document.Stop: "stop", document.Pause: "pause", document.Resume: "resume", document.Abort: "abort"}[a]
}
