package kernel

import (
	"time"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/internal/preparation"
	"ncl4/engine/kernel/internal/presentation"
	"ncl4/engine/kernel/view"
)

// presentationControl is built on first use, as a call whose requests never reach Presentation control needs none.
func (call *session) presentationControl() *presentation.Control {
	if call.control == nil {
		call.control = presentation.Begin(&call.state.presentation, call.reads().kernel)
	}
	return call.control
}

// kernelView lends Presentation control what it reads of the other modules' state, and never
// asks a module to decide anything.
type kernelView struct{ s *State }

func (s *State) kernel() view.Kernel { return kernelView{s: s} }

func (v kernelView) Playhead(instance string, now time.Time) boundary.ContentPlayhead {
	return v.s.content.Playhead(instance, now)
}

func (v kernelView) StartFrom(instance string, f boundary.ContentFacts) float64 {
	return v.s.content.StartFrom(v.presentation(), instance, f)
}

func (v kernelView) Pending(object string) (boundary.PendingStart, bool) {
	return v.s.display.Pending(object)
}

func (v kernelView) Awaited(object string) (string, bool) { return v.s.display.Awaited(object) }

func (v kernelView) PlayerLoads(path string) bool {
	return v.s.display.PlayerLoads(v.presentation(), path)
}

func (v kernelView) Prepared(path, anchor string) bool {
	return v.s.preparation.Prepared(v.presentation(), path, anchor)
}

func (v kernelView) PreparedAnchor(path string) (string, bool) {
	return v.s.preparation.PreparedAnchor(path)
}

func (v kernelView) Anchor(path, anchor string) string {
	return string(preparation.Anchor(v.presentation().Node(path), view.Anchor(anchor)))
}

func (v kernelView) Assess(object, property string) (string, bool) {
	return ncluaReader{own: &v.s.nclua, display: &v.s.display}.Assess(object, property, v.s.port)
}

// presentation lends the presented tree as Presentation control reads it while stepping itself.
func (v kernelView) presentation() view.Presentation {
	return v.s.presentation.View(v)
}

func (v kernelView) Screen() (width, height int, ok bool) {
	screen, ok := v.s.display.Screen()
	return screen.Width, screen.Height, ok
}

func (v kernelView) ScriptError(object string) string {
	return v.s.nclua.ScriptError(v.presentation(), object)
}
