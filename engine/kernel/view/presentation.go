package view

import (
	"time"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/document"
	"ncl4/engine/ncl/propertyrule"
)

// Presentation is the one view every Kernel module reads of Presentation control: the presented
// tree, its Event records, the values the runtime model holds and the application clock.
type Presentation interface {
	// Root is the presented document's body.
	Root() *document.Node
	// Node is the node at path, or nil.
	Node(path string) *document.Node
	// Addressing reads the presented tree's Switch members.
	Addressing() document.Addressing
	// Member is the Switch member the Switch selected, or nil.
	Member(sw *document.Node) *document.Node
	// Property is the value the runtime model holds for a node's property.
	Property(path, name string) string
	// Values is the node's property snapshot, as the runtime model holds it.
	Values(path string) map[string]string
	// ValuesBegun says the node's instance started, so a set of it reaches the wire.
	ValuesBegun(path string) bool
	// InstanceValues reads the values held for an instance or its next start, each as its writer's rule read it.
	InstanceValues(path string) map[string]propertyrule.Value
	// MainEvent is the anchor the A.22 presentation selected (A.4.2.1).
	MainEvent(path string) document.Anchor
	// EventKeys are path's Events that have started at least once.
	StartedEventKeys(path string) []document.EventKey
	// StateOfEvent is an Event's state.
	StateOfEvent(path string, key document.EventKey) document.EventState
	// CompositeState is a composite's presentation Event state; the unnamed body, which keeps no Event, answers the state its children derive (A.4.3.2, A.4.4).
	CompositeState(node *document.Node) document.EventState
	// OccurrencesOfEvent counts an Event's occurrences.
	OccurrencesOfEvent(path string, key document.EventKey) int
	// Notified says the transition reached a Link's condition.
	Notified(path string, key document.EventKey) bool
	// FiresThrough says a start also fires the stopping half of its condition.
	FiresThrough(path string, key document.EventKey) bool
	// InstancePresented says the Presentation instance path shares with its Reuse group is presented.
	InstancePresented(path string) bool
	// PresentationActive says path's own or shared instance is presented.
	PresentationActive(path string) bool
	// App is the application the presented document belongs to.
	App() boundary.AppID
	// DocumentID is the presented document's id (A.3.3).
	DocumentID() string
	// Now is the application clock's instant.
	Now() time.Time
	// WorkScheduled counts the work due from now.
	WorkScheduled() uint64
}
