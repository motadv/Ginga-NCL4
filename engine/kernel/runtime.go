package kernel

import (
	"ncl4/engine/kernel/internal/links"
	"ncl4/engine/kernel/view"
)

// runtimeView answers each query from Presentation control's State, so reading never changes it.
type runtimeView struct {
	read   view.Presentation
	assess links.Reader
	s      *State
}

func (s *State) Runtime() view.Runtime {
	_, presentation, assess := s.readings()
	return s.runtime(presentation, assess)
}

// readings builds one Presentation reading and the links reader over it, so every reader built from them agrees.
func (s *State) readings() (view.Kernel, view.Presentation, links.Reader) {
	kernel := s.kernel()
	presentation := s.presentation.View(kernel)
	return kernel, presentation, links.New(presentation, kernel)
}

// runtime holds presentation and assess, so the runtime model and the caller share one reading of the State.
func (s *State) runtime(presentation view.Presentation, assess links.Reader) view.Runtime {
	return runtimeView{read: presentation, assess: assess, s: s}
}

func (v runtimeView) StateOfEvent(path string, event view.Event) string {
	if child, inner, ok := v.child(path); ok {
		return child.Runtime().StateOfEvent(inner, event)
	}
	if a, ok := v.readAt(path, event.Interface); ok {
		return v.read.StateOfEvent(a.Node().Path, view.EventKey{Anchor: a.Anchor(), EventType: event.Type, Key: event.Key}).NCLName()
	}
	return view.StateSleeping.NCLName()
}

func (v runtimeView) OccurrencesOfEvent(path string, event view.Event) int {
	if child, inner, ok := v.child(path); ok {
		return child.Runtime().OccurrencesOfEvent(inner, event)
	}
	if a, ok := v.readAt(path, event.Interface); ok {
		return v.read.OccurrencesOfEvent(a.Node().Path, view.EventKey{Anchor: a.Anchor(), EventType: event.Type, Key: event.Key})
	}
	return 0
}

func (v runtimeView) Property(path, name string) string {
	if child, inner, ok := v.child(path); ok {
		return child.Runtime().Property(inner, name)
	}
	if v.s.nested.IsMedia(path) {
		if target, iface, ok := v.s.nested.PropertyTarget(path, name); ok {
			if child, found := v.s.children[path]; found {
				return child.Runtime().Property(target, iface)
			}
		}
	}
	if a, ok := v.readAt(path, name); ok {
		return v.assess.AssessedProperty(a)
	}
	return ""
}

func (v runtimeView) readAt(path, name string) (view.AddressedAnchor, bool) {
	if n := v.read.Node(path); n != nil {
		return v.read.Addressing().Reading(n, name)
	}
	return view.AddressedAnchor{}, false
}

// child names the Nested document a Composition path reaches, and the path within it.
func (v runtimeView) child(path string) (State, string, bool) {
	media, inner, ok := v.s.nested.Route(path)
	if !ok {
		return State{}, "", false
	}
	child, found := v.s.children[media]
	return child, inner, found
}

func (s State) Kept() view.Document      { return s.editing.Kept() }
func (s State) Presented() view.Document { return s.editing.Presented() }

// documentView reads the document Editing holds now, so a reader kept across an edit sees the new value.
type documentView struct {
	s         *State
	presented bool
}

func (v documentView) document() view.Document {
	if v.presented {
		return v.s.editing.Presented()
	}
	return v.s.editing.Kept()
}

func (v documentView) Property(path, name string) string { return v.document().Property(path, name) }
func (v documentView) HasNode(path string) bool          { return v.document().HasNode(path) }

// Views lends the modules the others' state as reads, each live so a later edit shows through.
func (s *State) Views() view.Views {
	_, presentation, assess := s.readings()
	return s.views(presentation, assess)
}

// views holds presentation and assess, so every reader shares one reading of the State.
func (s *State) views(presentation view.Presentation, assess links.Reader) view.Views {
	return view.Views{
		Runtime:   s.runtime(presentation, assess),
		Kept:      documentView{s: s},
		Presented: documentView{s: s, presented: true},
	}
}
