package output

import (
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/view"
	"ncl4/engine/ncl/document"
)

func (s *State) preparationCommand(v view.Presentation, r boundary.PreparationCommand) {
	n := v.Node(r.Path)
	if n == nil || n.Media == nil {
		return
	}
	object := r.Path
	if n.Group != nil {
		object = n.Group.Object().Path
	}
	action := document.Start
	switch r.Action {
	case boundary.ActionDiscardPreparation:
		action = document.Abort
	case boundary.ActionPausePreparation:
		action = document.Pause
	case boundary.ActionResumePreparation:
		action = document.Resume
	}
	s.entries = append(s.entries, boundary.Transition{Path: r.Path, Object: object, Event: document.EventKey{EventType: document.EventTypePreparation, Anchor: r.Anchor}, Action: action, Origin: boundary.TransitionCommanded, At: v.Now(), Changed: true, StartAnchor: r.Anchor, From: r.From, Ask: r.Action})
	s.stale.note(r.Path)
}
func actionName(a document.Action) string {
	return map[document.Action]string{document.Start: boundary.ActionStart, document.Stop: boundary.ActionStop, document.Pause: boundary.ActionPause, document.Resume: boundary.ActionResume, document.Abort: boundary.ActionAbort}[a]
}

func playerRenders(v view.Presentation, path string) bool {
	n := v.Node(path)
	if n != nil && n.Group != nil {
		n = n.Group.Object()
	}
	return n == nil || (n.Drawn() && !document.IsNCLMediaType(n.Media.MIME()))
}

func transitionEntry(v view.Presentation, kernel view.Kernel, r boundary.Transitioned) boundary.Transition {
	entry := r.Logged()
	n := v.Node(r.Path)
	switch r.Event.EventType {
	case document.EventTypePresentation:
		if r.Event.Anchor != document.LambdaAnchor || n == nil || n.Media == nil || !r.Changed {
			break
		}
		imperative := n.Media.Imperative()
		if (r.Origin == boundary.TransitionReported && !imperative) || r.Origin == boundary.TransitionDisplayed {
			break
		}
		entry.Ask = actionName(r.Action)
		if r.Action == document.Start {
			entry.StartAnchor = document.Anchor(kernel.Anchor(r.Path, string(v.MainEvent(r.Path))))
			entry.From = r.Playhead.Position
		}
	case document.EventTypeAttribution:
		// A Gradual attribution's pause, resume, stop, abort and end each move the value the wire holds (ADR gradual-attribution).
		if r.Action != document.Start && r.Event.Anchor != document.CurrentTimeAnchor && n != nil && n.Media != nil && !n.Media.Imperative() {
			entry.Ask = boundary.ActionSet
			break
		}
		if r.Action != document.Start || r.Origin != boundary.TransitionCommanded {
			break
		}
		if r.Event.Anchor != document.CurrentTimeAnchor {
			entry.Ask = boundary.ActionSet
			break
		}
		if v.StateOfEvent(r.Path, document.EventKey{EventType: document.EventTypePresentation}) != document.StateSleeping {
			entry.Ask = boundary.ActionSeek
			entry.From = r.Playhead.Position
			break
		}
		if pending, ok := kernel.Pending(r.Object); ok && pending.Path == r.Path {
			entry.Ask = boundary.ActionSeek
			entry.From = kernel.StartFrom(r.Object, boundary.ContentFacts{Path: r.Path, Main: v.MainEvent(r.Path), ExplicitDur: v.Property(r.Path, "explicitDur")})
		}
	}
	return entry
}
