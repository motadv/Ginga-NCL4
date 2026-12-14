package wire

import (
	"maps"
	"slices"
	"strings"
)

const (
	SelectionEvent = "selectionEvent"

	LeafNodes               = "nodes"
	LeafHead                = "head"
	LeafInterfaces          = "interfaces"
	LeafFocus               = "focus"
	LeafState               = "state"
	LeafOccurrences         = "occurrences"
	LeafPrepared            = "prepared"
	LeafUser                = "user"
	LeafValue               = "value"
	LeafActionNotification  = "actionNotification"
	LeafEventNotification   = "eventNotification"
	LeafDisplayNotification = "displayNotification"
)

const BodyType = "body"

var nodeEvents = []string{PresentationEvent, PreparationEvent, AttributionEvent, SelectionEvent}

var nodeLeaves = []string{LeafInterfaces, LeafFocus}

var eventLeaves = []string{LeafState, LeafOccurrences, LeafPrepared, LeafUser, LeafValue,
	LeafActionNotification, LeafEventNotification, LeafDisplayNotification}

// NodeTopic names one topic of the document's projection by its parts; Node is the wire path.
type NodeTopic struct {
	Node      string `json:"node,omitempty"`
	Interface string `json:"interface,omitempty"`
	Event     string `json:"event,omitempty"`
	Key       string `json:"key,omitempty"`
	Leaf      string `json:"leaf"`
}

func (t Topics) Of(p NodeTopic) string {
	levels := []string{t.prefix}
	for _, level := range []string{p.Node, p.Interface, p.Event, p.Key, p.Leaf} {
		if level != "" {
			levels = append(levels, level)
		}
	}
	return strings.Join(levels, "/")
}

// Tree keeps node paths and interfaces so event-named interfaces do not become selection keys.
type Tree struct {
	nodes      map[string]NodeEntry
	interfaces map[string]map[string]bool
}

func NewTree(nodes []NodeEntry) Tree {
	tree := Tree{nodes: map[string]NodeEntry{}, interfaces: map[string]map[string]bool{}}
	body := ""
	for _, n := range nodes {
		if n.Type == BodyType {
			body = n.ID
		}
	}
	for _, n := range nodes {
		tree.nodes[WirePath(body, n)] = n
	}
	return tree
}

func (t Tree) WithNodes(nodes []NodeEntry) Tree {
	next := NewTree(nodes)
	for path := range next.nodes {
		if interfaces, ok := t.interfaces[path]; ok {
			next.interfaces[path] = interfaces
		}
	}
	return next
}

func (t Tree) WithInterfaces(path string, interfaces []InterfaceEntry) Tree {
	next := Tree{nodes: t.nodes, interfaces: maps.Clone(t.interfaces)}
	if next.interfaces == nil {
		next.interfaces = map[string]map[string]bool{}
	}
	names := make(map[string]bool, len(interfaces))
	for _, entry := range interfaces {
		names[entry.ID] = true
	}
	next.interfaces[path] = names
	return next
}

// Node is the node list's entry at a wire path.
func (t Tree) Node(wirePath string) (NodeEntry, bool) {
	n, ok := t.nodes[wirePath]
	return n, ok
}

func WirePath(body string, n NodeEntry) string {
	if n.Type == BodyType || body == "" {
		return n.ID
	}
	return body + "/" + n.ID
}

func (t Topics) Parse(topic string, tree Tree) (NodeTopic, bool) {
	suffix, found := strings.CutPrefix(topic, t.prefix+"/")
	if !found {
		return NodeTopic{}, false
	}
	levels := strings.Split(suffix, "/")
	if len(levels) == 1 && (levels[0] == LeafNodes || levels[0] == LeafHead) {
		return NodeTopic{Leaf: levels[0]}, true
	}
	node := ""
	for i := range levels {
		candidate := strings.Join(levels[:i+1], "/")
		if _, ok := tree.nodes[candidate]; ok {
			node = candidate
		}
	}
	if node == "" {
		return NodeTopic{}, false
	}
	parsed := NodeTopic{Node: node}
	rest := levels[strings.Count(node, "/")+1:]
	if len(rest) == 1 && slices.Contains(nodeLeaves, rest[0]) {
		parsed.Leaf = rest[0]
		return parsed, true
	}
	if len(rest) > 0 && (!slices.Contains(nodeEvents, rest[0]) ||
		(len(rest) > 1 && slices.Contains(nodeEvents, rest[1]) &&
			(rest[0] != SelectionEvent || len(rest) == 4 || tree.interfaces[node][rest[0]]))) {
		parsed.Interface, rest = rest[0], rest[1:]
	}
	if len(rest) == 0 || !slices.Contains(nodeEvents, rest[0]) {
		return NodeTopic{}, false
	}
	parsed.Event, rest = rest[0], rest[1:]
	if parsed.Event == SelectionEvent {
		if len(rest) == 0 {
			return NodeTopic{}, false
		}
		parsed.Key, rest = rest[0], rest[1:]
	}
	if len(rest) != 1 || !slices.Contains(eventLeaves, rest[0]) {
		return NodeTopic{}, false
	}
	parsed.Leaf = rest[0]
	return parsed, true
}

func (t Tree) Path(id string) string {
	for path, node := range t.nodes {
		if node.ID == id {
			return path
		}
	}
	return id
}
