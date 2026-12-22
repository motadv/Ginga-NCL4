package kernel

import (
	"errors"
	"maps"
	"slices"
	"strings"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/internal/interaction"
	"ncl4/engine/kernel/internal/links"
	"ncl4/engine/kernel/internal/nesteddocuments"
	"ncl4/engine/kernel/internal/output"
	"ncl4/engine/kernel/view"
)

// composeScript names a Nested document's script instance under media, so the Shell posts back to the child.
func (s *State) composeScript(media string, instruction boundary.ScriptInstruction) boundary.ScriptInstruction {
	switch v := instruction.(type) {
	case boundary.ScriptLaunch:
		v.Instance.Path = s.composePath(media, v.Instance.Path)
		return v
	case boundary.ScriptEvent:
		v.Instance.Path = s.composePath(media, v.Instance.Path)
		return v
	}
	return instruction
}

func (s State) composePath(media, path string) string {
	if composed := s.nested.Compose(media, path); composed != "" {
		return composed
	}
	return path
}

// underBody names a path relative to body under prefix; a path already composed for a deeper document keeps its rest.
func underBody(prefix, body, path string) string {
	if path == body {
		return prefix
	}
	if rest, ok := strings.CutPrefix(path, body+"/"); ok {
		return prefix + "/" + rest
	}
	return prefix + "/" + strings.TrimPrefix(path, "/")
}

// nestedLinksView reads a property the Nested document under an NCL media holds, so a parent Link's
// assessment sees the child value the media's property names (ADR nested-ncl-documents).
type nestedLinksView struct {
	links.Reader
	s *State
}

func (v nestedLinksView) AssessedProperty(a view.AddressedAnchor) string {
	n := a.Node()
	if n != nil && v.s.nested.IsMedia(n.Path) {
		if target, iface, ok := v.s.nested.PropertyTarget(n.Path, string(a.Anchor())); ok {
			if child, found := v.s.children[n.Path]; found {
				return child.Runtime().Property(target, iface)
			}
		}
	}
	return v.Reader.AssessedProperty(a)
}

// nestedReader answers Interaction's question about a Nested document's Key master.
type nestedReader struct{ s *State }

func (r nestedReader) NestedHoldsKeys(media string) bool { return r.s.nestedHoldsKeys(media) }

// A child that keeps a Key master of its own takes BACK, so it returns one level before this document (ADR nested-ncl-documents).
func (s State) nestedHoldsKeys(media string) bool {
	child, ok := s.children[media]
	if !ok {
		return false
	}
	read := child.PresentationView()
	return interaction.HoldsKeys(read, interaction.Peers{
		Settings: interactionSettings{own: &child.settings, settings: read},
		NCLua:    ncluaReader{own: &child.nclua, display: &child.display},
	})
}

// nestedNodes gathers every Nested document's nodes under the parent's body, in document order.
func (s *State) nestedNodes() []view.OutputNode {
	nodes := s.nested.Nodes()
	for _, d := range s.nested.Documents() {
		child, ok := s.children[d.MediaPath]
		if !ok {
			continue
		}
		prefix := s.nested.Wire(d.MediaPath)
		for _, e := range child.nestedNodes() {
			e.Path = prefix + "/" + e.Path
			nodes = append(nodes, e)
		}
	}
	return nodes
}

// nestedFonts merges every Nested document's font faces into the parent's head, one per URL.
func (s *State) nestedFonts() []view.Font {
	var fonts []view.Font
	seen := map[string]bool{}
	add := func(list []view.Font) {
		for _, f := range list {
			if f.Src != "" {
				url := output.ResolveSrc(f.Src)
				if seen[url] {
					continue
				}
				seen[url] = true
			}
			fonts = append(fonts, f)
		}
	}
	add(s.presentation.Fonts())
	var walk func(*State)
	walk = func(st *State) {
		for _, d := range st.nested.Documents() {
			child, ok := st.children[d.MediaPath]
			if !ok {
				continue
			}
			add(child.presentation.Fonts())
			walk(&child)
		}
	}
	walk(s)
	return fonts
}

func (s *State) nestedOutput() ([]view.OutputNode, []view.Font) {
	return s.nestedNodes(), s.nestedFonts()
}

type watched struct {
	b     nesteddocuments.Boundary
	state string
}

func (s State) watch() []watched {
	bounds := s.nested.SelfBoundaries()
	list := make([]watched, 0, len(bounds))
	for _, b := range bounds {
		list = append(list, watched{b: b, state: s.Runtime().StateOfEvent(b.Path, Event{Interface: b.Interface, Type: "presentation"})})
	}
	return list
}

func (s State) changed(before []watched) []boundary.NestedChange {
	after := s.watch()
	var changes []boundary.NestedChange
	for i := range before {
		if i >= len(after) || before[i].state == after[i].state {
			continue
		}
		changes = append(changes, boundary.NestedChange{Anchor: before[i].b.Anchor, From: before[i].state, To: after[i].state})
	}
	return changes
}

