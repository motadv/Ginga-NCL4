package editing

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/parser"
)

// written edits the syntax tree rather than the bound document, as the Parser checks only text (ADR editing).
type written struct {
	body *parser.Element
}

func writtenOf(main *parser.Element) (written, error) {
	for _, c := range main.Children {
		if c.Name == "body" {
			return written{body: c}, nil
		}
	}
	return written{}, errors.New("the document has no <body>")
}

func (w written) bodyID() string { return w.body.Value("id") }

func isNode(e *parser.Element) bool {
	return e.Name == "media" || e.Name == "context" || e.Name == "switch"
}

func (w written) each(f func(path string, e *parser.Element)) {
	f(w.bodyID(), w.body)
	var walk func(parent string, composite *parser.Element)
	walk = func(parent string, composite *parser.Element) {
		for _, c := range composite.Children {
			if !isNode(c) {
				continue
			}
			path := childPath(parent, c.Value("id"))
			f(path, c)
			walk(path, c)
		}
	}
	walk("", w.body)
}

func (w written) element(path string) *parser.Element {
	var found *parser.Element
	w.each(func(p string, e *parser.Element) {
		if p == path && found == nil {
			found = e
		}
	})
	return found
}

func childPath(parent, id string) string {
	if parent == "" {
		return id
	}
	return parent + "/" + id
}

func nodeID(path string) string { return path[strings.LastIndex(path, "/")+1:] }

func (w written) parentPath(path string) string {
	if i := strings.LastIndex(path, "/"); i >= 0 {
		return path[:i]
	}
	return w.bodyID()
}

func (w written) describe(path string) string {
	if path == w.bodyID() {
		return "the <body>"
	}
	return path
}

func (w written) nodePath(ref string) (string, error) {
	var named []string
	w.each(func(path string, e *parser.Element) {
		if e == w.body || ref == "" {
			return
		}
		if path == ref || nodeID(path) == ref {
			named = append(named, path)
		}
	})
	switch {
	case slices.Contains(named, ref):
		return ref, nil
	case len(named) == 1:
		return named[0], nil
	case len(named) == 0:
		return "", fmt.Errorf("no node %q is written in the document", ref)
	}
	return "", fmt.Errorf("id %q names %d nodes: name one by its composition path", ref, len(named))
}

func (w written) ownerPath(ref string) (string, error) {
	if ref == "" || ref == w.bodyID() {
		return w.bodyID(), nil
	}
	return w.nodePath(ref)
}

func (w written) compositePath(ref string) (string, error) {
	path, err := w.ownerPath(ref)
	if err != nil {
		return "", err
	}
	if w.element(path).Name == "media" {
		return "", fmt.Errorf("%s is a <media>, not a <body>, <context> or <switch>", path)
	}
	return path, nil
}

// writtenProperty walks only media and contexts at the end of a path, as a <switch> writes no <property>.
func (w written) writtenProperty(path, name string) (*parser.Element, error) {
	holder := w.element(path)
	if holder == nil || holder.Name == "switch" {
		return nil, fmt.Errorf("%s is not written in the document's <body>", path)
	}
	for _, p := range holder.Children {
		if p.Name == "property" && p.Value("name") == name {
			return p, nil
		}
	}
	return nil, fmt.Errorf("%s has no <property name=%q> written in the document", path, name)
}

func (w written) addNode(compositeRef string, node *parser.Element) (string, error) {
	if reuses(node) {
		return "", errors.New("an added node that reuses another (refer) is not supported yet")
	}
	path, err := w.compositePath(compositeRef)
	if err != nil {
		return "", err
	}
	c := w.element(path)
	c.Children = append(c.Children, node)
	return path, nil
}

func reuses(e *parser.Element) bool {
	found := false
	e.Walk(func(n, _ *parser.Element) { found = found || (isNode(n) && n.Value("refer") != "") })
	return found
}

