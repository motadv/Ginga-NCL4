package boundary

import (
	"slices"
	"time"

	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
)

type AppID struct {
	Service string
	ID      string
}

type Input struct {
	At   time.Time
	Body InputBody
}

type InputBody interface{ inputBody() }

// Received retains the broker reference used by Metrics when the input has no more specific cause.
type Received struct {
	App   AppID
	Ref   string
	Event InputBody
}

type PlayerReport struct {
	Event  AutonomousEvent
	Report Report
}

type DisplayTiming struct {
	Event  AutonomousEvent
	Report DisplayReport
}

type DisplayPresent struct {
	ID     string
	Screen Screen
}

type DisplayLeft struct{ ID string }

type Recognition struct {
	Class      string
	Key        string
	Transition string
}

type MalformedEdit struct {
	ID, Command, Reason string
}

type Run struct{}

type Clear struct{}

// DevicesChanged is one device class's available devices, listed in availability order (A.3.20.4 p.160).
type DevicesChanged struct {
	Class   string
	Devices []RemoteDevice
}

// RemoteDevice is one device as the RDM lists it: its identifier, the media types it presents, nil for any,
// and the screen sizes it informed, empty when it did not (A.3.20.4 p.160, A.3.5 Table A.19).
type RemoteDevice struct {
	ID                string
	SupportedTypes    []string
	ScreenSize        string
	ScreenGraphicSize string
}

// Supports tells whether the device presents media of the type.
func (d RemoteDevice) Supports(mime string) bool {
	return d.SupportedTypes == nil || slices.Contains(d.SupportedTypes, mime)
}

// UsersChanged is the Context Manager's user list, which its stand-in reports as one anonymous user.
type UsersChanged struct{ Users []string }

type Loaded struct {
	App      AppID
	Document *document.Document
	// Nested are the documents a media of Document embeds, each with its own children (ADR nested-ncl-documents).
	Nested []NestedDocument
	// Syntax is the written graph, which Editing binds afresh after an edit or a startDocument.
	Syntax       any
	Epoch        time.Time
	ExpectPlayer bool
	Assessment   Assessment
	Scripts      map[string][]byte
}

// Act serves only the Conformance driver, which acts on nodes directly.
type Act struct {
	Action    Action
	Path      string
	Interface string
	Value     string
}

type Action int

const (
	Start Action = iota
	Stop
	Pause
	Resume
	Abort
	Set
)

func (Received) inputBody()       {}
func (PlayerReport) inputBody()   {}
func (DisplayTiming) inputBody()  {}
func (DisplayPresent) inputBody() {}
func (DisplayLeft) inputBody()    {}
func (Recognition) inputBody()    {}
func (KeyReport) inputBody()      {}
func (Edit) inputBody()           {}
func (MalformedEdit) inputBody()  {}

func (Run) inputBody()                {}
func (Clear) inputBody()              {}
func (Loaded) inputBody()             {}
func (Act) inputBody()                {}
func (DevicesChanged) inputBody()     {}
func (DevicesChanged) kernelRequest() {}
func (UsersChanged) inputBody()       {}
func (UsersChanged) kernelRequest()   {}

func (DevicesChanged) Name() string { return "devices-changed" }
func (UsersChanged) Name() string   { return "users-changed" }

type Output struct {
	Batches []Batch
	// Folded holds a Nested document's internal Reactions, which belong to the enclosing Reaction's batch.
	Folded  []Batch
	NextDue time.Time
	Err     error
}

// Fold merges the Nested documents' internal batches into the enclosing Reaction's batch, so one Reaction
// publishes and meters one batch.
func (o *Output) Fold() {
	if len(o.Folded) == 0 {
		return
	}
	folded := o.Folded
	o.Folded = nil
	if len(o.Batches) == 0 {
		o.Batches = folded
		return
	}
	last := &o.Batches[len(o.Batches)-1]
	for _, b := range folded {
		last.Messages = append(last.Messages, b.Messages...)
		last.Scripts = append(last.Scripts, b.Scripts...)
		last.Effects = append(last.Effects, b.Effects...)
		last.PersistentMedia = append(last.PersistentMedia, b.PersistentMedia...)
		last.Transitions = append(last.Transitions, b.Transitions...)
		if b.Reaction == nil || last.Reaction == nil {
			continue
		}
		last.Reaction.Diagnostics = append(last.Reaction.Diagnostics, b.Reaction.Diagnostics...)
		last.Reaction.Work.LinksChecked += b.Reaction.Work.LinksChecked
		last.Reaction.Work.LinksFired += b.Reaction.Work.LinksFired
		last.Reaction.Work.Transitions += b.Reaction.Work.Transitions
		last.Reaction.Work.FollowUps += b.Reaction.Work.FollowUps
	}
}

// Batch has no Reaction for messages sent outside any Reaction, as those get no Metric.
type Batch struct {
	App      AppID
	Reaction *Reaction
	Messages []Message
	Scripts  []ScriptInstruction
	// Effects go to the Shell's Sensory Effect Renderer adapter (A.4.8.1 p.190).
	Effects []SensoryEffect
	// PersistentMedia go to the Shell's Persistent Media Player adapter (NBR §7.6).
	PersistentMedia []PersistentMedia
	// Transitions record each transition's moment, in order; Output builds the wire from them at the seal.
	Transitions []Transition
	// BackUnhandled says this Reaction's BACK went to no media or script holding the keys and fired no link,
	// so the document left it to the platform (A.3.9).
	BackUnhandled bool
}

type Reaction struct {
	Now         time.Time
	Cause       Cause
	Work        Work
	Diagnostics []diagnostic.Diagnostic
}

type Cause struct {
	Input string
	Timer *TimerRef
}

type LoadInfo struct {
	Main                                      string
	FetchedAt, ParsedAt, ValidatedAt, BoundAt time.Time
}

type Message interface{ outputMessage() }

type ObjectCommand struct {
	Path    string
	Command Command
}

type Nodes []Node
type Fonts []FontFace

type Posted struct {
	Path string
	Post ScriptPost
}

type CanvasDrawing struct {
	Path  string
	Batch *CanvasBatch
}

type CanvasRequest struct {
	Path string
	Read CanvasRead
}

func (ObjectCommand) outputMessage() {}
func (Nodes) outputMessage()         {}
func (Fonts) outputMessage()         {}
func (Posted) outputMessage()        {}
func (CanvasDrawing) outputMessage() {}
func (CanvasRequest) outputMessage() {}
func (EditResult) outputMessage()    {}
