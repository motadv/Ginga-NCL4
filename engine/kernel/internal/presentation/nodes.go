package presentation

import (
	"strconv"
	"time"

	"ncl4/engine/kernel/view"
	"ncl4/engine/ncl/document"
)

func isNested(n *document.Node) bool {
	return n != nil && n.Media != nil && document.IsNCLMediaType(n.Media.MIME())
}

func mediaAt(nodes map[string]*document.Node, path string) *document.Node {
	if n := nodes[path]; n != nil && n.Media != nil {
		return n
	}
	return nil
}

func instanceName(n *document.Node) string {
	if n.Group != nil {
		return n.Group.Object().Path
	}
	return n.Path
}

func renderedIn(nodes map[string]*document.Node, object string) bool {
	n := mediaAt(nodes, object)
	return n == nil || n.Drawn()
}

func isImperativeIn(nodes map[string]*document.Node, path string) bool {
	n := mediaAt(nodes, path)
	return n != nil && n.Media.Imperative()
}

func currentTimeOf(nodes map[string]*document.Node, kernel view.Kernel, now time.Time, path string) string {
	n := nodes[path]
	if n == nil {
		return ""
	}
	if n.Media == nil || n.Media.Discrete() {
		return "0"
	}
	return strconv.FormatFloat(kernel.Playhead(instanceName(n), now).Position, 'f', -1, 64)
}
