package boundary

import "ncl4/engine/ncl/document"

type Command struct {
	Action  string `json:"action"`
	Payload any    `json:"payload"`
}

// MediaPayload is what a start or prepare tells the Player beyond the node topics, which carry the media's properties.
type MediaPayload struct {
	Anchor string  `json:"anchor,omitempty"`
	From   float64 `json:"from"`
}

type ObjectPayload struct {
	Path string `json:"path"`
}

type SetPayload struct {
	Path       string     `json:"path"`
	Properties Properties `json:"properties"`
}

type SeekPayload struct {
	Path string  `json:"path"`
	Time float64 `json:"time"`
}

type KeyReport struct {
	Key  string `json:"key"`
	Type string `json:"type,omitempty"`
}

// Report is a Player's transition as the state it leaves the event in; Transition tells an abort from a stop.
type Report struct {
	State      string
	Transition string
}

// DisplayReport names its start by the occurrences of the node's presentationEvent when the start went out.
type DisplayReport struct {
	Report      string
	Occurrence  int
	CurrentTime *float64
	ShownAt     int64
	SentAt      int64
}

type DisplayRecord struct {
	ID     string `json:"id"`
	Screen Screen `json:"screen"`
}

type Screen struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

type CanvasBatch struct {
	Width   int        `json:"width"`
	Height  int        `json:"height"`
	Ops     []CanvasOp `json:"ops"`
	Applied int        `json:"applied,omitempty"`
}

type CanvasOp struct {
	Canvas int    `json:"canvas"`
	Op     string `json:"op"`
	Args   []any  `json:"args"`
}

type CanvasRead struct {
	ID     string     `json:"id"`
	Width  int        `json:"width"`
	Height int        `json:"height"`
	Ops    []CanvasOp `json:"ops"`
	Canvas int        `json:"canvas"`
	Op     string     `json:"op"`
	Args   []any      `json:"args"`
}

type CanvasAnswer struct {
	ID     string `json:"id"`
	Values []any  `json:"values,omitempty"`
	Error  string `json:"error,omitempty"`
}

type FontFace struct {
	Family string `json:"family"`
	Src    string `json:"src"`
	Style  string `json:"style"`
	Weight string `json:"weight"`
}

type Node struct {
	Path     string `json:"id"`
	Type     string `json:"type"`
	MimeType string `json:"mimeType"`
	Device   string `json:"device"`
}

type Work struct {
	LinksChecked int `json:"linksChecked"`
	LinksFired   int `json:"linksFired"`
	Transitions  int `json:"transitions"`
	FollowUps    int `json:"followUps"`
}

type TimerRef struct {
	Timer string `json:"timer"`
	Owner string `json:"owner"`
}

type ScriptPost struct {
	From  string         `json:"from"`
	Event map[string]any `json:"event,omitempty"`
	Error *ScriptError   `json:"error,omitempty"`
}

type ScriptError struct {
	Message   string `json:"message"`
	Traceback string `json:"traceback"`
}

const (
	FocusFocused  = "focused"
	FocusSelected = "selected"
)

const (
	KeyPress   = "press"
	KeyRelease = "release"
)

// BackKey is the key that returns Focus from a media to the formatter (A.3.9).
const BackKey = "BACK"

const (
	Seeked  = "seeked"
	Resumed = "resumed"
	Stalled = "stalled"
	Playing = "playing"
)

const (
	CanvasNew           = "new"
	CanvasAttrColor     = "attrColor"
	CanvasAttrFont      = "attrFont"
	CanvasAttrClip      = "attrClip"
	CanvasAttrCrop      = "attrCrop"
	CanvasAttrFlip      = "attrFlip"
	CanvasAttrOpacity   = "attrOpacity"
	CanvasAttrRotation  = "attrRotation"
	CanvasAttrScale     = "attrScale"
	CanvasDrawLine      = "drawLine"
	CanvasDrawRect      = "drawRect"
	CanvasDrawRoundRect = "drawRoundRect"
	CanvasDrawPolygon   = "drawPolygon"
	CanvasDrawEllipse   = "drawEllipse"
	CanvasDrawText      = "drawText"
	CanvasDrawTextRect  = "drawTextRect"
	CanvasClear         = "clear"
	CanvasCompose       = "compose"
	CanvasPixel         = "pixel"
	CanvasMeasureText   = "measureText"
	CanvasDump          = "dump"
)

const (
	FromScript           = "script"
	FromImperativePlayer = "imperativePlayer"
)

const (
	TransitionStarts = "starts"
	TransitionStops  = "stops"
	TransitionAborts = "aborts"
)

const DisplayBegan = "displayBegan"

type Properties map[string]any

type Length struct {
	Fraction float64 `json:"fraction"`
	Px       float64 `json:"px"`
}

const (
	StateOccurring = "OCCURRING"
	StateSleeping  = "SLEEPING"
	StatePaused    = "PAUSED"
	StateFrozen    = "FROZEN"
)

type AutonomousEvent struct {
	ComponentPath string
	InterfaceID   string
	EventClass    string
}

const (
	ActionStart              = "START"
	ActionStop               = "STOP"
	ActionPause              = "PAUSE"
	ActionResume             = "RESUME"
	ActionAbort              = "ABORT"
	ActionFreeze             = "FREEZE"
	ActionPrepare            = "PREPARE"
	ActionDiscardPreparation = "DISCARD_PREPARATION"
	ActionPausePreparation   = "PAUSE_PREPARATION"
	ActionResumePreparation  = "RESUME_PREPARATION"
	ActionSeek               = "SEEK"
	ActionSet                = "SET"
)
const PresentationEvent = "presentationEvent"

const AttributionEvent = "attributionEvent"

const PreparationEvent = "preparationEvent"

const HandPoseRecognitionEvent = "handPoseRecognitionEvent"

// EventTypeOfClass is the NCL eventType a Player's or an Interaction Module's event class names.
var EventTypeOfClass = map[string]string{
	PresentationEvent:        document.EventTypePresentation,
	AttributionEvent:         document.EventTypeAttribution,
	PreparationEvent:         document.EventTypePreparation,
	HandPoseRecognitionEvent: document.EventTypeHandPoseRecognition,
}
