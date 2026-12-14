package conformance

import (
	"maps"
	"strings"

	"ncl4/engine/kernel/boundary"
)

// projection holds the retained topics as a Player would, and reaches one object's node, values or the focus without walking every topic.
type projection struct {
	topics map[boundary.Projected]any
	// listed keeps each object's values as its listing shows them, so a listing only copies its own.
	listed  map[string]map[string]any
	focused map[boundary.Projected]any
	// nodeAt and bodies index the retained node list; set replaces them rather than changing them, so forks share them.
	nodeAt map[string]boundary.NodeEntry
	bodies []string
}

func newProjection() *projection {
	return &projection{topics: map[boundary.Projected]any{}, listed: map[string]map[string]any{}, focused: map[boundary.Projected]any{}}
}

func (p *projection) set(at boundary.Projected, value any) {
	retain(p.topics, at, value)
	switch at.Leaf {
	case boundary.LeafNodes:
		p.indexNodes()
	case boundary.LeafValue:
		if at.Interface == "currentTime" {
			return
		}
		values := p.listed[at.Path]
		if value == nil {
			delete(values, at.Interface)
			if len(values) == 0 {
				delete(p.listed, at.Path)
			}
			return
		}
		if values == nil {
			values = map[string]any{}
			p.listed[at.Path] = values
		}
		values[at.Interface] = observedValue(value)
	case boundary.LeafFocus:
		retain(p.focused, at, value)
	}
}

// retain sets a topic as a Retained message does, where a nil value clears it.
func retain(topics map[boundary.Projected]any, at boundary.Projected, value any) {
	if value == nil {
		delete(topics, at)
	} else {
		topics[at] = value
	}
}

func (p *projection) indexNodes() {
	nodes := p.nodes()
	p.nodeAt, p.bodies = make(map[string]boundary.NodeEntry, len(nodes)), nil
	for _, n := range nodes {
		if _, ok := p.nodeAt[n.Path]; !ok {
			p.nodeAt[n.Path] = n
		}
		if n.Type == "body" {
			p.bodies = append(p.bodies, n.Path)
		}
	}
}

func (p *projection) clone() *projection {
	listed := make(map[string]map[string]any, len(p.listed))
	for path, values := range p.listed {
		listed[path] = maps.Clone(values)
	}
	return &projection{topics: maps.Clone(p.topics), listed: listed, focused: maps.Clone(p.focused), nodeAt: p.nodeAt, bodies: p.bodies}
}

func (p *projection) nodes() []boundary.NodeEntry {
	nodes, _ := p.topics[boundary.Projected{Leaf: boundary.LeafNodes}].([]boundary.NodeEntry)
	return nodes
}

func (p *projection) wirePath(path string) string {
	if len(p.bodies) > 0 {
		return p.bodies[0] + "/" + path
	}
	return path
}

func (p *projection) compositionPath(wirePath string) string {
	for _, body := range p.bodies {
		if path, ok := strings.CutPrefix(wirePath, body+"/"); ok {
			return path
		}
	}
	return wirePath
}

func (p *projection) knows(at boundary.Projected) bool {
	_, ok := p.topics[at]
	return ok
}

// occurrence is what a Player names in its display report: the retained occurrences of the node's presentationEvent, 0 when none is.
func (p *projection) occurrence(path string) int {
	occurrences, _ := p.topics[boundary.Projected{Leaf: boundary.LeafOccurrences, Path: p.wirePath(path), Event: boundary.PresentationEvent}].(int)
	return occurrences
}

func (p *projection) node(wirePath string) boundary.NodeEntry {
	return p.nodeAt[p.compositionPath(wirePath)]
}

// values is a copy, as the net output goes on adding to the listing it was given.
func (p *projection) values(wirePath string) map[string]any {
	values := maps.Clone(p.listed[wirePath])
	if values == nil {
		return map[string]any{}
	}
	return values
}
