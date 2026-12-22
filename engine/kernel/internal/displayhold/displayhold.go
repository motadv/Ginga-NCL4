// Package displayhold is the Display hold Kernel module: every wait on the Player's display and its backstop (A.3.9 p.127, main-player-timing).
package displayhold

import (
	"fmt"
	"maps"
	"slices"
	"time"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/view"
	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
)

// backstop is when a wait runs on the Engine's clock; scheduled and seq order it among work due with it.
type backstop struct {
	at        time.Time
	scheduled uint64
	seq       uint64
}

func (b backstop) before(o backstop) bool {
	if !b.at.Equal(o.at) {
		return b.at.Before(o.at)
	}
	if b.scheduled != o.scheduled {
		return b.scheduled < o.scheduled
	}
	return b.seq < o.seq
}

// shownWait holds a playhead until the Player reports report; a stall's wait, for playing, has no backstop.
type shownWait struct {
	report   string
	backstop backstop
}

func (w shownWait) timed() bool { return w.report != boundary.Playing }

// State keeps every wait on the Player's display and the Display records those waits read.
type State struct {
	displays     map[string]boundary.Screen
	player       string
	expectPlayer bool
	bodyHeld     bool
	body         boundary.HoldBodyStart
	// catchingUp says a document runs through its past, whose starts no display holds.
	catchingUp bool
	starts     map[string]boundary.PendingStart
	backstops  map[string]backstop
	held       map[string]shownWait
	seq        uint64
}

func Open(expectPlayer bool) State {
	return State{
		displays: map[string]boundary.Screen{}, expectPlayer: expectPlayer,
		starts: map[string]boundary.PendingStart{}, backstops: map[string]backstop{}, held: map[string]shownWait{},
	}
}

// Fresh opens a document that starts on the displays s knows.
func (s State) Fresh() State {
	fresh := Open(s.expectPlayer)
	fresh.displays, fresh.player = maps.Clone(s.displays), s.player
	return fresh
}

// Copy shares no mutable value with s, as every change replaces a value rather than writing into it.
func (s State) Copy() State {
	s.displays = maps.Clone(s.displays)
	s.starts, s.backstops, s.held = maps.Clone(s.starts), maps.Clone(s.backstops), maps.Clone(s.held)
	return s
}

// Pending is the start that waits for object's display, if one does.
func (s State) Pending(object string) (boundary.PendingStart, bool) {
	p, ok := s.starts[object]
	return p, ok
}

// Awaited is the report object's held playhead waits for, if it is held.
func (s State) Awaited(object string) (string, bool) {
	w, ok := s.held[object]
	return w.report, ok
}

// Player is the Display record the Engine renders through, or empty while none exists.
func (s State) Player() string { return s.player }

// Screen is the Player's screen, if a Display record exists.
func (s State) Screen() (boundary.Screen, bool) {
	if s.player == "" {
		return boundary.Screen{}, false
	}
	screen, ok := s.displays[s.player]
	return screen, ok
}

// BodyHeld says the body's start waits for an expected Player.
func (s State) BodyHeld() bool { return s.bodyHeld }

