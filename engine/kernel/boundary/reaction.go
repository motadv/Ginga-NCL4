package boundary

type InputArrived struct{ Body InputBody }

func (r InputArrived) Name() string {
	switch body := r.Body.(type) {
	case Run:
		return "run"
	case Act:
		return "act"
	case KeyReport:
		return "key-input"
	case Edit, MalformedEdit:
		return "edit-input"
	case DisplayPresent, DisplayLeft:
		return "display-input"
	case DisplayTiming:
		return "display-timing"
	case Recognition:
		return "recognition-input"
	case ScriptPosted:
		return "script-input"
	case PlayerReport:
		if body.Event.EventClass == PreparationEvent {
			return "preparation-input"
		}
		return "player-input"
	}
	return "unknown-input"
}
func (InputArrived) kernelRequest() {}

type RuntimeChanged struct {
	Path string
	All  bool
}
type TransitionRecorded struct{ Transition Transitioned }
type ReserveWork struct{}

func (RuntimeChanged) kernelRequest()     {}
func (RuntimeChanged) Name() string       { return "runtime-changed" }
func (TransitionRecorded) kernelRequest() {}
func (TransitionRecorded) Name() string   { return "transition-recorded" }
func (ReserveWork) kernelRequest()        {}
func (ReserveWork) Name() string          { return "reserve-work" }

type StartReleased struct{ Release PendingStartReleased }
type PlayheadReleased struct{ Release ShownReleased }
type CauseReached struct{ Object string }

func (StartReleased) kernelRequest()    {}
func (StartReleased) Name() string      { return "start-released" }
func (PlayheadReleased) kernelRequest() {}
func (PlayheadReleased) Name() string   { return "playhead-released" }
func (CauseReached) kernelRequest()     {}
func (CauseReached) Name() string       { return "cause-reached" }

type NodesPublished struct{}

func (NodesPublished) kernelRequest() {}
func (NodesPublished) Name() string   { return "nodes-published" }
