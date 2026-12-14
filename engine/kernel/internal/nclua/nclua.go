// Package nclua owns the NCLua bridge's instances, instructions and synchronous assessment port (A.4.5).
package nclua

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/view"
	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
)

type State struct {
	scripts   map[string][]byte
	launches  map[string]boundary.ScriptLaunch
	monitored map[string][]boundary.MonitoredEvent
	seq       uint64
}

func Open(scripts map[string][]byte) State {
	return State{scripts: maps.Clone(scripts), launches: map[string]boundary.ScriptLaunch{}, monitored: map[string][]boundary.MonitoredEvent{}}
}
func (s State) Copy() State {
	s.scripts = maps.Clone(s.scripts)
	s.launches = maps.Clone(s.launches)
	for p, l := range s.launches {
		l.Code = slices.Clone(l.Code)
		if l.Canvas != nil {
			c := *l.Canvas
			l.Canvas = &c
		}
		s.launches[p] = l
	}
	s.monitored = maps.Clone(s.monitored)
	for p, m := range s.monitored {
		s.monitored[p] = slices.Clone(m)
	}
	return s
}
func (s State) Launch(object string) *boundary.ScriptLaunch {
	l, ok := s.launches[object]
	if !ok {
		return nil
	}
	l.Code = slices.Clone(l.Code)
	if l.Canvas != nil {
		c := *l.Canvas
		l.Canvas = &c
	}
	return &l
}
func (s State) Assess(object, property, renderer string, query boundary.Assessment) (string, bool) {
	l := s.Launch(object)
	if l == nil || query == nil {
		return "", false
	}
	return query(boundary.ScriptAssessment{Launch: *l, Renderer: renderer, Property: property})
}

// RenderingReader keeps canvas dimensions consistent with the scene the Player receives.
type RenderingReader interface {
	Screen() (width, height int, ok bool)
	PresentationProperties(path string) boundary.Properties
}

func Handle(v view.Presentation, display RenderingReader, s *State, req boundary.Request) []boundary.Request {
	r := reaction{v: v, display: display, s: s}
	switch q := req.(type) {
	case boundary.InputArrived:
		if post, ok := q.Body.(boundary.ScriptPosted); ok {
			r.post(post)
		}
	case boundary.EditRevised:
		if q.Edit.Checked != nil {
			maps.Copy(s.scripts, q.Edit.Checked.Scripts)
		}
	case boundary.Transitioned:
		r.transition(q)
	case boundary.PostScriptAttribution:
		r.set(q.Path, q.Property)
	case boundary.DocumentStarted:
		for _, path := range slices.Sorted(maps.Keys(s.launches)) {
			r.event(s.launches[path], boundary.ScriptEvent{Action: boundary.ScriptClose})
		}
		clear(s.launches)
		clear(s.monitored)
	case boundary.ScriptKeyed:
		if l := s.Launch(q.Script.Path); l != nil && l.Instance == q.Script {
			r.event(*l, boundary.ScriptEvent{Action: boundary.ScriptKey, KeyType: q.Type, Key: q.Key})
		}
	case boundary.StructureRevised:
		// A rebound tree may bind a script's anchors to Links it did not have, or drop the ones it had.
		if !q.Rebound {
			break
		}
		for _, object := range slices.Sorted(maps.Keys(s.launches)) {
			if scriptNode(v, object) == nil {
				continue
			}
			was, now := s.monitored[object], monitored(v, object)
			for _, m := range now {
				if !slices.Contains(was, m) {
					r.event(s.launches[object], boundary.ScriptEvent{Action: boundary.ScriptAddEvent, Monitored: []boundary.MonitoredEvent{m}})
				}
			}
			for _, m := range was {
				if !slices.Contains(now, m) {
					r.event(s.launches[object], boundary.ScriptEvent{Action: boundary.ScriptRemoveEvent, Monitored: []boundary.MonitoredEvent{m}})
				}
			}
			s.monitored[object] = now
		}
	}
	return r.raised
}

type reaction struct {
	v       view.Presentation
	display RenderingReader
	s       *State
	raised  []boundary.Request
}

func (r *reaction) emit(i boundary.ScriptInstruction) {
	r.raised = append(r.raised, boundary.ScriptInstructed{Instruction: i})
}
func (r *reaction) event(l boundary.ScriptLaunch, e boundary.ScriptEvent) {
	e.Instance = l.Instance
	r.emit(e)
}
func (r *reaction) instruct(l boundary.ScriptLaunch, a document.Action, label string, events []boundary.MonitoredEvent) {
	var action boundary.ScriptAction
	switch a {
	case document.Start:
		action = boundary.ScriptStart
	case document.Stop:
		action = boundary.ScriptStop
	case document.Pause:
		action = boundary.ScriptPause
	case document.Resume:
		action = boundary.ScriptResume
	case document.Abort:
		action = boundary.ScriptAbort
	default:
		return
	}
	r.event(l, boundary.ScriptEvent{Action: action, Label: label, Monitored: events})
}

