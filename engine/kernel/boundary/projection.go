package boundary

// Leaf orders the projection's retained topics as the Broker adapter publishes them.
type Leaf int

const (
	LeafNodes Leaf = iota
	LeafHead
	LeafInterfaces
	LeafValue
	LeafPrepared
	LeafState
	LeafOccurrences
	LeafUser
	LeafFocus
)

const SelectionEvent = "selectionEvent"

// AnonymousUser is the Context Manager stand-in's one user.
const AnonymousUser = "anonymous"

// Projected names one retained topic of the document's projection; Path is the wire path.
type Projected struct {
	Leaf      Leaf
	Path      string
	Interface string
	Event     string
	Key       string
}

// Retained sets a retained topic; a nil Value clears it.
type Retained struct {
	At    Projected
	Value any
}

type NodeEntry struct {
	Path   string
	Type   string
	MIME   string
	Src    string
	Device string
	// DeviceID is the RDM's identifier of the device of a remote copy.
	DeviceID string
}

const (
	InterfaceArea       = "area"
	InterfaceProperty   = "property"
	InterfacePort       = "port"
	InterfaceSwitchPort = "switchPort"
)

type InterfaceEntry struct {
	ID   string
	Kind string
}

const (
	ActStart  = "start"
	ActStop   = "stop"
	ActAbort  = "abort"
	ActPause  = "pause"
	ActResume = "resume"
)

// PlayerAction is an instant on an event's actionNotification.
type PlayerAction struct {
	At     Projected
	Action string
	From   float64
	Freeze bool
}

func (Retained) outputMessage()     {}
func (PlayerAction) outputMessage() {}