// Handle passes a wait on at once while no Display record exists, and otherwise holds it until the Player shows the content or its backstop runs out.
func Handle(v view.Presentation, kernel view.Kernel, s *State, req boundary.Request) []boundary.Request {
	switch r := req.(type) {
	case boundary.InputArrived:
		switch body := r.Body.(type) {
		case boundary.DisplayPresent:
			return Handle(v, kernel, s, boundary.DisplayRecorded{ID: body.ID, Screen: body.Screen})
		case boundary.DisplayLeft:
			return Handle(v, kernel, s, boundary.DisplayRemoved{ID: body.ID})
		case boundary.DisplayTiming:
			return s.timing(v, kernel, body)
		}
	case boundary.PendingStartHeld:
		return []boundary.Request{boundary.InitialFocusAwaited{Path: r.Start.Path}}
	case boundary.PendingStartReleased:
		if r.Held {
			p, ok := s.starts[r.Object]
			if !ok || p.Seq != r.Start.Seq {
				return nil
			}
			r.Start = p
		}
		raised := []boundary.Request{}
		if r.Backstop {
			raised = append(raised, boundary.Diagnosed{Diagnostic: diagnostic.DisplayBackstop.New(r.Object, fmt.Sprintf("no displayBegan for occurrence %d in %gs; starting on its own clock", r.Start.Occurrence, boundary.DisplayBackstop.Seconds()))})
		}
		if r.Report != nil {
			r.Shown, raised = s.position(v, kernel, r.Object, *r.Report, true, raised)
		}
		if r.Held {
			raised = append(raised, boundary.CompletePreparation{Path: r.Start.Path, Reported: r.Report != nil})
		}
		return append(raised, boundary.StartReleased{Release: r})
	case boundary.StartReleased:
		release := r.Release
		if release.Held {
			p, ok := s.starts[release.Object]
			if !ok || p.Seq != release.Start.Seq {
				return nil
			}
			release.Start = p
			delete(s.starts, release.Object)
			delete(s.backstops, release.Object)
		}
		var raised []boundary.Request
		if release.Shown != nil {
			raised = append(raised, boundary.StartShown{Object: release.Object, Shown: *release.Shown})
		}
		return append(raised, boundary.TakeStart{Object: release.Object, Start: release.Start, Held: release.Held}, boundary.InitialFocusSettled{Path: release.Start.Path})
	case boundary.ShownReleased:
		raised := []boundary.Request{}
		if r.Backstop {
			raised = append(raised, boundary.Diagnosed{Diagnostic: diagnostic.DisplayBackstop.New(r.Object, fmt.Sprintf("no %s in %gs; running on its own clock", r.Awaited, boundary.DisplayBackstop.Seconds()))})
		}
		if r.Report != nil {
			r.Shown, raised = s.position(v, kernel, r.Object, *r.Report, false, raised)
		}
		// Reserve a clock token before releasing the playhead so re-armed content edges keep their scheduled order.
		return append(raised, boundary.ReserveWork{}, boundary.PlayheadReleased{Release: r})
	case boundary.Transitioned:
		return s.transitioned(v, r)
	case boundary.DisplayRecorded:
		return s.recordDisplay(r)
	case boundary.DisplayRemoved:
		return s.removeDisplay(r)
	case boundary.ApplicationFinished:
		clear(s.displays)
		s.player, s.bodyHeld, s.body = "", false, boundary.HoldBodyStart{}
		return []boundary.Request{boundary.RendererChanged{ID: ""}}
	case boundary.HoldBodyStart:
		return s.holdBodyStart(r)
	case boundary.DocumentStopping:
		s.bodyHeld, s.body = false, boundary.HoldBodyStart{}
	case boundary.CatchUpBegan:
		s.catchingUp = true
	case boundary.CatchUpEnded:
		return s.endCatchUp(v)
	case boundary.DecidePendingStart:
		p := boundary.PendingStart{Path: r.Path, Prepared: kernel.Prepared(r.Path, string(v.MainEvent(r.Path))), ByArea: r.Woken, ActionContext: boundary.ActionContext{Origin: r.Origin, Mirrored: r.Mirrored}}
		if r.Wake != document.LambdaAnchor {
			p.ByArea = true
			p.Areas = []document.Anchor{r.Wake}
		}
		if !s.PlayerLoads(v, r.Path) {
			return []boundary.Request{boundary.PendingStartReleased{Object: r.Object, Start: p}}
		}
		if _, waiting := s.starts[r.Object]; waiting {
			return nil
		}
		s.seq++
		p.Seq = s.seq
		s.starts[r.Object] = p
		return []boundary.Request{boundary.PendingStartHeld{Object: r.Object, Start: p}}
	case boundary.NotePendingStartOccurrence:
		if p, ok := s.starts[r.Object]; ok && p.Seq == r.Seq {
			p.Occurrence, p.Commanded = r.Occurrence, true
			s.starts[r.Object] = p
			s.backstops[r.Object] = s.arm(v)
			return []boundary.Request{boundary.PendingStartInstructed(r)}
		}
	case boundary.JoinPendingStartArea:
		if p, ok := s.starts[r.Object]; ok && p.Path == r.Path {
			p.ByArea = p.ByArea || r.Woke
			if !slices.Contains(p.Areas, r.Anchor) {
				p.Areas = append(slices.Clip(p.Areas), r.Anchor)
			}
			s.starts[r.Object] = p
		}
	case boundary.PendingStartReported:
		if w, waiting := s.held[r.Object]; waiting && w.report == boundary.DisplayBegan {
			return Handle(v, kernel, s, boundary.ShownReported(r))
		}
		p, ok := s.starts[r.Object]
		if !ok || !p.Commanded || p.Occurrence != r.Report.Occurrence {
			return []boundary.Request{boundary.Diagnosed{Diagnostic: diagnostic.DisplayReportIgnored.New(r.Object, fmt.Sprintf("displayBegan of occurrence %d ignored: no start waits at that occurrence", r.Report.Occurrence))}}
		}
		report := r.Report
		return []boundary.Request{boundary.PendingStartReleased{Object: r.Object, Start: p, Held: true, Report: &report}}
	case boundary.PendingStartDropped:
		delete(s.starts, r.Object)
		delete(s.backstops, r.Object)
	case boundary.DocumentStarted:
		clear(s.starts)
		clear(s.backstops)
		clear(s.held)
	case boundary.ShownAwaited:
		var raised []boundary.Request
		*s, raised = s.await(v, r)
		return raised
	case boundary.ShownReported:
		w, ok := s.held[r.Object]
		if !ok || w.report != r.Report.Report {
			return []boundary.Request{boundary.Diagnosed{Diagnostic: diagnostic.DisplayReportIgnored.New(r.Object, fmt.Sprintf("%s ignored: its playhead does not wait for it", r.Report.Report))}}
		}
		delete(s.held, r.Object)
		report := r.Report
		return []boundary.Request{boundary.ShownReleased{Object: r.Object, Awaited: w.report, Report: &report}}
	case boundary.DisplayElapsed:
		var raised []boundary.Request
		*s, raised = s.elapse()
		return raised
	}
	return nil
}

