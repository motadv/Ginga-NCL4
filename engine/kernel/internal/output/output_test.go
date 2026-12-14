package output_test

import (
	"strings"
	"testing"
	"time"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/internal/output"
	"ncl4/engine/ncl/document"
	"ncl4/engine/ncl/propertyrule"
)

var app = boundary.AppID{ID: "app"}

// fakeOutput is a two-node document whose values the test can vary between reads.
type fakeOutput struct {
	values map[string]map[string]string
}

func newFake(values map[string]map[string]string) fakeOutput {
	return fakeOutput{values: values}
}

func (f fakeOutput) root() *document.Node {
	a := &document.Node{Path: "a", Type: document.NodeMedia}
	b := &document.Node{Path: "b", Type: document.NodeMedia}
	return &document.Node{Path: "main", Type: document.NodeBody, Children: []*document.Node{a, b}}
}

func (f fakeOutput) Root() *document.Node { return f.root() }

func (f fakeOutput) Node(path string) *document.Node {
	var found *document.Node
	var walk func(*document.Node)
	walk = func(n *document.Node) {
		if n.Path == path {
			found = n
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(f.root())
	return found
}

func (f fakeOutput) Member(*document.Node) *document.Node                { return nil }
func (f fakeOutput) Addressing() document.Addressing                     { return nil }
func (f fakeOutput) Property(string, string) string                      { return "" }
func (f fakeOutput) Values(path string) map[string]string                { return f.values[path] }
func (f fakeOutput) ValuesBegun(string) bool                             { return true }
func (f fakeOutput) InstanceValues(string) map[string]propertyrule.Value { return nil }
func (f fakeOutput) StartedEventKeys(string) []document.EventKey         { return nil }
func (f fakeOutput) StateOfEvent(string, document.EventKey) document.EventState {
	return document.StateSleeping
}
func (f fakeOutput) CompositeState(*document.Node) document.EventState {
	return document.StateSleeping
}
func (f fakeOutput) OccurrencesOfEvent(string, document.EventKey) int { return 0 }
func (f fakeOutput) Notified(string, document.EventKey) bool          { return true }
func (f fakeOutput) FiresThrough(string, document.EventKey) bool      { return false }
func (f fakeOutput) InstancePresented(string) bool                    { return false }
func (f fakeOutput) PresentationActive(string) bool                   { return false }
func (f fakeOutput) App() boundary.AppID                              { return app }
func (f fakeOutput) DocumentID() string                               { return "main" }
func (f fakeOutput) Now() time.Time                                   { return time.Time{} }
func (f fakeOutput) WorkScheduled() uint64                            { return 0 }

func seal(t *testing.T, own *output.State, v fakeOutput, quiet bool, stale ...boundary.Request) []boundary.Message {
	t.Helper()
	for _, r := range stale {
		output.Handle(v, output.Peers{}, own, r)
	}
	raised := output.Handle(v, output.Peers{}, own, boundary.Sealed{Batch: boundary.Batch{App: app}, Quiet: quiet})
	if len(raised) != 1 {
		t.Fatalf("raised = %#v, want one Emit", raised)
	}
	emit, ok := raised[0].(boundary.Emit)
	if !ok {
		t.Fatalf("raised = %#v, want one Emit", raised)
	}
	return emit.Batch.Messages
}

func TestHandleRebuildsOnlyStaleNodes(t *testing.T) {
	own := output.Open(app)
	seal(t, &own, newFake(map[string]map[string]string{
		"a": {"left": "1"},
		"b": {"left": "2"},
	}), false)

	messages := seal(t, &own, newFake(map[string]map[string]string{
		"a": {"left": "1"},
		"b": {"left": "3"},
	}), false, boundary.RuntimeChanged{Path: "b"})

	if len(messages) != 1 {
		t.Fatalf("messages = %v, want only b's change", messages)
	}
	retained, ok := messages[0].(boundary.Retained)
	if !ok || retained.At.Path != "main/b" || retained.At.Interface != "left" || retained.Value != float64(3) {
		t.Fatalf("message = %#v, want main/b/left=3", messages[0])
	}
}

func TestHandleAllComparesEveryNode(t *testing.T) {
	own := output.Open(app)
	seal(t, &own, newFake(map[string]map[string]string{
		"a": {"left": "1"},
		"b": {"left": "2"},
	}), false)

	messages := seal(t, &own, newFake(map[string]map[string]string{
		"a": {"left": "9"},
		"b": {"left": "8"},
	}), false, boundary.RuntimeChanged{All: true})

	if len(messages) != 2 {
		t.Fatalf("messages = %v, want a's and b's new values", messages)
	}
}

func TestQuietSealKeepsItsStaleNodesForTheNextProjection(t *testing.T) {
	own := output.Open(app)
	seal(t, &own, newFake(map[string]map[string]string{
		"a": {"left": "1"},
		"b": {"left": "2"},
	}), false)
	after := newFake(map[string]map[string]string{
		"a": {"left": "1"},
		"b": {"left": "3"},
	})

	if quiet := seal(t, &own, after, true, boundary.RuntimeChanged{Path: "b"}); len(quiet) != 0 {
		t.Fatalf("quiet seal sent %v, want nothing", quiet)
	}
	messages := seal(t, &own, after, false)

	if len(messages) != 1 {
		t.Fatalf("messages = %v, want b's change the quiet seal held", messages)
	}
}

func TestCheckOracleAccumulatesTheSealsOfOneTake(t *testing.T) {
	published := output.Open(app)
	first := output.Read(newFake(map[string]map[string]string{"a": {"left": "1"}, "b": {"left": "2"}}), output.Peers{}, boundary.ProjectionAsked{All: true})
	output.CheckOracle(&published, first)

	second := output.Read(newFake(map[string]map[string]string{"a": {"left": "1"}, "b": {"left": "3"}}), output.Peers{}, boundary.ProjectionAsked{Changed: []string{"b"}})
	full := output.Read(newFake(map[string]map[string]string{"a": {"left": "1"}, "b": {"left": "3"}}), output.Peers{}, boundary.ProjectionAsked{All: true})
	output.CheckOracle(&published, boundary.ProjectionBuilt{
		Values:  second.Values,
		Changed: second.Changed,
		Full:    full.Values,
	})
}

func TestCheckOraclePanicsNamingTheStaleTopic(t *testing.T) {
	published := output.Open(app)
	seal(t, &published, newFake(map[string]map[string]string{"a": {"left": "1"}, "b": {"left": "2"}}), false)

	second := output.Read(newFake(map[string]map[string]string{"a": {"left": "1"}, "b": {"left": "3"}}), output.Peers{}, boundary.ProjectionAsked{Changed: []string{"b"}})
	full := output.Read(newFake(map[string]map[string]string{"a": {"left": "9"}, "b": {"left": "3"}}), output.Peers{}, boundary.ProjectionAsked{All: true})

	defer func() {
		recovered := recover()
		if recovered == nil {
			t.Fatal("the oracle accepted a projection that disagrees with a full rebuild")
		}
		if !strings.Contains(recovered.(string), "main/a/left") {
			t.Fatalf("panic = %q, want the stale topic named", recovered)
		}
	}()
	output.CheckOracle(&published, boundary.ProjectionBuilt{
		Values:  second.Values,
		Changed: second.Changed,
		Full:    full.Values,
	})
}

func (fakeOutput) MainEvent(string) document.Anchor { return document.LambdaAnchor }