// post reads the record the script sent and raises the action it names, or the Diagnostic for one naming nothing (D.5.5).
func (r *reaction) post(p boundary.ScriptPosted) {
	record := boundary.ScriptPost{From: boundary.FromScript, Event: p.Event}
	if p.Error != nil {
		record = boundary.ScriptPost{From: boundary.FromImperativePlayer, Error: p.Error}
	}
	r.raised = append(r.raised, boundary.ScriptPublished{Message: boundary.Posted{Path: p.Instance.Path, Post: record}})
	if p.Error == nil && p.Event["class"] == "edit" {
		command, _ := p.Event["command"].(string)
		arrived := boundary.EditArrived{Edit: boundary.Edit{Command: command}, Script: true}
		if p.CheckedEdit != nil {
			arrived.Edit = *p.CheckedEdit
		} else {
			arrived.Refusal = "script edit was not checked"
			if p.EditError != nil {
				arrived.Refusal = fmt.Sprintf("not an editing command: %v", p.EditError)
			}
		}
		r.raised = append(r.raised, boundary.VetScriptEdit{Object: p.Instance.Path, Edit: arrived})
		return
	}
	l := r.s.Launch(p.Instance.Path)
	if l == nil || l.Instance != p.Instance {
		return
	}
	if p.Error != nil {
		if scriptNode(r.v, p.Instance.Path) == nil {
			return
		}
		r.raised = append(r.raised, boundary.ActionRequest{Address: boundary.Address{Path: p.Instance.Path},
			Action: document.Abort, EventType: document.EventTypePresentation, ActionContext: boundary.ActionContext{Origin: boundary.TransitionReported}})
		return
	}
	if p.Event["class"] == "ncl" {
		r.postAction(p.Instance.Path, p.Event)
	}
}

func (r *reaction) postAction(path string, evt map[string]any) {
	eventType, _ := evt["type"].(string)
	switch eventType {
	case document.EventTypePresentation, document.EventTypeSelection, document.EventTypeAttribution:
	default:
		r.refuse(diagnostic.TransitionIgnored, path, fmt.Sprintf("post %v dropped: no such event type (D.5.5 p.385)", evt))
		return
	}
	name, _ := evt["label"].(string)
	if eventType == document.EventTypeAttribution {
		name, _ = evt["name"].(string)
	}
	var a document.AddressedAnchor
	var ok bool
	if node := scriptNode(r.v, path); node != nil {
		a, ok = r.v.Addressing().Own(node, eventType, name)
	}
	if !ok {
		r.refuse(diagnostic.PathEndsNowhere, path, fmt.Sprintf("post %v dropped: it names no area or property of the object", evt))
		return
	}
	action, ok := postedAction(evt["action"])
	if !ok {
		r.refuse(diagnostic.TransitionIgnored, path, fmt.Sprintf("post %v dropped: no such action (D.5.5 p.386)", evt))
		return
	}
	if eventType == document.EventTypeSelection {
		action = document.Start
	}
	r.raised = append(r.raised, boundary.ActionRequest{
		Address: boundary.Address{Path: path, Interface: string(a.Anchor())},
		Action:  action, EventType: eventType, Value: postedValue(evt["value"]), ActionContext: boundary.ActionContext{Origin: boundary.TransitionReported},
	})
}

func (r *reaction) refuse(code diagnostic.Code, subject, message string) {
	r.raised = append(r.raised, boundary.Diagnosed{Diagnostic: code.New(subject, message)})
}

func postedValue(v any) string {
	switch v := v.(type) {
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(v)
	}
	return ""
}

func postedAction(name any) (document.Action, bool) {
	switch name {
	case "start":
		return document.Start, true
	case "stop":
		return document.Stop, true
	case "abort":
		return document.Abort, true
	case "pause":
		return document.Pause, true
	case "resume":
		return document.Resume, true
	}
	return 0, false
}

func (r *reaction) set(path, property string) {
	l := r.s.Launch(scriptObject(r.v, path))
	n := scriptNode(r.v, path)
	if l == nil || n == nil || !n.Media.Imperative() {
		return
	}
	r.event(*l, boundary.ScriptEvent{Action: boundary.ScriptSet, Property: property, Value: r.v.Property(path, property)})
}
func scriptCause(origin boundary.TransitionOrigin) boundary.ScriptCause {
	switch origin {
	case boundary.TransitionCommanded:
		return boundary.ScriptCommanded
	case boundary.TransitionReported:
		return boundary.ScriptReported
	}
	return boundary.ScriptOther
}