// propertyWatch reads the child interfaces the embedding media's properties reach.
func (s State) propertyWatch(media string) []watched {
	var list []watched
	for _, name := range s.nested.Properties(media) {
		path, iface, ok := s.nested.PropertyTarget(media, name)
		if !ok {
			continue
		}
		list = append(list, watched{
			b:     nesteddocuments.Boundary{Anchor: view.Anchor(name), Path: path, Interface: iface},
			state: s.childProperty(media, path, iface),
		})
	}
	return list
}

func (s State) propertyChanges(media string, before []watched) []boundary.NestedChange {
	after := s.propertyWatch(media)
	var changes []boundary.NestedChange
	for i := range before {
		if i >= len(after) || before[i].state == after[i].state {
			continue
		}
		changes = append(changes, boundary.NestedChange{
			Anchor: before[i].b.Anchor, EventType: view.EventTypeAttribution,
			From: before[i].state, To: after[i].state,
		})
	}
	return changes
}

func (s State) childProperty(media, path, name string) string {
	child, ok := s.children[media]
	if !ok {
		return ""
	}
	return child.Runtime().Property(path, name)
}

func (call *session) stepNested(step boundary.NestedStep, out *boundary.Output) []boundary.Request {
	return call.inChild(step.MediaPath, out, true, func(child *session) boundary.Output {
		return child.deliverInput(boundary.Input{At: step.At, Body: boundary.Act{Action: step.BoundaryAction(), Path: step.Path, Interface: step.Interface}})
	})
}

func (call *session) setNested(set boundary.SetNestedProperty, out *boundary.Output) []boundary.Request {
	path, iface, ok := call.state.nested.PropertyTarget(set.MediaPath, set.Property)
	if !ok || call.state.childProperty(set.MediaPath, path, iface) == set.Value {
		return nil
	}
	return call.inChild(set.MediaPath, out, true, func(child *session) boundary.Output {
		return child.deliverInput(boundary.Input{At: set.At, Body: boundary.Act{Action: boundary.Set, Path: path, Interface: iface, Value: set.Value}})
	})
}

func (call *session) keyNested(step boundary.NestedKeyStep, out *boundary.Output) []boundary.Request {
	// A key names an input, not a path, so the child's cause stays the key.
	return call.inChild(step.MediaPath, out, false, func(child *session) boundary.Output {
		return child.deliverInput(boundary.Input{At: step.At, Body: boundary.KeyReport{Key: step.Key, Type: step.Type}})
	})
}

func (call *session) inputNested(in boundary.NestedInput, out *boundary.Output) []boundary.Request {
	return call.inChild(in.MediaPath, out, true, func(child *session) boundary.Output {
		return child.deliverInput(in.Input)
	})
}

func (call *session) dueNested(due boundary.NestedDue, out *boundary.Output) []boundary.Request {
	return call.inChild(due.MediaPath, out, true, func(child *session) boundary.Output {
		return child.react(boundary.Advance{To: due.To})
	})
}

// openAdded opens the documents an edit added, which first hear the users and devices the others already know.
func (call *session) openAdded(added boundary.NestedAdded) []boundary.Request {
	now := call.reads().presentation.Now()
	heard := []boundary.InputBody{boundary.UsersChanged{Users: call.state.context.Users()}}
	for _, devices := range call.state.remote.Known() {
		heard = append(heard, devices)
	}
	var raised []boundary.Request
	for _, a := range added.Documents {
		media := a.Document.MediaPath
		d, ok := call.state.nested.Doc(media)
		if !ok {
			continue
		}
		delete(call.children, media)
		if err := call.state.openChild(d, now, added.Scripts); err != nil {
			call.out.Err = errors.Join(call.out.Err, err)
			continue
		}
		for _, body := range heard {
			raised = append(raised, call.inChild(media, call.out, false, func(child *session) boundary.Output {
				return child.deliverInput(boundary.Input{At: now, Body: body})
			})...)
		}
	}
	return raised
}

// everyNested hands each Nested document the same requests, in path order.
func (call *session) everyNested(requests ...boundary.Request) []boundary.Request {
	var raised []boundary.Request
	for _, media := range slices.Sorted(maps.Keys(call.state.children)) {
		raised = append(raised, call.inChild(media, call.out, true, func(child *session) boundary.Output {
			return child.react(requests...)
		})...)
	}
	return raised
}

// inChild steps one Nested document inside the parent's Reaction and mirrors its changed boundaries back.
// causeIsPath says whether the step's input names a path, so the child's cause can be named under media.
func (call *session) inChild(media string, out *boundary.Output, causeIsPath bool, step func(*session) boundary.Output) []boundary.Request {
	child := call.child(media)
	if child == nil {
		return nil
	}
	before := child.state.watch()
	properties := call.state.propertyWatch(media)
	childOut := step(child)
	call.finish(media, child)
	*out = call.state.absorbChild(*out, &child.state, media, childOut, causeIsPath)
	changes := append(child.state.changed(before), call.state.propertyChanges(media, properties)...)
	if len(changes) == 0 {
		return nil
	}
	return []boundary.Request{boundary.NestedChanged{MediaPath: media, Changes: changes}}
}
