package output

import (
	"path/filepath"
	"slices"
	"strings"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/view"
	"ncl4/engine/ncl/document"
)

type projection struct {
	view.Presentation
	Peers
	nestedNodes []view.OutputNode
	nestedFonts []view.Font
}

func Read(v view.Presentation, peers Peers, asked boundary.ProjectionAsked) boundary.ProjectionBuilt {
	p := projection{Presentation: v, Peers: peers}
	if peers.Nested != nil {
		p.nestedNodes, p.nestedFonts = peers.Nested()
	}
	built := boundary.ProjectionBuilt{
		Values:  p.project(asked.Changed, asked.All),
		Changed: wirePaths(p, asked.Changed),
		All:     asked.All,
		Cause:   asked.Cause,
	}
	if oracleOn() && !asked.All {
		built.Full = p.project(nil, true)
	}
	return built
}

func wirePaths(p projection, paths []string) []string {
	wire := make([]string, len(paths))
	for i, path := range paths {
		wire[i] = p.WirePath(path)
	}
	return wire
}

func (e projection) WirePath(path string) string {
	if path == "" || path == e.Root().Path {
		return wireBody(e.Presentation)
	}
	return wireBody(e.Presentation) + "/" + path
}

// project rebuilds Changed's nodes, or the whole document when all is set, plus the node list, head and Focus.
func (e projection) project(changed []string, all bool) boundary.Projection {
	p := boundary.Projection{}
	var nodes []boundary.NodeEntry
	var walk func(n *document.Node)
	walk = func(n *document.Node) {
		// A sensory effect is driven through the Shell's renderer adapter, not published to the Player.
		if n.Type != document.NodeEffect {
			nodes = append(nodes, e.nodeEntry(n))
			if all {
				e.projectNodeInto(p, n)
			}
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(e.Root())
	for _, n := range e.nestedNodes {
		nodes = append(nodes, boundary.NodeEntry{Path: n.Path, Type: n.Type, MIME: n.MIME, Src: n.Src, Device: n.Device,
			DeviceID: n.DeviceID})
	}
	p[nodesGroup] = map[boundary.Projected]any{{Leaf: boundary.LeafNodes}: nodes}
	p[headGroup] = map[boundary.Projected]any{{Leaf: boundary.LeafHead}: e.fontFaces()}
	focusPath, focusSelected := "", false
	if e.Focus != nil {
		focusPath, focusSelected = e.Focus.Focus()
	}
	if path := focusPath; path != "" {
		flag := boundary.FocusFocused
		if focusSelected {
			flag = boundary.FocusSelected
		}
		p[focusGroup] = map[boundary.Projected]any{{Leaf: boundary.LeafFocus, Path: e.WirePath(path)}: flag}
	}
	if !all {
		for _, path := range changed {
			if n := e.Node(path); n != nil && n.Type != document.NodeEffect {
				e.projectNodeInto(p, n)
			}
		}
	}
	return p
}

func (e projection) projectNodeInto(p boundary.Projection, n *document.Node) {
	topics := e.projectNode(n)
	if len(topics) != 0 {
		p[e.WirePath(n.Path)] = topics
	}
}

func (e projection) nodeEntry(n *document.Node) boundary.NodeEntry {
	entry := boundary.NodeEntry{Path: n.Path, Type: n.Type.String()}
	if n == e.Root() {
		entry.Path = e.WirePath("")
	}
	if m := n.Media; m != nil {
		entry.MIME, entry.Device, entry.DeviceID = m.MIME(), m.Placement(), m.RemoteDevice
		if !n.IsSettings() {
			entry.Src = ResolveSrc(m.Src)
		}
	}
	return entry
}

func (e projection) projectNode(n *document.Node) map[boundary.Projected]any {
	p := map[boundary.Projected]any{}
	path := e.WirePath(n.Path)
	values := nodeValues(e.Presentation, n)
	for name, v := range values {
		p[boundary.Projected{Leaf: boundary.LeafValue, Path: path, Interface: name}] = v
	}
	p[boundary.Projected{Leaf: boundary.LeafInterfaces, Path: path}] = interfacesOf(n, values)

	if e.Prepared != nil {
		if anchor, ok := e.Prepared.PreparedAnchor(n.Path); ok {
			p[boundary.Projected{Leaf: boundary.LeafPrepared, Path: path, Interface: anchor, Event: boundary.PreparationEvent}] = true
		}
	}
	for _, key := range e.StartedEventKeys(n.Path) {
		state, occurrences := e.StateOfEvent(n.Path, key), e.OccurrencesOfEvent(n.Path, key)
		at := boundary.Projected{Path: path, Interface: string(key.Anchor), Event: key.EventType + "Event", Key: key.Key}
		if key.Anchor == document.LambdaAnchor {
			at.Interface = ""
		}
		p[withLeaf(at, boundary.LeafState)] = state.NCLName()
		p[withLeaf(at, boundary.LeafOccurrences)] = occurrences
		if key.EventType == document.EventTypeSelection {
			p[withLeaf(at, boundary.LeafUser)] = boundary.AnonymousUser
		}
	}
	return p
}

func withLeaf(at boundary.Projected, leaf boundary.Leaf) boundary.Projected {
	at.Leaf = leaf
	return at
}

func interfacesOf(n *document.Node, values map[string]any) []boundary.InterfaceEntry {
	var list []boundary.InterfaceEntry
	if n.Media != nil {
		for _, a := range n.Media.Areas {
			list = append(list, boundary.InterfaceEntry{ID: string(a.Anchor()), Kind: boundary.InterfaceArea})
		}
	}
	for _, port := range n.Ports {
		list = append(list, boundary.InterfaceEntry{ID: port.ID, Kind: boundary.InterfacePort})
	}
	for _, port := range n.SwitchPorts {
		list = append(list, boundary.InterfaceEntry{ID: port.ID, Kind: boundary.InterfaceSwitchPort})
	}
	properties := make(map[string]bool, len(values))
	for name := range values {
		properties[name] = true
	}
	for _, property := range n.DeclaredProperties() {
		properties[property.Name] = true
	}
	names := make([]string, 0, len(properties))
	for name := range properties {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		list = append(list, boundary.InterfaceEntry{ID: name, Kind: boundary.InterfaceProperty})
	}
	return list
}

func (e projection) fontFaces() []boundary.FontFace {
	faces := []boundary.FontFace{}
	for _, f := range e.nestedFonts {
		faces = append(faces, boundary.FontFace{Family: f.FontFamily, Src: ResolveSrc(f.Src), Style: orNormal(f.FontStyle), Weight: orNormal(f.FontWeight)})
	}
	return faces
}

// ResolveSrc names a src as the App bundle places it, leaving absolute URLs as they are.
func ResolveSrc(src string) string {
	if src == "" || strings.Contains(src, "://") {
		return src
	}
	return filepath.ToSlash(strings.TrimPrefix(filepath.Clean(src), string(filepath.Separator)))
}
func orNormal(v string) string {
	if v == "" {
		return "normal"
	}
	return v
}
