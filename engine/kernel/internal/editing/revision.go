package editing

import (
	"fmt"
	"path"
	"strings"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
	"ncl4/engine/ncl/parser"
)

// revision keeps the re-check's bound document, as the running tree grafts its new pieces from it.
type revision struct {
	graph    *parser.Graph
	bound    *document.Document
	warnings []diagnostic.Diagnostic
	fragment *parser.Element
	path     string
	replaced *boundary.LinkAt
	removed  boundary.LinkAt
	// parent and element are kept apart from path, as a removed node's path is its own, not its holder's.
	parent  string
	element string
}

// revised applies the edit to a copy of g and re-checks the whole result: tree rules, binding, bound rules (parser-pipeline).
func revised(g *parser.Graph, edit boundary.Edit) (revision, error) {
	var r revision
	var fragment *parser.Element
	if edit.Checked != nil {
		var ok bool
		fragment, ok = edit.Checked.Tree.(*parser.Element)
		if !ok || fragment == nil {
			param, _ := edit.Fragment()
			return r, fmt.Errorf("%s has no checked fragment", param)
		}
	}
	var err error
	r.graph, r.bound, err = parser.EditTree(g, fragment, func(main, checked *parser.Element) error {
		r.fragment = checked
		return r.apply(main, edit)
	})
	if err == nil {
		_, r.warnings = parser.Bind(r.graph)
	}
	return r, err
}

func (r *revision) apply(main *parser.Element, edit boundary.Edit) error {
	w, err := writtenOf(main)
	if err != nil {
		return err
	}
	switch edit.Command {
	case boundary.CommandAddNode:
		r.path, err = w.addNode(edit.CompositeID, r.fragment)
		r.parent, r.element = r.path, r.fragment.Value("id")
	case boundary.CommandRemoveNode:
		r.path, err = w.removeNode(edit.CompositeID, edit.NodeID)
		if err == nil {
			r.parent, r.element = w.parentPath(r.path), nodeID(r.path)
		}
	case boundary.CommandAddInterface:
		r.path, err = w.addInterface(edit.NodeID, r.fragment)
		r.parent, r.element = r.path, r.fragment.Value("id")
		if r.fragment.Name == "property" {
			r.element = r.fragment.Value("name")
		}
	case boundary.CommandRemoveInterface:
		r.path, err = w.removeInterface(edit.NodeID, edit.InterfaceID)
		r.parent, r.element = r.path, edit.InterfaceID
	case boundary.CommandAddLink:
		r.path, r.replaced, err = w.addLink(edit.CompositeID, r.fragment)
		r.parent, r.element = r.path, r.fragment.Value("id")
	case boundary.CommandRemoveLink:
		r.removed, err = w.removeLink(edit.CompositeID, edit.LinkID)
		r.path = r.removed.Composite
		r.parent, r.element = r.path, edit.LinkID
	}
	return err
}

func insideBundle(uris []string) error {
	for _, list := range uris {
		for _, uri := range strings.Split(list, ",") {
			uri = strings.TrimSpace(uri)
			if uri == "" || strings.Contains(uri, "://") {
				continue
			}
			if clean := path.Clean(uri); path.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, "../") {
				return fmt.Errorf("URIList entry %q leaves the App bundle", uri)
			}
		}
	}
	return nil
}