func (w written) removeNode(compositeRef, nodeRef string) (path string, err error) {
	compositePath, err := w.compositePath(compositeRef)
	if err != nil {
		return "", err
	}
	if path, err = w.nodePath(nodeRef); err != nil {
		return "", err
	}
	if w.parentPath(path) != compositePath {
		return "", fmt.Errorf("%s is not a child of %s", path, w.describe(compositePath))
	}
	removed := w.element(path)
	c := w.element(compositePath)
	c.Children = slices.DeleteFunc(c.Children, func(e *parser.Element) bool { return e == removed })
	return path, nil
}

func (w written) addInterface(nodeRef string, iface *parser.Element) (string, error) {
	path, err := w.ownerPath(nodeRef)
	if err != nil {
		return "", err
	}
	n := w.element(path)
	switch {
	case iface.Name == "area" && n.Name != "media":
		return "", fmt.Errorf("an <area> belongs to a <media>, and %s is not one", path)
	case iface.Name == "property" && n.Name == "switch":
		return "", errors.New("a <switch> has no <property>")
	case iface.Name == "port" && n.Name != "body" && n.Name != "context":
		return "", fmt.Errorf("a <port> belongs to a <body> or <context>, and %s is not one", path)
	case iface.Name == "switchPort" && n.Name != "switch":
		return "", fmt.Errorf("a <switchPort> belongs to a <switch>, and %s is not one", path)
	}
	n.Children = append(n.Children, iface)
	return path, nil
}

// interfaceKeys keys each interface by the attribute naming it, as a <property> has a name where the others have an id.
var interfaceKeys = map[string]map[string]string{
	"media":   {"area": "id", "property": "name"},
	"switch":  {"switchPort": "id"},
	"context": {"port": "id", "property": "name"},
	"body":    {"port": "id", "property": "name"},
}

func (w written) removeInterface(nodeRef, interfaceID string) (path string, err error) {
	if path, err = w.ownerPath(nodeRef); err != nil {
		return "", err
	}
	n := w.element(path)
	keys := interfaceKeys[n.Name]
	before := len(n.Children)
	n.Children = slices.DeleteFunc(n.Children, func(e *parser.Element) bool {
		attr, ok := keys[e.Name]
		return ok && e.Value(attr) == interfaceID
	})
	if len(n.Children) == before {
		return "", fmt.Errorf("%s has no interface %q", path, interfaceID)
	}
	return path, nil
}

func (w written) addLink(compositeRef string, link *parser.Element) (string, *boundary.LinkAt, error) {
	path, err := w.compositePath(compositeRef)
	if err != nil {
		return "", nil, err
	}
	if w.element(path).Name == "switch" {
		return "", nil, errors.New("a <switch> holds no <link>")
	}
	var replaced *boundary.LinkAt
	if id := link.Value("id"); id != "" {
		if owner, ok := w.linkOwner(id); ok {
			removed, err := w.removeLink(owner, id)
			if err != nil {
				return "", nil, err
			}
			replaced = &removed
		}
	}
	c := w.element(path)
	c.Children = append(c.Children, link)
	return path, replaced, nil
}

func (w written) linkOwner(id string) (string, bool) {
	owner, found := "", false
	w.each(func(path string, e *parser.Element) {
		if linkIndex(e, id) >= 0 {
			owner, found = path, true
		}
	})
	return owner, found
}

// linkIndex counts only <link> children, as the bound node keeps its links apart from its other children.
func linkIndex(composite *parser.Element, id string) int {
	i := 0
	for _, c := range composite.Children {
		if c.Name != "link" {
			continue
		}
		if c.Value("id") == id {
			return i
		}
		i++
	}
	return -1
}

func (w written) removeLink(compositeRef, linkID string) (boundary.LinkAt, error) {
	path, err := w.compositePath(compositeRef)
	if err != nil {
		return boundary.LinkAt{}, err
	}
	c := w.element(path)
	i := linkIndex(c, linkID)
	if linkID == "" || i < 0 {
		return boundary.LinkAt{}, fmt.Errorf("%s has no link %q", w.describe(path), linkID)
	}
	c.Children = slices.DeleteFunc(c.Children, func(e *parser.Element) bool { return e.Name == "link" && e.Value("id") == linkID })
	return boundary.LinkAt{Composite: path, Index: i, ID: linkID}, nil
}
