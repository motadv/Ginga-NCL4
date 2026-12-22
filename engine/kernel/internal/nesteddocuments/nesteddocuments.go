// Package nesteddocuments is the Nested documents Kernel module: a Nested document runs as a Kernel state
// inside its parent's, under the media that embeds it (ADR nested-ncl-documents).
package nesteddocuments

import (
	"maps"
	"slices"
	"strings"
	"time"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/view"
	"ncl4/engine/ncl/document"
)

// Doc is one Nested document placed under its embedding media.
type Doc struct {
	// MediaPath is the embedding media's Composition path in the parent document.
	MediaPath string
	Document  *document.Document
	// Syntax is the written graph the Editing module re-checks an edit against.
	Syntax any
	// Children are the Nested documents this one embeds, with paths relative to this document's body.
	Children []boundary.NestedDocument
}

// State holds every Nested document a Kernel state embeds.
type State struct {
	// body is the parent document's wire body, which a child's wire path starts under.
	body   string
	parent *document.Document
	docs   map[string]Doc
}

// Open places each Nested document under its media's wire path, so its own nodes are ordinary topics there.
func Open(parent *document.Document, docs []boundary.NestedDocument) State {
	if parent == nil || parent.Body == nil {
		return State{docs: map[string]Doc{}}
	}
	s := State{body: wireBody(parent), parent: parent, docs: map[string]Doc{}}
	for _, d := range docs {
		if d.Document == nil || d.Document.Body == nil {
			continue
		}
		s.place(find(parent.Body, d.MediaPath), d)
	}
	return s
}

func (s *State) place(media *document.Node, d boundary.NestedDocument) {
	nestRegions(d.Document, regionChain(media))
	s.docs[d.MediaPath] = Doc{MediaPath: d.MediaPath, Document: d.Document, Syntax: d.Syntax, Children: d.Children}
}

