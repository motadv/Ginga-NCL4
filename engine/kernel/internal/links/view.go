package links

import (
	"strconv"

	"ncl4/engine/kernel/view"
	"ncl4/engine/ncl/document"
)

// Reader is what Links reads: the core view plus the Kernel ports another module answers.
type Reader interface {
	view.Presentation
	// AssessedProperty is a property value as a Link's condition reads it, currentTime and a script's function included.
	AssessedProperty(a document.AddressedAnchor) string
	// PresentedAt says an area anchor's presentation event is occurring or paused (A.3.18 p.149).
	PresentedAt(path string, anchor document.Anchor) bool
}

type combined struct {
	view.Presentation
	kernel view.Kernel
}

// New combines the core view with the Kernel ports Links needs.
func New(p view.Presentation, kernel view.Kernel) Reader {
	return combined{Presentation: p, kernel: kernel}
}

func (v combined) AssessedProperty(a document.AddressedAnchor) string {
	n, name := a.Node(), a.Anchor()
	if name == document.CurrentTimeAnchor {
		return currentTime(v.Presentation, v.kernel, n)
	}
	if value, ok := assess(v.Presentation, v.kernel, a); ok {
		return value
	}
	return v.Presentation.Property(n.Path, string(name))
}

// PresentedAt says an area anchor's presentation event is occurring or paused (A.3.18 p.149).
func (v combined) PresentedAt(componentPath string, anchor document.Anchor) bool {
	if componentPath == "" {
		return false
	}
	if n := v.Node(componentPath); n != nil && n.AreaAt(anchor) != nil {
		return v.StateOfEvent(componentPath, anchorKey(anchor)) != document.StateSleeping
	}
	if n := v.Node(componentPath); n == nil || n.Media == nil {
		return true
	}
	return v.StateOfEvent(componentPath, presentationKey()) != document.StateSleeping
}

func assess(p view.Presentation, kernel view.Kernel, a document.AddressedAnchor) (string, bool) {
	n := a.Node()
	if n == nil || n.Media == nil || !n.Media.Imperative() || !p.Addressing().IsProperty(a) || kernel == nil {
		return "", false
	}
	return kernel.Assess(objectPath(n), string(a.Anchor()))
}

func currentTime(p view.Presentation, kernel view.Kernel, n *document.Node) string {
	if n == nil {
		return ""
	}
	if n.Media == nil || n.Media.Discrete() || kernel == nil {
		return "0"
	}
	return strconv.FormatFloat(kernel.Playhead(objectPath(n), p.Now()).Position, 'f', -1, 64)
}

func objectPath(n *document.Node) string {
	if n != nil && n.Group != nil {
		return n.Group.Object().Path
	}
	if n == nil {
		return ""
	}
	return n.Path
}

func anchorKey(anchor document.Anchor) document.EventKey {
	return document.EventKey{Anchor: anchor, EventType: document.EventTypePresentation}
}

func presentationKey() document.EventKey {
	return document.EventKey{EventType: document.EventTypePresentation}
}
