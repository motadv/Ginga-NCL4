package wire

const (
	TransitionStarts  = "starts"
	TransitionStops   = "stops"
	TransitionPauses  = "pauses"
	TransitionResumes = "resumes"
	TransitionAborts  = "aborts"
)

// EventNotification is every report to the Engine; Key names the key or the Recognition outside the node tree.
// EventNotification is a report; Device names the device of a remote copy that reports on it (A.3.20.3).
type EventNotification struct {
	Transition string `json:"transition"`
	Key        string `json:"key,omitempty"`
	Device     string `json:"device,omitempty"`
}

// DeviceEntry is one device of an RDM list, in availability order: no supportedTypes presents any type
// (A.3.20.4, A.3.5 Table A.19).
type DeviceEntry struct {
	ID                string   `json:"id"`
	SupportedTypes    []string `json:"supportedTypes,omitempty"`
	ScreenSize        string   `json:"screenSize,omitempty"`
	ScreenGraphicSize string   `json:"screenGraphicSize,omitempty"`
}

// Effect is one instruction for an effect element: ID is the element's id, Type its type (A.3.19 p.150) and
// Action one of prepare, start, pause, resume, stop, abort and set, with the properties the renderer runs with.
type Effect struct {
	ID         string         `json:"id"`
	Type       string         `json:"type"`
	Action     string         `json:"action"`
	Properties map[string]any `json:"properties"`
}

const (
	DisplayBegan = "displayBegan"
	Seeked       = "seeked"
	Resumed      = "resumed"
	Stalled      = "stalled"
	Playing      = "playing"
)

// DisplayNotification names its start by the occurrences the Player held beside it, 0 when none was retained.
type DisplayNotification struct {
	Report      string   `json:"report"`
	Occurrence  int      `json:"occurrence"`
	CurrentTime *float64 `json:"currentTime,omitempty"`
	ShownAt     int64    `json:"shownAt"`
	SentAt      int64    `json:"sentAt"`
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

type FontFace struct {
	Family string `json:"family"`
	Src    string `json:"src"`
	Style  string `json:"style"`
	Weight string `json:"weight"`
}

const (
	MetricReaction = "reaction"
	MetricLoad     = "load"
)

type ReactionMetric struct {
	App       string `json:"app"`
	Kind      string `json:"kind"`
	Ref       any    `json:"ref"`
	Now       int64  `json:"now"`
	StartedAt int64  `json:"startedAt"`
	SteppedAt int64  `json:"steppedAt"`
	EndedAt   int64  `json:"endedAt"`
	Messages  int    `json:"messages"`
	Work
	Diagnostics *MetricDiagnostics `json:"diagnostics,omitempty"`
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

type MetricDiagnostics struct {
	Warn  []MetricDiagnostic `json:"warn,omitempty"`
	Debug map[string]int     `json:"debug,omitempty"`
}

type MetricDiagnostic struct {
	Code     string `json:"code"`
	Severity string `json:"severity"`
	Norm     string `json:"norm"`
	Subject  string `json:"subject"`
	Source   string `json:"source"`
	Message  string `json:"message"`
	Rule     string `json:"rule"`
}

type LoadMetric struct {
	App         string `json:"app"`
	Kind        string `json:"kind"`
	Ref         string `json:"ref"`
	StartedAt   int64  `json:"startedAt"`
	FetchedAt   int64  `json:"fetchedAt"`
	ParsedAt    int64  `json:"parsedAt"`
	ValidatedAt int64  `json:"validatedAt"`
	BoundAt     int64  `json:"boundAt"`
	EndedAt     int64  `json:"endedAt"`
}
