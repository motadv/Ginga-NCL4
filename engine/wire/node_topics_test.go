package wire

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type nodeTopicsExample struct {
	Doc        string                      `json:"doc"`
	Nodes      []NodeEntry                 `json:"nodes"`
	Interfaces map[string][]InterfaceEntry `json:"interfaces"`
	Topics     []struct {
		Why   string    `json:"why"`
		Topic string    `json:"topic"`
		Parts NodeTopic `json:"parts"`
	} `json:"topics"`
	Rejected []struct {
		Why   string `json:"why"`
		Topic string `json:"topic"`
	} `json:"rejected"`
}

func readNodeTopics(t *testing.T) (nodeTopicsExample, Topics) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "node-topics.json"))
	if err != nil {
		t.Fatal(err)
	}
	var example nodeTopicsExample
	if err := json.Unmarshal(raw, &example); err != nil {
		t.Fatal(err)
	}
	topics := NewTopics("tv-service-01", "demo")
	if topics.Prefix() != example.Doc {
		t.Fatalf("Prefix() = %q, want the example's %q", topics.Prefix(), example.Doc)
	}
	return example, topics
}

func TestNodeTopicsBuildTheirExamples(t *testing.T) {
	example, topics := readNodeTopics(t)
	for _, c := range example.Topics {
		if got := topics.Of(c.Parts); got != c.Topic {
			t.Errorf("%s: Of(%+v) = %q, want %q", c.Why, c.Parts, got, c.Topic)
		}
	}
}

func TestNodeTopicsParseAgainstTheNodeList(t *testing.T) {
	example, topics := readNodeTopics(t)
	tree := NewTree(example.Nodes)
	for path, interfaces := range example.Interfaces {
		tree = tree.WithInterfaces(path, interfaces)
	}
	for _, c := range example.Topics {
		got, ok := topics.Parse(c.Topic, tree)
		if !ok || got != c.Parts {
			t.Errorf("%s: Parse(%q) = %+v, %v; want %+v", c.Why, c.Topic, got, ok, c.Parts)
		}
	}
	for _, c := range example.Rejected {
		if got, ok := topics.Parse(c.Topic, tree); ok {
			t.Errorf("%s: Parse(%q) = %+v, want rejected", c.Why, c.Topic, got)
		}
	}
}

func TestTreeRetainsInterfacesOnlyForSurvivingNodes(t *testing.T) {
	example, topics := readNodeTopics(t)
	path := "show/menu/video1"
	at := NodeTopic{Node: path, Interface: SelectionEvent, Event: PresentationEvent, Leaf: LeafState}
	initial := NewTree(example.Nodes)
	withInterface := initial.WithInterfaces(path, []InterfaceEntry{{ID: SelectionEvent, Kind: "area"}})
	updated := withInterface.WithNodes(example.Nodes)
	if got, ok := topics.Parse(topics.Of(at), updated); !ok || got != at {
		t.Fatalf("surviving interface = %+v, %v, want %+v", got, ok, at)
	}
	for _, tree := range []Tree{initial, withInterface.WithInterfaces(path, nil), withInterface.WithNodes(nil).WithNodes(example.Nodes)} {
		got, ok := topics.Parse(topics.Of(at), tree)
		if !ok || got.Interface != "" || got.Event != SelectionEvent || got.Key != PresentationEvent {
			t.Errorf("without a declared interface: %+v, %v, want an event-named selection key", got, ok)
		}
	}
}
