package output

import (
	"maps"
	"slices"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/view"
	"ncl4/engine/ncl/document"
)

// frameChange is one transition's effect on the frames the Player keeps, in the order it happened (A.3.11).
type frameChange struct {
	// media is the wire path of a media whose frame freezes, or starts again.
	media string
	// freeze keeps the media's last frame; start lets a frame go as the media restarts.
	freeze bool
	start  bool
	// parent is the composition whose wire path bounds a frozen frame.
	parent string
	// composition is a composition whose end lets its frozen children's frames go.
	composition string
	// body says the body's presentation ended, so every frozen frame goes.
	body bool
}

// noteFrame reads one transition for its effect on the frames the Player keeps (A.3.11).
func (s *State) noteFrame(v view.Presentation, r boundary.Transitioned) {
	if r.Event.EventType != document.EventTypePresentation || r.Event.Anchor != document.LambdaAnchor {
		return
	}
	body, root := wireBody(v), ""
	if n := v.Root(); n != nil {
		root = n.Path
	}
	media := wirePathOf(r.Object, body, root)
	if n := v.Node(r.Object); n != nil && n.Media != nil {
		if !r.Changed {
			return
		}
		switch {
		case r.Action == document.Start:
			s.pending = append(s.pending, frameChange{media: media, start: true})
		case r.Action == document.Stop && r.Origin != boundary.TransitionCommanded && freezes(v, r.Object):
			parent := ""
			if n.Parent != nil {
				parent = wirePathOf(n.Parent.Path, body, root)
			}
			s.pending = append(s.pending, frameChange{media: media, freeze: true, parent: parent})
		}
		return
	}
	if r.Action == document.Stop || r.Action == document.Abort {
		s.pending = append(s.pending, frameChange{composition: wirePathOf(r.Path, body, root)})
	}
}

// frames turns this Reaction's frame changes into the messages that go first, and the frozen set they leave.
func (s State) frames() ([]boundary.Message, map[string]string) {
	frozen := maps.Clone(s.frozen)
	var messages []boundary.Message
	for _, c := range s.pending {
		switch {
		case c.body:
			for _, object := range slices.Sorted(maps.Keys(frozen)) {
				delete(frozen, object)
				messages = append(messages, frameStop(object))
			}
		case c.composition != "":
			for _, object := range slices.Sorted(maps.Keys(frozen)) {
				if frozen[object] == c.composition {
					delete(frozen, object)
					messages = append(messages, frameStop(object))
				}
			}
		case c.start:
			delete(frozen, c.media)
		case c.freeze:
			frozen[c.media] = c.parent
			messages = append(messages, boundary.PlayerAction{
				At:     boundary.Projected{Path: c.media, Event: boundary.PresentationEvent},
				Action: boundary.ActStop,
				Freeze: true,
			})
		}
	}
	return messages, frozen
}

func frameStop(object string) boundary.Message {
	return boundary.PlayerAction{
		At:     boundary.Projected{Path: object, Event: boundary.PresentationEvent},
		Action: boundary.ActStop,
	}
}

// keepParents leaves only the frozen paths the wire kept, each with the composition that bounds it.
func keepParents(frozen map[string]string, kept map[string]bool) map[string]string {
	next := make(map[string]string, len(kept))
	for object := range kept {
		if parent, ok := frozen[object]; ok {
			next[object] = parent
		}
	}
	return next
}

func wirePathOf(path, body, root string) string {
	if path == "" || path == root {
		return body
	}
	return body + "/" + path
}