// nestRegions lays the child's regions out inside the embedding media's region (A.3.5 p.112, ADR nested-ncl-documents).
func nestRegions(doc *document.Document, parent []*document.Region) {
	if len(parent) == 0 {
		return
	}
	var walk func(*document.Node)
	walk = func(n *document.Node) {
		if m := n.Media; m != nil {
			if m.Region != nil {
				m.RegionAncestors = append(slices.Clone(parent), m.RegionAncestors...)
			}
			if m.DescriptorSwitch != nil {
				nestChoice(m.DescriptorSwitch.Default, parent)
				for i := range m.DescriptorSwitch.BindRules {
					nestChoice(&m.DescriptorSwitch.BindRules[i].Choice, parent)
				}
			}
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(doc.Body)
}

func nestChoice(choice *document.DescriptorChoice, parent []*document.Region) {
	if choice != nil && choice.Region != nil {
		choice.RegionAncestors = append(slices.Clone(parent), choice.RegionAncestors...)
	}
}

// regionChain is a media's placing region, ancestors first, as a node inside it composes its own geometry.
func regionChain(n *document.Node) []*document.Region {
	if n == nil || n.Media == nil || n.Media.Region == nil {
		return nil
	}
	return append(slices.Clone(n.Media.RegionAncestors), n.Media.Region)
}

// wireBody is the first topic level of a document: its body's id, or the document's when the body has none.
func wireBody(doc *document.Document) string {
	if body := doc.Body.ID; body != "" {
		return body
	}
	return doc.ID
}

func (s State) Copy() State {
	c := s
	c.docs = make(map[string]Doc, len(s.docs))
	for path, d := range s.docs {
		c.docs[path] = d
	}
	return c
}

// Body is the parent document's wire body, which a Nested document's wire path starts under.
func (s State) Body() string { return s.body }

// Compose names one of this document's own or embedded paths as the parent places it under media,
// or returns "" when path names none of them.
func (s State) Compose(media, path string) string {
	if media == "" || path == "" || s.parent == nil || s.parent.Body == nil {
		return ""
	}
	body := bodyName(s.parent)
	if body != "" && (path == body || strings.HasPrefix(path, body+"/")) {
		return media + "/" + body + strings.TrimPrefix(path, body)
	}
	if !hasPrefix(s.subtreePaths(), path) {
		return ""
	}
	return media + "/" + body + "/" + path
}

// subtreePaths lists the composition paths of this document's nodes and those it embeds, under its body.
func (s State) subtreePaths() []string {
	var paths []string
	var walk func(*document.Node)
	walk = func(n *document.Node) {
		for _, c := range n.Children {
			if c.Path != "" {
				paths = append(paths, c.Path)
			}
			walk(c)
		}
	}
	walk(s.parent.Body)
	for _, d := range s.Documents() {
		paths = append(paths, nestedPaths("", d.MediaPath, d.Document, d.Children)...)
	}
	return paths
}

func nestedPaths(prefix, mediaPath string, doc *document.Document, children []boundary.NestedDocument) []string {
	if doc == nil || doc.Body == nil {
		return nil
	}
	base := mediaPath + "/" + bodyName(doc)
	if prefix != "" {
		base = prefix + "/" + base
	}
	paths := []string{base}
	var walk func(*document.Node)
	walk = func(n *document.Node) {
		for _, c := range n.Children {
			paths = append(paths, base+"/"+c.Path)
			walk(c)
		}
	}
	walk(doc.Body)
	for _, child := range children {
		paths = append(paths, nestedPaths(base, child.MediaPath, child.Document, child.Children)...)
	}
	return paths
}

func bodyName(doc *document.Document) string {
	if doc.Body.Path != "" {
		return doc.Body.Path
	}
	return doc.ID
}

func hasPrefix(paths []string, path string) bool {
	for _, p := range paths {
		if path == p || strings.HasPrefix(path, p+"/") {
			return true
		}
	}
	return false
}

// Documents lists the Nested documents this state embeds. One whose media an edit removed is kept but not listed,
// as a restart of the document may bring the media back (A.3.22.2).
func (s State) Documents() []Doc {
	docs := make([]Doc, 0, len(s.docs))
	for _, path := range slices.Sorted(maps.Keys(s.docs)) {
		if find(s.parent.Body, path) != nil {
			docs = append(docs, s.docs[path])
		}
	}
	return docs
}

// Nodes lists the Nested documents' nodes under their media's wire path.
func (s State) Nodes() []view.OutputNode {
	var entries []view.OutputNode
	for _, d := range s.Documents() {
		body := d.Document.Body
		prefix := s.Wire(d.MediaPath)
		entries = append(entries, view.OutputNode{Path: prefix, Type: "context"})
		var walk func(n *document.Node)
		walk = func(n *document.Node) {
			for _, c := range n.Children {
				entry := view.OutputNode{Path: prefix + "/" + c.Path, Type: c.Type.String()}
				if c.Media != nil {
					entry.MIME, entry.Src, entry.Device = c.Media.MIME(), c.Media.Src, c.Media.Placement()
					entry.DeviceID = c.Media.RemoteDevice
				}
				entries = append(entries, entry)
				walk(c)
			}
		}
		walk(body)
	}
	return entries
}

// Body is the document's body name, its first Composition level.
func (d Doc) Body() string { return bodyName(d.Document) }

// Wire is the document's first topic level, relative to its parent's body.
func (d Doc) Wire() string { return d.MediaPath + "/" + bodyName(d.Document) }

// Wire is the first topic level of the Nested document under media, relative to this document's body.
func (s State) Wire(media string) string {
	d, ok := s.docs[media]
	if !ok || d.Document == nil || d.Document.Body == nil {
		return ""
	}
	return d.Wire()
}

// WireUnder is the first topic level of a body the Nested document under media embeds, under this document's body.
func (s State) WireUnder(media, body string) string { return s.body + "/" + media + "/" + body }

// Doc is the Nested document under media, listed or not.
func (s State) Doc(media string) (Doc, bool) {
	d, ok := s.docs[media]
	return d, ok
}

// IsMedia reports whether media names one of this document's Nested documents.
func (s State) IsMedia(media string) bool {
	_, ok := s.docs[media]
	return ok
}

// Route names the Nested document a wire path reaches, and the path within it, with the body id in front.
func (s State) Route(path string) (media, childPath string, ok bool) {
	for _, d := range s.Documents() {
		prefix := s.Wire(d.MediaPath)
		if path == prefix {
			return d.MediaPath, bodyName(d.Document), true
		}
		if rest, found := strings.CutPrefix(path, prefix+"/"); found {
			return d.MediaPath, rest, true
		}
	}
	return "", "", false
}

// Boundary is a child event the embedding media mirrors.
type Boundary struct {
	Anchor    document.Anchor
	Path      string
	Interface string
}

// Boundaries lists the child body and each body port whose transitions the parent media mirrors.
func (s State) Boundaries(media string) []Boundary {
	d, ok := s.docs[media]
	if !ok {
		return nil
	}
	return selfBoundaries(d.Document)
}

// SelfBoundaries lists this document's own body and body ports, which its embedding media mirrors.
func (s State) SelfBoundaries() []Boundary { return selfBoundaries(s.parent) }

func selfBoundaries(doc *document.Document) []Boundary {
	if doc == nil || doc.Body == nil {
		return nil
	}
	body := doc.Body
	list := []Boundary{{Anchor: document.LambdaAnchor, Path: body.Path}}
	for _, p := range body.Ports {
		if _, unresolved := p.Interface.(document.UnresolvedInterface); p.Target == nil || unresolved {
			continue
		}
		list = append(list, Boundary{Anchor: document.Anchor(p.ID), Path: p.Target.Path, Interface: interfaceID(p.Interface)})
	}
	return list
}

func interfaceID(i document.Interface) string {
	if i == nil {
		return ""
	}
	return i.InterfaceID()
}

// Properties lists the property names the embedding media declares, in authored order.
func (s State) Properties(media string) []string {
	n := find(s.parent.Body, media)
	if n == nil || n.Media == nil {
		return nil
	}
	names := make([]string, 0, len(n.Media.Properties))
	for _, p := range n.Media.Properties {
		names = append(names, p.Name)
	}
	return names
}

// PropertyTarget names the child interface a property the embedding media declares reaches,
// through a port of the child body or as a property of the body itself (ADR nested-ncl-documents).
func (s State) PropertyTarget(media, name string) (path, iface string, ok bool) {
	d, found := s.docs[media]
	if !found || d.Document == nil || d.Document.Body == nil {
		return "", "", false
	}
	if !slices.Contains(s.Properties(media), name) {
		return "", "", false
	}
	return resolveProperty(d.Document.Body, childrenOf(d.Children), name)
}

func childrenOf(list []boundary.NestedDocument) map[string]boundary.NestedDocument {
	docs := make(map[string]boundary.NestedDocument, len(list))
	for _, d := range list {
		docs[d.MediaPath] = d
	}
	return docs
}

func resolveProperty(body *document.Node, docs map[string]boundary.NestedDocument, name string) (string, string, bool) {
	if body == nil {
		return "", "", false
	}
	for _, p := range body.Ports {
		if p.ID != name {
			continue
		}
		if _, unresolved := p.Interface.(document.UnresolvedInterface); p.Target == nil || unresolved {
			return "", "", false
		}
		iface := interfaceID(p.Interface)
		if iface == "" {
			return "", "", false
		}
		if d, ok := docs[p.Target.Path]; ok && d.Document != nil && d.Document.Body != nil &&
			p.Target.Media != nil && slices.ContainsFunc(p.Target.Media.Properties, func(q document.Property) bool { return q.Name == iface }) {
			return resolveProperty(d.Document.Body, childrenOf(d.Children), iface)
		}
		return p.Target.Path, iface, true
	}
	for _, p := range body.DeclaredProperties() {
		if p.Name == name {
			return body.Path, name, true
		}
	}
	return "", "", false
}

// Handle translates the boundary's transitions in both directions.
func Handle(v view.Presentation, s *State, req boundary.Request) []boundary.Request {
	switch r := req.(type) {
	case boundary.Transitioned:
		if r.Mirrored {
			return nil
		}
		step, ok := s.step(r)
		if !ok {
			return nil
		}
		return []boundary.Request{step}
	case boundary.DocumentStarted, boundary.StructureRevised:
		s.follow(v.Root())
	case boundary.NestedAdded:
		for _, added := range r.Documents {
			s.place(added.Media, added.Document)
		}
	case boundary.NestedKeyed:
		if _, ok := s.docs[r.MediaPath]; !ok {
			return nil
		}
		return []boundary.Request{boundary.NestedKeyStep{MediaPath: r.MediaPath, Key: r.Key, Type: r.Type, At: r.At}}
	case boundary.NestedChanged:
		return s.mirror(r)
	}
	return nil
}

// follow reads the parent document's tree as an edit or a restart left it.
func (s *State) follow(body *document.Node) {
	if s.parent != nil && body != nil {
		s.parent = &document.Document{ID: s.parent.ID, Body: body}
	}
}

func (s State) step(r boundary.Transitioned) (boundary.NestedStep, bool) {
	d, ok := s.docs[r.Path]
	if !ok || r.Event.EventType != document.EventTypePresentation {
		return boundary.NestedStep{}, false
	}
	return boundary.NestedStep{MediaPath: d.MediaPath, Path: d.Document.Body.Path, Interface: string(r.Event.Anchor),
		EventType: r.Event.EventType, Action: r.Action, At: r.At}, true
}

// mirror turns the child's body and port transitions into transitions on the media's Lambda and areas,
// and a child property change into an attribution on the media's property that reaches it.
func (s State) mirror(r boundary.NestedChanged) []boundary.Request {
	d, ok := s.docs[r.MediaPath]
	if !ok {
		return nil
	}
	var requests []boundary.Request
	for _, c := range r.Changes {
		if c.From == c.To {
			continue
		}
		if c.EventType == document.EventTypeAttribution {
			requests = append(requests, boundary.ActionRequest{
				Address:   boundary.Address{Path: d.MediaPath, Interface: string(c.Anchor)},
				Action:    document.Start,
				Value:     c.To,
				EventType: document.EventTypeAttribution, ActionContext: boundary.ActionContext{Mirrored: true},
			})
			continue
		}
		if c.EventType != "" && c.EventType != document.EventTypePresentation {
			continue
		}
		if c.Anchor != document.LambdaAnchor && !s.hasArea(d.MediaPath, c.Anchor) {
			continue
		}
		action, ok := actionBetween(c.From, c.To)
		if !ok {
			continue
		}
		requests = append(requests, boundary.ActionRequest{
			Address:   boundary.Address{Path: d.MediaPath, Interface: string(c.Anchor)},
			Action:    action,
			EventType: document.EventTypePresentation, ActionContext: boundary.ActionContext{Mirrored: true},
		})
	}
	return requests
}

func actionBetween(from, to string) (document.Action, bool) {
	switch to {
	case document.StateOccurring.NCLName():
		if from == document.StatePaused.NCLName() {
			return document.Resume, true
		}
		return document.Start, true
	case document.StatePaused.NCLName():
		return document.Pause, true
	case document.StateSleeping.NCLName():
		return document.Stop, true
	}
	return 0, false
}

func (s State) hasArea(media string, anchor document.Anchor) bool {
	n := find(s.parent.Body, media)
	return n != nil && n.Media != nil && n.AreaAt(anchor) != nil
}

func find(n *document.Node, path string) *document.Node {
	if n == nil {
		return nil
	}
	if n.Path == path {
		return n
	}
	for _, c := range n.Children {
		if found := find(c, path); found != nil {
			return found
		}
	}
	return nil
}

// Due is the first time one of the Nested documents needs waking, if any.
func (s State) Due(now time.Time, next func(media string) time.Time) (time.Time, string, bool) {
	var due time.Time
	var media string
	for _, path := range slices.Sorted(maps.Keys(s.docs)) {
		d := s.docs[path]
		t := next(d.MediaPath)
		if t.IsZero() {
			continue
		}
		if due.IsZero() || t.Before(due) {
			due, media = t, d.MediaPath
		}
	}
	return due, media, !due.IsZero()
}
