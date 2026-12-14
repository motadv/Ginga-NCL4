package boundary

import (
	"time"

	"ncl4/engine/ncl/document"
)

// ContentFacts is what a member's content time is read from; the Content time module parses it (A.3.6 pp.117–118).
type ContentFacts struct {
	Path        string
	Main        document.Anchor
	ExplicitDur string
	Descriptor  *document.Descriptor
}

// ContentPlayhead is a Presentation instance's position, and how far ahead of it the Player shows.
type ContentPlayhead struct {
	Position float64
	Lead     float64
}

// SeekContent asks Content time to seek Member to Value; while presented, Members are classified again from where it was (A.4.2.11).
type SeekContent struct {
	Instance string
	Member   ContentFacts
	Value    string
	Sleeping bool
	// InstancePresented while Member sleeps says another member presents the instance, so the seek moves nothing.
	InstancePresented bool
	// Pending says Member's start waits for its display, so the seek places that start and keeps its Main event (#301).
	Pending bool
	Members []string
	Paused  bool
}

// ContentSeekTaken notifies the set; Offset says it became the next start's Offset-time, which no <area> start keeps.
type ContentSeekTaken struct {
	Path   string
	Offset bool
}

// ContentDue runs before work due with it that was scheduled after it, by Scheduled, and after a Link delay noting the same count.
type ContentDue struct {
	Due       time.Time
	Scheduled uint64
	// Timer and Owner name the work in its Reaction's Cause, which the Reaction's Metric reports.
	Timer string
	Owner string
}

// ContentElapsed reaches the Content time module while Presentation control handles ContentDue.
type ContentElapsed struct{}

// ContentMode says how the Event's owner applies a transition Content time asks for.
type ContentMode uint8

const (
	Reached ContentMode = iota
	// Classified is not notified, as the author's position places it there rather than the content moving (A.4.2.1).
	Classified
	// Swept leaves no transition, as the monitored event outlasts the Main event that ended (A.4.2.9).
	Swept
	// Notified waits until every member is classified, as they share one playhead.
	Notified
)

// ContentTransition asks the Event's owner for a transition, as Content time never applies one itself.
type ContentTransition struct {
	Path   string
	Event  document.EventKey
	Action document.Action
	Mode   ContentMode
}

// ContentOutlasted says the member's Lambda anchor outlasts the Main event a stop ended, so its stop is not notified.
type ContentOutlasted struct{ Path string }

func (SeekContent) kernelRequest()       {}
func (ContentSeekTaken) kernelRequest()  {}
func (ContentDue) kernelRequest()        {}
func (ContentElapsed) kernelRequest()    {}
func (ContentTransition) kernelRequest() {}
func (ContentOutlasted) kernelRequest()  {}

func (SeekContent) Name() string       { return "seek-content" }
func (ContentSeekTaken) Name() string  { return "content-seek-taken" }
func (ContentDue) Name() string        { return "content-due" }
func (ContentElapsed) Name() string    { return "content-elapsed" }
func (ContentTransition) Name() string { return "content-transition" }
func (ContentOutlasted) Name() string  { return "content-outlasted" }