func (r *reaction) transition(q boundary.Transitioned) {
	n := scriptNode(r.v, q.Path)
	if n == nil || !n.Media.Imperative() {
		return
	}
	object := scriptObject(r.v, q.Path)
	cause := scriptCause(q.Origin)
	if q.Event == (document.EventKey{Anchor: document.LambdaAnchor, EventType: document.EventTypePresentation}) {
		if !q.Changed {
			return
		}
		if q.Action == document.Start && r.s.Launch(object) == nil {
			src, code, err := scriptSource(r.v, r.s.scripts, object)
			if err != nil {
				return
			}
			r.s.seq++
			l := boundary.ScriptLaunch{Instance: boundary.ScriptInstance{Path: object, Seq: r.s.seq}, Src: src, Code: slices.Clone(code)}
			if r.display != nil {
				if screenWidth, screenHeight, ok := r.display.Screen(); ok {
					if w, h, ok := scriptCanvas(r.v, r.display, object, screenWidth, screenHeight); ok {
						l.Canvas = &boundary.CanvasSize{Width: w, Height: h}
					}
				}
			}
			r.s.launches[object] = l
			r.s.monitored[object] = monitored(r.v, object)
			// The Shell owns what goes out, so the launch it gets shares nothing with the State.
			out := l
			out.Code = slices.Clone(l.Code)
			if l.Canvas != nil {
				c := *l.Canvas
				out.Canvas = &c
			}
			r.emit(out)
		}
		l := r.s.Launch(object)
		if l == nil {
			return
		}
		switch q.Action {
		case document.Start:
			for _, p := range n.Media.Properties {
				if value := r.v.Property(q.Path, p.Name); value != "" {
					r.event(*l, boundary.ScriptEvent{Action: boundary.ScriptSet, Property: p.Name, Value: value})
				}
			}
			if !q.Woken {
				r.instruct(*l, document.Start, "", monitored(r.v, q.Path))
			}
		case document.Pause, document.Resume:
			if cause != boundary.ScriptReported {
				r.instruct(*l, q.Action, "", nil)
			}
		default:
			delete(r.s.launches, object)
			delete(r.s.monitored, object)
			if cause == boundary.ScriptReported {
				r.event(*l, boundary.ScriptEvent{Action: boundary.ScriptClose})
			} else {
				r.instruct(*l, q.Action, "", nil)
			}
			r.raised = append(r.raised, boundary.ScriptEnded{Object: object})
		}
		return
	}
	l := r.s.Launch(object)
	if l == nil || cause != boundary.ScriptCommanded {
		return
	}
	if area := n.AreaAt(q.Event.Anchor); q.Event.EventType == document.EventTypePresentation && area != nil {
		r.instruct(*l, q.Action, area.CodeLabel(), monitored(r.v, q.Path))
	} else if q.Event.EventType == document.EventTypeAttribution && q.Action == document.Start {
		r.set(q.Path, string(q.Event.Anchor))
	}
}

// scriptNode is the media at path, when one is there.
func scriptNode(v view.Presentation, path string) *document.Node {
	n := v.Node(path)
	if n == nil || n.Media == nil {
		return nil
	}
	return n
}

// scriptObject names the Reuse group's object a media instance belongs to.
func scriptObject(v view.Presentation, path string) string {
	if n := scriptNode(v, path); n != nil && n.Group != nil {
		return n.Group.Object().Path
	}
	return path
}

// scriptSource resolves a media object's src and reads the App bundle's code for it.
func scriptSource(v view.Presentation, scripts map[string][]byte, object string) (src string, code []byte, err error) {
	n := scriptNode(v, object)
	if n == nil {
		return "", nil, fmt.Errorf("no media is at %q", object)
	}
	src, found := n.Media.ScriptPath()
	if !found {
		return "", nil, fmt.Errorf("src %q is not in the App bundle", n.Media.Src)
	}
	if code, ok := scripts[src]; ok {
		return src, code, nil
	}
	return src, nil, fmt.Errorf("src %q is not in the App bundle", src)
}

// scriptCanvas sizes object's canvas on a screen of this size, when the media has a place.
func scriptCanvas(v view.Presentation, rendering RenderingReader, object string, screenWidth, screenHeight int) (width, height int, ok bool) {
	n := scriptNode(v, object)
	if n == nil || !hasPlace(v, n) {
		return 0, 0, false
	}
	props := rendering.PresentationProperties(object)
	return pixels(props["width"], screenWidth), pixels(props["height"], screenHeight), true
}

var placeNames = []string{"left", "right", "top", "bottom"}

func hasPlace(v view.Presentation, n *document.Node) bool {
	values := v.Values(n.Path)
	for _, name := range placeNames {
		if values[name] != "" {
			return true
		}
	}
	for _, rg := range n.Media.RegionAncestors {
		for _, name := range placeNames {
			if _, ok := rg.Geometry()[name]; ok {
				return true
			}
		}
	}
	return false
}

func pixels(size any, side int) int {
	length, _ := size.(boundary.Length)
	return max(int(math.Round(length.Fraction*float64(side)+length.Px)), 0)
}

func (s State) ScriptError(v view.Presentation, object string) string {
	_, _, err := scriptSource(v, s.scripts, object)
	if err != nil {
		return err.Error()
	}
	return ""
}
