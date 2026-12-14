package boundary

import (
	"time"

	"ncl4/engine/ncl/document"
)

// ActOnPreparation hands Preparation an action on Path's preparation of Anchor (A.4.2.10); ByRole says a preparation role asked, not a presentation's start.
type ActOnPreparation struct {
	Path   string
	Anchor document.Anchor
	Action document.Action
	ByRole bool
}

// PreparationReleaseAsked releases Path's preparation of Anchor, as a load the Player cannot make does; nothing of it reaches the Player.
type PreparationReleaseAsked struct {
	Path   string
	Anchor document.Anchor
}

// ReleasePreparations asks Preparation to release what Path holds prepared, as the end of what held it does.
type ReleasePreparations struct{ Path string }

// PreparationTransition asks the transition owner for Action on Path's preparation of Anchor; Commanded has the Player hear of it.
type PreparationTransition struct {
	Path      string
	Anchor    document.Anchor
	Action    document.Action
	Commanded bool
}

// PreparationBuffer says whether the transition Path's preparation just made changed the buffer its object holds.
type PreparationBuffer struct {
	Path    string
	Changed bool
}

// PreparationCommand asks the Player to make Action on Path's preparation, once its transition changed the buffer; Anchor and From say what a preparation loads (A.4.2.10).
type PreparationCommand struct {
	Path   string
	Action string
	Anchor document.Anchor
	From   float64
}

// PreparationChoiceReleased lets go the Switch choice a released preparation of Path held.
type PreparationChoiceReleased struct {
	Path          string
	Held, Emptied bool
}

// PreparationDiscarded has the Player drop the buffer of Path's object.
type PreparationDiscarded struct{ Path string }

func (ActOnPreparation) kernelRequest()          {}
func (PreparationReleaseAsked) kernelRequest()   {}
func (ReleasePreparations) kernelRequest()       {}
func (PreparationTransition) kernelRequest()     {}
func (PreparationBuffer) kernelRequest()         {}
func (PreparationCommand) kernelRequest()        {}
func (PreparationChoiceReleased) kernelRequest() {}
func (PreparationDiscarded) kernelRequest()      {}

func (ActOnPreparation) Name() string          { return "act-on-preparation" }
func (PreparationReleaseAsked) Name() string   { return "preparation-release-asked" }
func (ReleasePreparations) Name() string       { return "release-preparations" }
func (PreparationTransition) Name() string     { return "preparation-transition" }
func (PreparationBuffer) Name() string         { return "preparation-buffer" }
func (PreparationCommand) Name() string        { return "preparation-command" }
func (PreparationChoiceReleased) Name() string { return "preparation-choice-released" }
func (PreparationDiscarded) Name() string      { return "preparation-discarded" }

// PreparationReported hands Preparation the Player's report on a preparation event, for it to decide what the report completes or releases (A.4.2.10).
type PreparationReported struct {
	Event  AutonomousEvent
	Report Report
}

// PreparationLoadFailed drops the start of Object that waits for its display, as the content it would show never loaded.
type PreparationLoadFailed struct{ Object string }

// CompletePreparation asks Preparation to complete the preparation of Path under way, as a presentation of Path begins (A.4.2.10 p.184); Reported says the Player's report began it.
type CompletePreparation struct {
	Path     string
	Reported bool
}

// PreparationCompleted asks the transition owner to stop Path's preparation of Anchor; Reported says the Player's report completed it, Backstop that its backstop ran out.
type PreparationCompleted struct {
	Path     string
	Anchor   document.Anchor
	Reported bool
	Backstop bool
}

// PreparationBackstop bounds the wait for the Player's report that a load completed, as long as a wait on its display.
const PreparationBackstop = DisplayBackstop

// PreparationDue runs a preparation's backstop as a timer Reaction of its own, before work due with it that was scheduled after it, by Scheduled.
type PreparationDue struct {
	Due       time.Time
	Scheduled uint64
	Owner     string
}

// PreparationElapsed reaches Preparation while Presentation control handles PreparationDue.
type PreparationElapsed struct{}

// PreparationFollowUp reaches Preparation when the composer runs a held FollowUp.
type PreparationFollowUp struct{}

func (PreparationReported) kernelRequest()   {}
func (PreparationLoadFailed) kernelRequest() {}
func (CompletePreparation) kernelRequest()   {}
func (PreparationCompleted) kernelRequest()  {}
func (PreparationDue) kernelRequest()        {}
func (PreparationElapsed) kernelRequest()    {}
func (PreparationFollowUp) kernelRequest()   {}

func (PreparationReported) Name() string   { return "preparation-reported" }
func (PreparationLoadFailed) Name() string { return "preparation-load-failed" }
func (CompletePreparation) Name() string   { return "complete-preparation" }
func (PreparationCompleted) Name() string  { return "preparation-completed" }
func (PreparationDue) Name() string        { return "preparation-due" }
func (PreparationElapsed) Name() string    { return "preparation-elapsed" }
func (PreparationFollowUp) Name() string   { return "preparation-follow-up" }