// await keeps a seek's or resume's wait over a stall's, and a stall leaves any wait as it is.
// transitioned drops a held playhead on a stop, pause or abort, and holds a resumed or sought one.
func (s *State) transitioned(v view.Presentation, r boundary.Transitioned) []boundary.Request {
	switch {
	case r.Event == (document.EventKey{EventType: document.EventTypePresentation}):
		if r.Action != document.Start && r.Action != document.Resume {
			delete(s.held, r.Object)
		}
		if r.Action != document.Resume || !s.PlayerLoads(v, r.Path) || !s.holdable(v, r.Object) {
			return nil
		}
		_, raised := s.await(v, boundary.ShownAwaited{Object: r.Object, Report: boundary.Resumed})
		return raised
	case r.Event.EventType == document.EventTypeAttribution && r.Event.Anchor == document.CurrentTimeAnchor &&
		r.Action == document.Start && r.Origin == boundary.TransitionCommanded:
		if !s.PlayerLoads(v, r.Path) || !s.holdable(v, r.Object) {
			return nil
		}
		_, raised := s.await(v, boundary.ShownAwaited{Object: r.Object, Report: boundary.Seeked})
		return raised
	}
	return nil
}

func (s State) await(v view.Presentation, r boundary.ShownAwaited) (State, []boundary.Request) {
	if s.player == "" || s.catchingUp {
		return s, nil
	}
	if _, waiting := s.held[r.Object]; waiting && r.Report == boundary.Playing {
		return s, nil
	}
	w := shownWait{report: r.Report}
	if r.Report != boundary.Playing {
		w.backstop = s.arm(v)
	}
	s.held[r.Object] = w
	return s, []boundary.Request{boundary.ShownHeld{Object: r.Object}}
}

func (s *State) arm(v view.Presentation) backstop {
	s.seq++
	return backstop{at: v.Now().Add(boundary.DisplayBackstop), scheduled: v.WorkScheduled(), seq: s.seq}
}

type due struct {
	backstop
	object string
	held   bool
}

func (s State) first() (due, bool) {
	var d due
	found := false
	consider := func(c due) {
		if !found || c.before(d.backstop) {
			d, found = c, true
		}
	}
	for object, b := range s.backstops {
		consider(due{backstop: b, object: object})
	}
	for object, w := range s.held {
		if w.timed() {
			consider(due{backstop: w.backstop, object: object, held: true})
		}
	}
	return d, found
}

// Next is the backstop due first, named for its Reaction's Cause by whether a playhead or a start waits.
func (s State) Next() (boundary.DisplayDue, bool) {
	d, ok := s.first()
	if !ok {
		return boundary.DisplayDue{}, false
	}
	timer := "display"
	if d.held {
		timer = "shown"
	}
	return boundary.DisplayDue{Due: d.at, Scheduled: d.scheduled, Timer: timer, Owner: d.object}, true
}

func (s State) elapse() (State, []boundary.Request) {
	d, ok := s.first()
	if !ok {
		return s, nil
	}
	if d.held {
		w := s.held[d.object]
		delete(s.held, d.object)
		return s, []boundary.Request{boundary.ShownReleased{Object: d.object, Awaited: w.report, Backstop: true}}
	}
	delete(s.backstops, d.object)
	return s, []boundary.Request{boundary.PendingStartReleased{Object: d.object, Start: s.starts[d.object], Held: true, Backstop: true}}
}

// PlayerLoads says the Player loads path's content, as only its own display can hold it.
func (s State) PlayerLoads(v view.Presentation, path string) bool {
	return s.player != "" && !s.catchingUp && playerRenders(v, path)
}

// holdable says object's playhead moves, as only a moving playhead can be held.
func (s State) holdable(v view.Presentation, object string) bool {
	n := v.Node(object)
	return s.player != "" && n != nil && n.Media != nil && !n.Media.Discrete() && v.InstancePresented(object) && v.StateOfEvent(object, document.EventKey{EventType: document.EventTypePresentation}) != document.StatePaused
}

func playerRenders(v view.Presentation, path string) bool {
	n := v.Node(path)
	if n != nil && n.Group != nil {
		n = n.Group.Object()
	}
	return n != nil && n.Media != nil && n.Drawn() && !document.IsNCLMediaType(n.Media.MIME())
}
