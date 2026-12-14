package kernel

import (
	"ncl4/engine/kernel/internal/preparation"
	"ncl4/engine/kernel/view"
)

// preparationReader lends Preparation's held anchors to Presentation control as read-only values.
type preparationReader struct {
	own *preparation.State
}

func (p preparationReader) PreparedAnchor(path string) (string, bool) {
	return p.own.PreparedAnchor(path)
}

func (p preparationReader) Anchor(v view.Presentation, path, anchor string) string {
	return string(preparation.Anchor(v.Node(path), view.Anchor(anchor)))
}

func (p preparationReader) Prepared(v view.Presentation, path, anchor string) bool {
	return p.own.Prepared(v, path, anchor)
}
