package boundary

import (
	"time"

	"ncl4/engine/ncl/document"
)

type TriggerEvent struct {
	ComponentPath string
	Anchor        document.Anchor
	EventType     string
	Transition    string
}

type Trigger struct {
	Event        TriggerEvent
	Key          string
	NamedKeyOnly bool
}

// Triggered resumes at candidate Next, so each Link's condition sees what earlier Links caused (one-ordered-reaction).
type Triggered struct {
	Trigger     Trigger
	Next        int
	DropsBefore uint64
}

type Recognized struct {
	EventType string
	Key       string
}

type LinkWork struct{ Checked, Fired int }

// LinkRef holds no node, so it still names its Link in a rebound document.
type LinkRef struct {
	Owner   string
	ID      string
	Unnamed int
}

// LinkDelayed goes to the Links module in its place among the Link's actions, so its delay sorts after the timers they set.
type LinkDelayed struct {
	Action LinkAction
	Due    Seconds
}

// LinkAction names one bind's simpleAction by its Place in the connector, so it is built from the Link when it runs.
type LinkAction struct {
	Link  LinkRef
	Place []int
	Bind  int
}

// LinkDue runs before work due with it that was scheduled after it, by Scheduled, the count of work scheduled before it.
type LinkDue struct {
	Due       time.Time
	Scheduled uint64
	Link      string
}

// LinkDelayElapsed reaches the Links module while Presentation control handles LinkDue, where its action can be applied.
type LinkDelayElapsed struct{}

func (Triggered) kernelRequest()        {}
func (Recognized) kernelRequest()       {}
func (LinkWork) kernelRequest()         {}
func (LinkDelayed) kernelRequest()      {}
func (LinkDue) kernelRequest()          {}
func (LinkDelayElapsed) kernelRequest() {}

func (Triggered) Name() string        { return "triggered" }
func (Recognized) Name() string       { return "recognized" }
func (LinkWork) Name() string         { return "link-work" }
func (LinkDelayed) Name() string      { return "link-delayed" }
func (LinkDue) Name() string          { return "link-due" }
func (LinkDelayElapsed) Name() string { return "link-delay-elapsed" }
