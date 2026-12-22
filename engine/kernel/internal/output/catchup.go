package output

import (
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/view"
	"ncl4/engine/ncl/document"
)

// catchUp is where a document that started in the past stands on its way to the present (A.3.22.2 Table A.38).
type catchUp int

const (
	none catchUp = iota
	running
	reached
)

// holdSeal keeps what only the held batch carries, as the entries and messages stay in the State.
func (s *State) holdSeal(b boundary.Batch) {
	if b.Reaction != nil {
		s.diagnostics = append(s.diagnostics, b.Reaction.Diagnostics...)
	}
}

// settle leaves each object only what it takes to present it as it stands now: its last start, at its present position, and what followed.
func (s *State) settle(v view.Presentation, kernel view.Kernel, b *boundary.Batch) {
	if b.Reaction != nil {
		b.Reaction.Diagnostics = append(b.Reaction.Diagnostics, s.diagnostics...)
	}
	s.diagnostics = nil
	_, frozen := s.frames()
	w := wireRootOf(v)
	shown := func(object string) bool {
		_, keepsFrame := frozen[wirePathOf(object, w.body, w.root)]
		return keepsFrame || v.InstancePresented(object)
	}
	first := map[string]int{}
	for i, t := range b.Transitions {
		if t.Event != presentationEvent {
			continue
		}
		switch t.Ask {
		case boundary.ActionStart:
			if shown(t.Object) {
				first[t.Object] = i
			}
		case boundary.ActionStop, boundary.ActionAbort:
			if !shown(t.Object) {
				first[t.Object] = i + 1
			}
		}
	}
	kept := b.Transitions[:0]
	for i, t := range b.Transitions {
		loads := t.Event.EventType == document.EventTypePreparation && routeOf(v, t.Object) == toPlayer
		if t.Ask == boundary.ActionSeek || i < first[t.Object] && !loads {
			continue
		}
		if t.Ask == boundary.ActionStart && timed(v, t.Object) {
			t.From = kernel.Playhead(t.Object, v.Now()).Position
		}
		kept = append(kept, t)
	}
	b.Transitions = kept
}

var presentationEvent = document.EventKey{EventType: document.EventTypePresentation}

func timed(v view.Presentation, object string) bool {
	n := v.Node(object)
	return n != nil && n.Media != nil && !n.Media.Discrete() && !n.Media.Imperative()
}

// lastFramesAfter moves the stop that keeps a last frame behind the start of its media, as both happened on the way to the present.
func lastFramesAfter(frames, commands []boundary.Message, frozen map[string]string) (before, after []boundary.Message) {
	var last []boundary.Message
	for _, m := range frames {
		a, ok := m.(boundary.PlayerAction)
		if _, keepsFrame := frozen[a.At.Path]; ok && a.Freeze && keepsFrame {
			last = append(last, m)
			continue
		}
		before = append(before, m)
	}
	return before, append(commands, last...)
}
